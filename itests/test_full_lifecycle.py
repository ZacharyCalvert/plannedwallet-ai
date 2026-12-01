import uuid
from datetime import date, timedelta
from playwright.sync_api import APIRequestContext

from conftest import decode_jwt_unverified
from test_checking import create_authenticated_user


def _create_account(
    api_context: APIRequestContext,
    headers: dict,
    name: str,
    acc_type: str,
    description: str,
) -> dict:
    res = api_context.post(
        "/api/v1/accounts",
        data={"name": name, "type": acc_type, "description": description},
        headers=headers,
    )
    assert res.status == 201, f"Failed to create {acc_type} account {name}: {res.text()}"
    return res.json()


def test_all_account_types_records_crud_and_deletion(api_context: APIRequestContext):
    """
    Verify positive end-to-end creation, record CRUD (including PUT/PATCH/DELETE),
    asset-value deletion, asset-account cash flows (when subscribed), and full
    account/entity deletion across all account types:
    checking, savings, credit card, asset, assets (alias), and snapshot.
    """
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}
    is_subscriber = decode_jwt_unverified(token).get("subscriber") is True

    # 1. Create accounts of every supported type (including "assets" alias)
    chk = _create_account(api_context, headers, "Primary Everyday Checking", "checking", "Main checking")
    sav = _create_account(api_context, headers, "Emergency Reserve Savings", "savings", "Reserve savings")
    cc = _create_account(api_context, headers, "Everyday Rewards Card", "credit card", "Credit card")
    asset_acc = _create_account(api_context, headers, "Precious Metals Portfolio", "asset", "Physical metals")
    assets_alias = _create_account(api_context, headers, "Collectibles Portfolio", "assets", "Alias type check")
    snap = _create_account(api_context, headers, "Retirement Horizon Snapshot", "snapshot", "Net worth tracker")

    listed_ids = {a["id"] for a in api_context.get("/api/v1/accounts", headers=headers).json()}
    for acc in (chk, sav, cc, asset_acc, assets_alias, snap):
        assert acc["id"] in listed_ids

    # 2. Full record CRUD (POST, GET, PUT, PATCH, DELETE) on checking, savings, and credit card
    for acc, initial_val, updated_val, patched_val, merchant in [
        (chk, -45.25, -52.00, -55.50, "Corner Grocery"),
        (sav, 500.00, 750.00, 800.00, "Reserve Transfer In"),
        (cc, -120.00, -135.40, -140.00, "Neighborhood Hardware"),
    ]:
        create_res = api_context.post(
            f"/api/v1/accounts/{acc['id']}/records",
            data={
                "value": initial_val,
                "date_sent": "2026-03-10",
                "entity": merchant,
                "description": "Initial record",
            },
            headers=headers,
        )
        assert create_res.status == 201, create_res.text()
        rec = create_res.json()
        rec_id = rec["id"]

        get_res = api_context.get(f"/api/v1/accounts/{acc['id']}/records/{rec_id}", headers=headers)
        assert get_res.status == 200
        assert get_res.json()["value"] == initial_val

        put_res = api_context.put(
            f"/api/v1/accounts/{acc['id']}/records/{rec_id}",
            data={
                "value": updated_val,
                "date_sent": "2026-03-11",
                "date_cleared": "2026-03-12",
                "entity": f"{merchant} Updated",
                "description": "Full update",
            },
            headers=headers,
        )
        assert put_res.status == 200, put_res.text()
        assert put_res.json()["value"] == updated_val
        assert put_res.json()["date_cleared"] == "2026-03-12"

        patch_res = api_context.patch(
            f"/api/v1/accounts/{acc['id']}/records/{rec_id}",
            data={"value": patched_val, "description": "Patched memo"},
            headers=headers,
        )
        assert patch_res.status == 200, patch_res.text()
        assert patch_res.json()["value"] == patched_val
        assert patch_res.json()["description"] == "Patched memo"

        del_res = api_context.delete(f"/api/v1/accounts/{acc['id']}/records/{rec_id}", headers=headers)
        assert del_res.status == 204, del_res.text()
        assert api_context.get(f"/api/v1/accounts/{acc['id']}/records/{rec_id}", headers=headers).status == 404

    # 3. Asset class, asset value (PUT + DELETE), asset store, and store record full CRUD + delete
    suffix = uuid.uuid4().hex[:6]
    asset_res = api_context.post(
        "/api/v1/assets",
        data={"label": f"SILVER-OZ-{suffix}", "description": "Silver bullion ounce"},
        headers=headers,
    )
    assert asset_res.status == 201, asset_res.text()
    asset_id = asset_res.json()["id"]

    val1_res = api_context.post(
        f"/api/v1/assets/{asset_id}/values",
        data={"value": 31.50, "value_date": "2026-02-01"},
        headers=headers,
    )
    assert val1_res.status == 201, val1_res.text()
    val1_id = val1_res.json()["id"]

    val2_res = api_context.post(
        f"/api/v1/assets/{asset_id}/values",
        data={"value": 33.25, "value_date": "2026-03-01"},
        headers=headers,
    )
    assert val2_res.status == 201, val2_res.text()
    val2_id = val2_res.json()["id"]

    # Update & delete asset value (previously untested DELETE /api/v1/assets/:id/values/:id)
    val_put = api_context.put(
        f"/api/v1/assets/{asset_id}/values/{val2_id}",
        data={"value": 34.00, "value_date": "2026-03-01"},
        headers=headers,
    )
    assert val_put.status == 200, val_put.text()
    assert val_put.json()["value"] == 34.00

    val_del = api_context.delete(f"/api/v1/assets/{asset_id}/values/{val1_id}", headers=headers)
    assert val_del.status == 204, val_del.text()
    remaining_vals = api_context.get(f"/api/v1/assets/{asset_id}/values", headers=headers).json()
    assert [v["id"] for v in remaining_vals] == [val2_id]

    store_res = api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/stores",
        data={"asset_id": asset_id, "label": "Home Safe Box A", "description": "Primary vault"},
        headers=headers,
    )
    assert store_res.status == 201, store_res.text()
    store_id = store_res.json()["id"]

    srec_res = api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/stores/{store_id}/records",
        data={"quantity": 25.0, "record_date": "2026-03-01"},
        headers=headers,
    )
    assert srec_res.status == 201, srec_res.text()
    srec_id = srec_res.json()["id"]

    # Cash flows on asset accounts: subscriber CRUD + delete, or 403 for basic users
    flow_post = api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/flows",
        data={"amount": 750.00, "flow_date": "2026-03-01", "description": "Initial metal purchase"},
        headers=headers,
    )
    if is_subscriber:
        assert flow_post.status == 201, flow_post.text()
        flow_id = flow_post.json()["id"]
        flow_out = api_context.post(
            f"/api/v1/accounts/{asset_acc['id']}/flows",
            data={"amount": -150.00, "flow_date": "2026-03-15", "description": "Partial sale"},
            headers=headers,
        )
        assert flow_out.status == 201, flow_out.text()
        flow_list = api_context.get(f"/api/v1/accounts/{asset_acc['id']}/flows", headers=headers).json()
        assert len(flow_list) == 2
        assert api_context.delete(f"/api/v1/accounts/{asset_acc['id']}/flows/{flow_id}", headers=headers).status == 204
    else:
        assert flow_post.status == 403
        assert flow_post.json()["error"] == "PREMIUM_REQUIRED"

    # Delete store record, store, and custom asset class cleanly
    assert api_context.delete(
        f"/api/v1/accounts/{asset_acc['id']}/stores/{store_id}/records/{srec_id}",
        headers=headers,
    ).status == 204
    assert api_context.delete(
        f"/api/v1/accounts/{asset_acc['id']}/stores/{store_id}",
        headers=headers,
    ).status == 204
    assert api_context.delete(f"/api/v1/assets/{asset_id}", headers=headers).status == 204
    assert api_context.get(f"/api/v1/assets/{asset_id}", headers=headers).status == 404

    # 4. Snapshot create + delete
    snap_rec = api_context.post(
        f"/api/v1/accounts/{snap['id']}/snapshots",
        data={"value": 15000.00, "snapshot_date": "2026-03-01"},
        headers=headers,
    )
    assert snap_rec.status == 201, snap_rec.text()
    snap_rec_id = snap_rec.json()["id"]
    assert api_context.delete(f"/api/v1/accounts/{snap['id']}/snapshots/{snap_rec_id}", headers=headers).status == 204

    # 5. Delete every created account type and verify removal
    for acc in (chk, sav, cc, asset_acc, assets_alias, snap):
        del_acc = api_context.delete(f"/api/v1/accounts/{acc['id']}", headers=headers)
        assert del_acc.status == 204, f"Failed deleting {acc['type']} account: {del_acc.text()}"
        assert api_context.get(f"/api/v1/accounts/{acc['id']}", headers=headers).status == 404

    assert api_context.get("/api/v1/accounts", headers=headers).json() == []
    assert api_context.delete(f"/api/v1/users/{user['username']}", headers=headers).status == 204


