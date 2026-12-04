import uuid
from playwright.sync_api import APIRequestContext
from conftest import compute_totp_code

TEST_PASSWORD = "ComplexPassword123!"


def _create_user_and_headers(api_context: APIRequestContext) -> tuple[dict, dict]:
    uid = uuid.uuid4().hex[:8]
    user_data = {
        "username": f"loan_{uid}",
        "email": f"loan_{uid}@example.com",
        "password": TEST_PASSWORD,
    }
    create_res = api_context.post("/api/v1/users", data=user_data)
    assert create_res.status == 201, f"User creation failed: {create_res.text()}"
    body = create_res.json()
    user_data["id"] = body["id"]
    totp_code = compute_totp_code(body["totp_secret"])
    token_res = api_context.post(
        f"/api/v1/users/{user_data['username']}/token",
        data={"password": TEST_PASSWORD, "totp_code": totp_code},
    )
    assert token_res.status == 200, f"Login failed: {token_res.text()}"
    return user_data, {"Authorization": f"Bearer {token_res.json()['access_token']}"}


def test_loan_account_lifecycle_tracking_baseline_and_alerts(api_context: APIRequestContext):
    """Verify loan account creation (with optional mid-term baseline), payment ledger, alerts, and patch."""
    _, owner_headers = _create_user_and_headers(api_context)

    # Missing loan_details rejected
    missing = api_context.post(
        "/api/v1/accounts",
        data={"name": "Bad Loan", "type": "loan", "description": "Missing details"},
        headers=owner_headers,
    )
    assert missing.status == 400
    assert missing.json()["error"] == "MISSING_LOAN_DETAILS"

    # Create mid-term Auto Loan with tracking_start_principal and alert_day=15
    create_res = api_context.post(
        "/api/v1/accounts",
        data={
            "name": "Primary Auto Loan",
            "type": "loan",
            "description": "Vehicle financing",
            "alert_day": 15,
            "as_of_date": "2026-12-04",
            "loan_details": {
                "start_date": "2023-06-01",
                "original_principal": 25000.0,
                "tracking_start_principal": 12000.0,
                "last_paid_date": "2026-11-15",
            },
        },
        headers=owner_headers,
    )
    assert create_res.status == 201, create_res.text()
    loan = create_res.json()
    loan_id = loan["id"]
    assert loan["type"] == "loan"
    assert loan["alert_on"] == "2026-12-15"
    assert loan["alert_day"] == 15
    assert loan["loan_details"]["start_date"] == "2023-06-01"
    assert loan["loan_details"]["original_principal"] == 25000.0
    assert loan["loan_details"]["tracking_start_date"] == "2026-12-04"
    assert loan["loan_details"]["tracking_start_principal"] == 12000.0
    assert loan["loan_details"]["last_paid_date"] == "2026-11-15"

    # Verify hydration on GET /api/v1/accounts
    accounts_list = api_context.get("/api/v1/accounts", headers=owner_headers).json()
    matched = next(a for a in accounts_list if a["id"] == loan_id)
    assert matched["loan_details"]["tracking_start_principal"] == 12000.0

    # Log December payment with advance_alert: true
    rec1_res = api_context.post(
        f"/api/v1/accounts/{loan_id}/loan-records",
        data={
            "payment_date": "2026-12-15",
            "payment_amount": 500.0,
            "principal_remaining": 11560.0,
            "description": "December payment",
            "advance_alert": True,
        },
        headers=owner_headers,
    )
    assert rec1_res.status == 201, rec1_res.text()
    rec1_body = rec1_res.json()
    rec1_id = rec1_body["record"]["id"]
    assert rec1_body["account"]["alert_on"] == "2027-01-15"
    assert rec1_body["account"]["loan_details"]["last_paid_date"] == "2026-12-15"

    # Log January payment without advancing alert, then advance via /alert/paid
    rec2_res = api_context.post(
        f"/api/v1/accounts/{loan_id}/loan-records",
        data={
            "payment_date": "2027-01-15",
            "payment_amount": 500.0,
            "principal_remaining": 11118.0,
            "description": "January payment",
        },
        headers=owner_headers,
    )
    assert rec2_res.status == 201, rec2_res.text()

    paid_res = api_context.post(
        f"/api/v1/accounts/{loan_id}/alert/paid",
        data={"as_of_date": "2027-01-16"},
        headers=owner_headers,
    )
    assert paid_res.status == 200, paid_res.text()
    assert paid_res.json()["alert_on"] == "2027-02-15"
    assert paid_res.json()["loan_details"]["last_paid_date"] == "2027-01-16"

    # List chronological + date filter
    recs = api_context.get(f"/api/v1/accounts/{loan_id}/loan-records", headers=owner_headers).json()
    assert [r["payment_date"] for r in recs] == ["2026-12-15", "2027-01-15"]

    filtered = api_context.get(
        f"/api/v1/accounts/{loan_id}/loan-records?start_date=2027-01-01",
        headers=owner_headers,
    ).json()
    assert len(filtered) == 1 and filtered[0]["principal_remaining"] == 11118.0

    # Update & delete record
    upd_res = api_context.put(
        f"/api/v1/accounts/{loan_id}/loan-records/{rec1_id}",
        data={
            "payment_date": "2026-12-15",
            "payment_amount": 550.0,
            "principal_remaining": 11510.0,
            "description": "December payment + extra principal",
        },
        headers=owner_headers,
    )
    assert upd_res.status == 200 and upd_res.json()["principal_remaining"] == 11510.0

    # Patch loan_details: clear tracking_start_principal to null
    patch_res = api_context.patch(
        f"/api/v1/accounts/{loan_id}",
        data={"loan_details": {"tracking_start_principal": None}},
        headers=owner_headers,
    )
    assert patch_res.status == 200, patch_res.text()
    assert patch_res.json()["loan_details"]["tracking_start_date"] is None
    assert patch_res.json()["loan_details"]["tracking_start_principal"] is None

    del_rec = api_context.delete(
        f"/api/v1/accounts/{loan_id}/loan-records/{rec1_id}",
        headers=owner_headers,
    )
    assert del_rec.status == 204

    # Delete loan account cascades cleanly
    del_acc = api_context.delete(f"/api/v1/accounts/{loan_id}", headers=owner_headers)
    assert del_acc.status == 204
    assert api_context.get(f"/api/v1/accounts/{loan_id}", headers=owner_headers).status == 404


