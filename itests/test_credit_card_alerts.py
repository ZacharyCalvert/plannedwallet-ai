import uuid
from playwright.sync_api import APIRequestContext
from conftest import compute_totp_code

TEST_PASSWORD = "ComplexPassword123!"


def _create_user_and_token(api_context: APIRequestContext) -> tuple[dict, dict]:
    uid = uuid.uuid4().hex[:8]
    user_data = {
        "username": f"cc_alert_{uid}",
        "email": f"cc_alert_{uid}@example.com",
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
    headers = {"Authorization": f"Bearer {token_res.json()['access_token']}"}
    return user_data, headers


def test_credit_card_alert_lifecycle_clamping_and_rbac(api_context: APIRequestContext):
    """Verify credit card alert create, patch/clear, 1-month Paid clamping, and RBAC."""
    _, owner_headers = _create_user_and_token(api_context)
    reader_user, reader_headers = _create_user_and_token(api_context)

    # Non-credit-card account rejects alert fields
    bad_res = api_context.post(
        "/api/v1/accounts",
        data={
            "name": "Everyday Checking",
            "type": "checking",
            "description": "Primary checking",
            "alert_day": 15,
        },
        headers=owner_headers,
    )
    assert bad_res.status == 400
    assert bad_res.json()["error"] == "INVALID_ACCOUNT_TYPE"

    # Create credit card account with alert_on=2026-01-31 and alert_day=31
    create_res = api_context.post(
        "/api/v1/accounts",
        data={
            "name": "Rewards Card",
            "type": "credit card",
            "description": "Monthly rewards card",
            "alert_on": "2026-01-31",
            "alert_day": 31,
        },
        headers=owner_headers,
    )
    assert create_res.status == 201, create_res.text()
    acc = create_res.json()
    assert acc["alert_on"] == "2026-01-31"
    assert acc["alert_day"] == 31
    account_id = acc["id"]

    # Share read-only access with reader_user
    share_res = api_context.post(
        f"/api/v1/accounts/{account_id}/access",
        data={"user_id": reader_user["id"], "access_level": "read"},
        headers=owner_headers,
    )
    assert share_res.status in (200, 201), share_res.text()

    # Read-only user sees alert_on / alert_day in GET /accounts
    list_res = api_context.get("/api/v1/accounts", headers=reader_headers)
    assert list_res.status == 200
    shared_accs = [a for a in list_res.json() if a["id"] == account_id]
    assert len(shared_accs) == 1
    assert shared_accs[0]["alert_on"] == "2026-01-31"
    assert shared_accs[0]["alert_day"] == 31

    # Read-only user gets 403 on Paid
    forbidden_res = api_context.post(
        f"/api/v1/accounts/{account_id}/alert/paid",
        data={"as_of_date": "2026-04-05"},
        headers=reader_headers,
    )
    assert forbidden_res.status == 403

    # Owner marks Paid twice: Jan 31 -> Feb 28 -> Mar 31 (strictly 1 month at a time, preserving day 31)
    paid1 = api_context.post(
        f"/api/v1/accounts/{account_id}/alert/paid",
        data={"as_of_date": "2026-04-05"},
        headers=owner_headers,
    )
    assert paid1.status == 200, paid1.text()
    assert paid1.json()["alert_on"] == "2026-02-28"
    assert paid1.json()["alert_day"] == 31

    paid2 = api_context.post(
        f"/api/v1/accounts/{account_id}/alert/paid",
        data={"as_of_date": "2026-04-05"},
        headers=owner_headers,
    )
    assert paid2.status == 200, paid2.text()
    assert paid2.json()["alert_on"] == "2026-03-31"
    assert paid2.json()["alert_day"] == 31

    # PATCH clears alert when set to null
    patch_res = api_context.patch(
        f"/api/v1/accounts/{account_id}",
        data={"alert_on": None},
        headers=owner_headers,
    )
    assert patch_res.status == 200, patch_res.text()
    assert patch_res.json().get("alert_on") is None
    assert patch_res.json().get("alert_day") is None