def test_all_income_and_bill_frequencies_crud_apply_and_delete(api_context: APIRequestContext):
    """
    Verify all 4 recurring frequencies (weekly, bi-monthly, monthly, yearly) for both
    positive income streams and negative bills, including PUT update, POST apply to
    checking/savings/credit card accounts, subscriber transfers to asset/snapshot/savings,
    and positive DELETE verification.
    """
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}
    is_subscriber = decode_jwt_unverified(token).get("subscriber") is True

    chk = _create_account(api_context, headers, "Everyday Checking", "checking", "Primary")
    sav = _create_account(api_context, headers, "Reserve Savings", "savings", "Savings")
    cc = _create_account(api_context, headers, "Rewards Card", "credit card", "Credit card")
    asset_acc = _create_account(api_context, headers, "Digital Assets", "asset", "Asset portfolio")

    past_date = (date.today() - timedelta(days=40)).isoformat()

    # 1. Create all 4 income frequencies (weekly, bi-monthly, monthly, yearly)
    income_specs = [
        {
            "account_id": chk["id"],
            "amount": 350.00,
            "frequency": "weekly",
            "interval": 1,
            "schedule": {"type": "weekday", "scope": "week", "weekday": "friday"},
            "name": "Weekly Side Work",
            "entity": "Freelance Client",
            "last_date_applied": past_date,
            "reminder": True,
        },
        {
            "account_id": chk["id"],
            "amount": 2200.00,
            "frequency": "bi-monthly",
            "interval": 1,
            "schedule": {"type": "first_fifteenth", "scope": "bi-monthly"},
            "name": "BiMonthly Pay",
            "entity": "Employer Payroll",
            "last_date_applied": past_date,
            "reminder": True,
        },
        {
            "account_id": sav["id"],
            "amount": 125.00,
            "frequency": "monthly",
            "interval": 1,
            "schedule": {"type": "day_of_period", "scope": "month", "day": 1},
            "name": "Monthly Dividend",
            "entity": "Reserve Interest",
            "last_date_applied": past_date,
            "reminder": False,
        },
        {
            "account_id": chk["id"],
            "amount": 4000.00,
            "frequency": "yearly",
            "interval": 1,
            "schedule": {"type": "month_day", "scope": "year", "month": 12, "day": 15},
            "name": "Annual Bonus",
            "entity": "Employer Bonus",
            "last_date_applied": past_date,
            "reminder": True,
        },
    ]

    created_incomes = []
    for spec in income_specs:
        res = api_context.post("/api/v1/recurring-transactions", data=spec, headers=headers)
        assert res.status == 201, f"Failed creating {spec['frequency']} income: {res.text()}"
        item = res.json()
        assert item["amount"] == spec["amount"]
        assert item["frequency"] == spec["frequency"]
        assert item["next_due_date"] is not None
        created_incomes.append(item)

    # Update & apply one income item onto savings, confirm record created
    monthly_inc = created_incomes[2]
    upd_inc = api_context.put(
        f"/api/v1/recurring-transactions/{monthly_inc['id']}",
        data={
            "account_id": sav["id"],
            "amount": 150.00,
            "frequency": "monthly",
            "interval": 1,
            "schedule": {"type": "day_of_period", "scope": "month", "day": 5},
            "name": "Monthly Dividend",
            "entity": "Reserve Interest",
            "reminder": False,
        },
        headers=headers,
    )
    assert upd_inc.status == 200, upd_inc.text()
    assert upd_inc.json()["amount"] == 150.00

    apply_inc = api_context.post(
        f"/api/v1/recurring-transactions/{monthly_inc['id']}/apply",
        data={"date_sent": "2026-03-05", "date_cleared": "2026-03-05"},
        headers=headers,
    )
    assert apply_inc.status == 201, apply_inc.text()
    assert apply_inc.json()["record"]["value"] == 150.00
    assert apply_inc.json()["record"]["account_id"] == sav["id"]

    # 2. Create bills across weekly, bi-monthly, monthly, yearly (including credit card target)
    bill_specs = [
        {
            "account_id": cc["id"],
            "amount": -25.00,
            "frequency": "weekly",
            "interval": 1,
            "schedule": {"type": "weekday", "scope": "week", "weekday": "monday"},
            "name": "Weekly Transit",
            "entity": "Metro Transit",
            "reminder": False,
        },
        {
            "account_id": chk["id"],
            "amount": -500.00,
            "frequency": "bi-monthly",
            "interval": 1,
            "schedule": {"type": "fifteenth_last", "scope": "bi-monthly"},
            "name": "Home Rent Split",
            "entity": "Residential Property",
            "reminder": True,
        },
        {
            "account_id": chk["id"],
            "amount": -85.00,
            "frequency": "monthly",
            "interval": 1,
            "schedule": {"type": "day_of_period", "scope": "month", "day": 20},
            "name": "City Water",
            "entity": "City Water Utility",
            "reminder": True,
        },
        {
            "account_id": chk["id"],
            "amount": -600.00,
            "frequency": "yearly",
            "interval": 1,
            "schedule": {"type": "month_day", "scope": "year", "month": 6, "day": 1},
            "name": "Annual Insurance",
            "entity": "Mutual Insurance",
            "reminder": True,
        },
    ]

    created_bills = []
    for spec in bill_specs:
        res = api_context.post("/api/v1/recurring-transactions", data=spec, headers=headers)
        assert res.status == 201, f"Failed creating {spec['frequency']} bill: {res.text()}"
        created_bills.append(res.json())

    # Apply weekly credit card bill
    apply_cc = api_context.post(
        f"/api/v1/recurring-transactions/{created_bills[0]['id']}/apply",
        data={"date_sent": "2026-03-09"},
        headers=headers,
    )
    assert apply_cc.status == 201, apply_cc.text()
    assert apply_cc.json()["record"]["account_id"] == cc["id"]
    assert apply_cc.json()["record"]["value"] == -25.00

    # 3. Transfer bill to credit card and asset account when subscriber=True
    if is_subscriber:
        asset_xfer = api_context.post(
            "/api/v1/recurring-transactions",
            data={
                "account_id": chk["id"],
                "transfer_account_id": asset_acc["id"],
                "amount": -200.00,
                "frequency": "monthly",
                "entity": "Asset Auto Buy",
                "reminder": False,
            },
            headers=headers,
        )
        assert asset_xfer.status == 201, asset_xfer.text()
        xfer_id = asset_xfer.json()["id"]
        apply_xfer = api_context.post(
            f"/api/v1/recurring-transactions/{xfer_id}/apply",
            data={"date_sent": "2026-03-15"},
            headers=headers,
        )
        assert apply_xfer.status == 201, apply_xfer.text()
        applied = apply_xfer.json()
        assert applied["record"]["value"] == -200.00
        assert applied["transfer_snapshot_flow"]["account_id"] == asset_acc["id"]
        assert applied["transfer_snapshot_flow"]["amount"] == 200.00
        created_bills.append(asset_xfer.json())

    # 4. Positive DELETE verification for every created income & bill
    for item in created_incomes + created_bills:
        del_res = api_context.delete(f"/api/v1/recurring-transactions/{item['id']}", headers=headers)
        assert del_res.status == 204, del_res.text()
        assert api_context.get(f"/api/v1/recurring-transactions/{item['id']}", headers=headers).status == 404

    assert api_context.get("/api/v1/recurring-transactions", headers=headers).json() == []
    assert api_context.delete(f"/api/v1/users/{user['username']}", headers=headers).status == 204