def test_loan_access_control_and_account_type_isolation(api_context: APIRequestContext):
    """Verify loan RBAC (read/edit/outsider 404) and rejection across incompatible endpoints."""
    _, owner_headers = _create_user_and_headers(api_context)
    reader_user, reader_headers = _create_user_and_headers(api_context)
    _, outsider_headers = _create_user_and_headers(api_context)

    loan = api_context.post(
        "/api/v1/accounts",
        data={
            "name": "Education Loan",
            "type": "loan",
            "description": "University loan",
            "loan_details": {"start_date": "2024-09-01", "original_principal": 18000.0},
        },
        headers=owner_headers,
    ).json()
    loan_id = loan["id"]

    checking = api_context.post(
        "/api/v1/accounts",
        data={"name": "Main Checking", "type": "checking", "description": "Checking"},
        headers=owner_headers,
    ).json()

    # Share read-only access
    share = api_context.post(
        f"/api/v1/accounts/{loan_id}/access",
        data={"user_id": reader_user["id"], "access_level": "read"},
        headers=owner_headers,
    )
    assert share.status in (200, 201)

    # Reader can list, denied mutation (403); outsider gets 404
    assert api_context.get(f"/api/v1/accounts/{loan_id}/loan-records", headers=reader_headers).status == 200
    assert (
        api_context.post(
            f"/api/v1/accounts/{loan_id}/loan-records",
            data={"payment_date": "2024-10-01", "payment_amount": 300, "principal_remaining": 17750},
            headers=reader_headers,
        ).status
        == 403
    )
    assert api_context.get(f"/api/v1/accounts/{loan_id}/loan-records", headers=outsider_headers).status == 404

    # Non-loan account rejected on loan-records endpoint
    non_loan = api_context.get(f"/api/v1/accounts/{checking['id']}/loan-records", headers=owner_headers)
    assert non_loan.status == 400 and non_loan.json()["error"] == "INVALID_ACCOUNT_TYPE"

    # Perspectives accept loan accounts and report remaining principal as negative values
    dep_res = api_context.post(
        f"/api/v1/accounts/{checking['id']}/records",
        data={"value": 30000.0, "date_sent": "2024-09-01", "entity": "Initial Deposit"},
        headers=owner_headers,
    )
    assert dep_res.status == 201, dep_res.text()
    rec_res = api_context.post(
        f"/api/v1/accounts/{loan_id}/loan-records",
        data={"payment_date": "2024-10-01", "payment_amount": 350.0, "principal_remaining": 17750.0},
        headers=owner_headers,
    )
    assert rec_res.status == 201, rec_res.text()

    persp = api_context.post(
        "/api/v1/perspectives",
        data={"name": "Overview", "description": "Net worth", "account_ids": [checking["id"]]},
        headers=owner_headers,
    ).json()
    link_res = api_context.post(
        f"/api/v1/perspectives/{persp['id']}/accounts",
        data={"account_id": loan_id},
        headers=owner_headers,
    )
    assert link_res.status in (200, 201), link_res.text()

    view_res = api_context.get(
        f"/api/v1/perspectives/{persp['id']}/view",
        headers=owner_headers,
    )
    assert view_res.status == 200, view_res.text()
    view_body = view_res.json()
    # 30000 checking - 17750 remaining loan principal = 12250
    assert view_body["current_total_value"] == 12250.0
    trend = view_body["trend"]
    assert len(trend) == 2
    assert trend[0]["date"] == "2024-09-01" and trend[0]["total_value"] == 12000.0
    assert trend[0]["account_values"][loan_id] == -18000.0
    assert trend[1]["date"] == "2024-10-01" and trend[1]["total_value"] == 12250.0
    assert trend[1]["account_values"][loan_id] == -17750.0

    # Budgets, checking records, and snapshots still reject loan accounts
    budget_res = api_context.post(
        "/api/v1/budgets",
        data={"name": "Daily", "daily_spend_limit": 50, "account_ids": [loan_id], "excluded_category_ids": []},
        headers=owner_headers,
    )
    assert budget_res.status == 400 and budget_res.json()["error"] == "INVALID_ACCOUNT_TYPE"

    chk_rec = api_context.post(
        f"/api/v1/accounts/{loan_id}/records",
        data={"value": -300, "date_sent": "2024-10-01", "entity": "Loan Servicer"},
        headers=owner_headers,
    )
    assert chk_rec.status == 400 and chk_rec.json()["error"] == "INVALID_ACCOUNT_TYPE"
