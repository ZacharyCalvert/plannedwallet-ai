import uuid
from playwright.sync_api import APIRequestContext
from conftest import compute_totp_code

TEST_PASSWORD = "ComplexPassword123!"


def _create_user_and_headers(api_context: APIRequestContext) -> tuple[dict, dict]:
    uid = uuid.uuid4().hex[:8]
    user_data = {
        "username": f"budget_{uid}",
        "email": f"budget_{uid}@example.com",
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


def test_budget_by_spend_crud_shared_accounts_and_decoupled_deletes(api_context: APIRequestContext):
    """Verify Budget by Spend CRUD, shared read accounts, validation, and decoupled account delete."""
    _, owner_headers = _create_user_and_headers(api_context)
    reader_user, reader_headers = _create_user_and_headers(api_context)

    # Owner creates checking + credit card + snapshot accounts
    chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "Main Checking", "type": "checking", "description": "Checking"},
        headers=owner_headers,
    ).json()
    cc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Rewards Card", "type": "credit card", "description": "Credit card"},
        headers=owner_headers,
    ).json()
    snap = api_context.post(
        "/api/v1/accounts",
        data={"name": "Brokerage", "type": "snapshot", "description": "Snapshot"},
        headers=owner_headers,
    ).json()

    # Share checking read-only with reader_user
    share_res = api_context.post(
        f"/api/v1/accounts/{chk['id']}/access",
        data={"user_id": reader_user["id"], "access_level": "read"},
        headers=owner_headers,
    )
    assert share_res.status in (200, 201), share_res.text()

    # Reject snapshot account in budget
    bad_acc = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Bad Budget",
            "description": "Snapshot not allowed",
            "daily_spend_limit": 50,
            "account_ids": [snap["id"]],
            "excluded_category_ids": [],
        },
        headers=owner_headers,
    )
    assert bad_acc.status == 400
    assert bad_acc.json()["error"] == "INVALID_ACCOUNT_TYPE"

    cats = api_context.get("/api/v1/categories", headers=owner_headers).json()
    housing_id = next(c["id"] for c in cats if c["name"] == "Housing")
    groceries_id = next(c["id"] for c in cats if c["name"] == "Groceries")

    # Reader creates and updates a Budget by Spend referencing shared read-only checking
    reader_budget_res = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Reader Spend",
            "description": "Shared checking spend",
            "daily_spend_limit": 50,
            "account_ids": [chk["id"]],
            "excluded_category_ids": [housing_id],
        },
        headers=reader_headers,
    )
    assert reader_budget_res.status == 201, reader_budget_res.text()
    reader_budget = reader_budget_res.json()
    assert reader_budget["account_ids"] == [chk["id"]]
    assert reader_budget["excluded_category_ids"] == [housing_id]

    upd_res = api_context.put(
        f"/api/v1/budgets/{reader_budget['id']}",
        data={
            "name": "Reader Spend Updated",
            "description": "Updated excluded categories",
            "daily_spend_limit": 65,
            "account_ids": [chk["id"]],
            "excluded_category_ids": [housing_id, groceries_id],
        },
        headers=reader_headers,
    )
    assert upd_res.status == 200, upd_res.text()
    assert upd_res.json()["daily_spend_limit"] == 65
    assert set(upd_res.json()["excluded_category_ids"]) == {housing_id, groceries_id}

    # Owner creates a budget with checking + cc, then deletes cc: budget survives and cc is unlinked
    owner_budget = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Owner Spend",
            "description": "Checking and card",
            "daily_spend_limit": 75,
            "account_ids": [chk["id"], cc["id"]],
            "excluded_category_ids": [housing_id],
        },
        headers=owner_headers,
    ).json()
    del_cc = api_context.delete(f"/api/v1/accounts/{cc['id']}", headers=owner_headers)
    assert del_cc.status == 204

    after_del = api_context.get(f"/api/v1/budgets/{owner_budget['id']}", headers=owner_headers)
    assert after_del.status == 200
    assert after_del.json()["account_ids"] == [chk["id"]]

    # Delete budgets cleanly
    assert api_context.delete(f"/api/v1/budgets/{owner_budget['id']}", headers=owner_headers).status == 204
    assert api_context.delete(f"/api/v1/budgets/{reader_budget['id']}", headers=reader_headers).status == 204


def test_budget_by_ledger_start_date_entries_and_decoupling(api_context: APIRequestContext):
    """Verify Budget by Ledger start_date, mutable entries, and ON DELETE SET NULL decoupling."""
    _, owner_headers = _create_user_and_headers(api_context)

    chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "Ledger Checking", "type": "checking", "description": "Checking"},
        headers=owner_headers,
    ).json()

    # Create ledger budget with start_date
    ledger_res = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Ledger Discretionary",
            "budget_type": "ledger",
            "daily_spend_limit": 60,
            "start_date": "2026-04-01",
            "account_ids": [chk["id"]],
            "excluded_category_ids": [],
        },
        headers=owner_headers,
    )
    assert ledger_res.status == 201, ledger_res.text()
    ledger_budget = ledger_res.json()
    assert ledger_budget["budget_type"] == "ledger"
    assert ledger_budget["start_date"] == "2026-04-01"

    # Create, update, list ledger entry
    entry_res = api_context.post(
        f"/api/v1/budgets/{ledger_budget['id']}/entries",
        data={
            "source_account_id": chk["id"],
            "amount": -25.00,
            "entry_date": "2026-04-15",
            "entity": "Coffee Shop",
            "description": "Morning coffee",
        },
        headers=owner_headers,
    )
    assert entry_res.status == 201, entry_res.text()
    entry_id = entry_res.json()["id"]

    upd_res = api_context.put(
        f"/api/v1/budgets/{ledger_budget['id']}/entries/{entry_id}",
        data={
            "source_account_id": chk["id"],
            "amount": -18.50,
            "entry_date": "2026-04-15",
            "entity": "Coffee Shop",
            "description": "Adjusted coffee",
        },
        headers=owner_headers,
    )
    assert upd_res.status == 200, upd_res.text()
    assert upd_res.json()["amount"] == -18.50

    # Deleting source account preserves ledger budget and entry with source_account_id=None
    assert api_context.delete(f"/api/v1/accounts/{chk['id']}", headers=owner_headers).status == 204
    entries = api_context.get(f"/api/v1/budgets/{ledger_budget['id']}/entries", headers=owner_headers).json()
    assert len(entries) == 1
    assert entries[0].get("source_account_id") is None
    assert entries[0]["amount"] == -18.50

    assert api_context.delete(f"/api/v1/budgets/{ledger_budget['id']}/entries/{entry_id}", headers=owner_headers).status == 204
    assert api_context.delete(f"/api/v1/budgets/{ledger_budget['id']}", headers=owner_headers).status == 204