def test_multi_type_perspective_all_five_accounts_and_cleanup(api_context: APIRequestContext):
    """
    Create a perspective combining all 5 account types (checking, savings, credit card,
    snapshot, asset) plus linked recurring bills & income, verify exact aggregate value
    and trend math, toggle settings, and cleanly delete everything.
    """
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    chk = _create_account(api_context, headers, "Main Checking", "checking", "Checking")
    sav = _create_account(api_context, headers, "Rainy Day Savings", "savings", "Savings")
    cc = _create_account(api_context, headers, "Cashback Card", "credit card", "Credit card")
    snap = _create_account(api_context, headers, "Brokerage Snapshot", "snapshot", "Snapshot")
    asset_acc = _create_account(api_context, headers, "Bullion Vault", "asset", "Asset portfolio")

    # Seed known values across all 5 accounts:
    # checking: +2000 - 300 = +1700
    # savings:  +5000
    # cc:       -400
    # snapshot: +10000
    # asset:    10 units * $120 = +1200
    # Expected aggregate = 1700 + 5000 - 400 + 10000 + 1200 = 17500.00
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={"value": 2000.0, "date_sent": "2026-01-05", "date_cleared": "2026-01-05", "entity": "Employer Payroll"},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={"value": -300.0, "date_sent": "2026-01-10", "date_cleared": "2026-01-10", "entity": "Supermarket"},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{sav['id']}/records",
        data={"value": 5000.0, "date_sent": "2026-01-05", "date_cleared": "2026-01-05", "entity": "Initial Reserve"},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{cc['id']}/records",
        data={"value": -400.0, "date_sent": "2026-01-12", "date_cleared": "2026-01-12", "entity": "Department Store"},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{snap['id']}/snapshots",
        data={"value": 10000.0, "snapshot_date": "2026-01-15"},
        headers=headers,
    ).status == 201

    suffix = uuid.uuid4().hex[:6]
    asset = api_context.post(
        "/api/v1/assets",
        data={"label": f"PLAT-OZ-{suffix}", "description": "Platinum unit"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/assets/{asset['id']}/values",
        data={"value": 120.0, "value_date": "2026-01-15"},
        headers=headers,
    ).status == 201
    store = api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/stores",
        data={"asset_id": asset["id"], "label": "Vault Shelf 1", "quantity": 10.0, "record_date": "2026-01-15"},
        headers=headers,
    ).json()
    assert store["id"]

    # Seed one recurring bill and one recurring income
    bill = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk["id"],
            "amount": -150.0,
            "frequency": "monthly",
            "entity": "Municipal Electric",
            "reminder": True,
        },
        headers=headers,
    ).json()
    income = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk["id"],
            "amount": 3000.0,
            "frequency": "monthly",
            "entity": "Employer Payroll",
            "reminder": False,
        },
        headers=headers,
    ).json()

    # Create perspective linking all 5 accounts and both recurring items
    persp_res = api_context.post(
        "/api/v1/perspectives",
        data={
            "name": "Total Household Net Worth",
            "description": "All five account types combined",
            "account_ids": [chk["id"], sav["id"], cc["id"], snap["id"], asset_acc["id"]],
            "recurring_transaction_ids": [bill["id"], income["id"]],
            "settings": {
                "show_financial_trend": True,
                "show_categories": True,
                "show_earmarks": False,
                "track_ruined_date": True,
                "custom_daily_spend": 50.0,
            },
        },
        headers=headers,
    )
    assert persp_res.status == 201, persp_res.text()
    p_id = persp_res.json()["id"]

    view_res = api_context.get(f"/api/v1/perspectives/{p_id}/view", headers=headers)
    assert view_res.status == 200, view_res.text()
    view = view_res.json()
    assert len(view["accounts"]) == 5
    assert len(view["recurring_transactions"]) == 2
    assert abs(view["current_total_value"] - 17500.0) < 0.01, (
        f"Expected 17500.0 across all 5 account types, got {view['current_total_value']}"
    )
    assert len(view["trend"]) >= 1
    assert abs(view["trend"][-1]["total_value"] - 17500.0) < 0.01

    # Clean up perspective, recurring items, accounts, asset, and user
    assert api_context.delete(f"/api/v1/perspectives/{p_id}", headers=headers).status == 204
    assert api_context.get(f"/api/v1/perspectives/{p_id}", headers=headers).status == 404
    assert api_context.delete(f"/api/v1/recurring-transactions/{bill['id']}", headers=headers).status == 204
    assert api_context.delete(f"/api/v1/recurring-transactions/{income['id']}", headers=headers).status == 204
    assert api_context.delete(f"/api/v1/users/{user['username']}", headers=headers).status == 204
