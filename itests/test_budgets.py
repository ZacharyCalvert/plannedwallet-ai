from datetime import date, timedelta
from playwright.sync_api import APIRequestContext
from conftest import decode_jwt_unverified
from test_checking import create_authenticated_user


def test_budgets_auto_custom_and_validation(api_context: APIRequestContext):
    """Verify auto mode (income > bills), zero-income custom daily limit, account type filtering, and owner isolation."""
    _, owner_token = create_authenticated_user(api_context)
    _, other_token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {owner_token}"}
    other_headers = {"Authorization": f"Bearer {other_token}"}

    chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Checking", "type": "checking", "description": "Budget checking"},
        headers=headers,
    ).json()
    snap = api_context.post(
        "/api/v1/accounts",
        data={"name": "Retirement Snapshot", "type": "snapshot", "description": "Non-budget snapshot"},
        headers=headers,
    ).json()

    bill = api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk["id"], "amount": -3650.0, "frequency": "yearly", "name": "Insurance", "entity": "Annual Insurance"},
        headers=headers,
    ).json()
    inc = api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk["id"], "amount": 7300.0, "frequency": "yearly", "name": "Paycheck", "entity": "Employer Payroll"},
        headers=headers,
    ).json()

    # Auto mode rejected when bills >= income
    deficit = api_context.post(
        "/api/v1/budgets",
        data={"name": "Deficit Budget", "account_ids": [chk["id"]], "recurring_transaction_ids": [bill["id"]]},
        headers=headers,
    )
    assert deficit.status == 400, deficit.text()
    assert deficit.json()["error"] == "BUDGET_EXCEEDS_INCOME"

    # Snapshot account rejected
    bad_acc = api_context.post(
        "/api/v1/budgets",
        data={"name": "Bad Snapshot Budget", "custom_daily_spend": 50.0, "account_ids": [snap["id"]]},
        headers=headers,
    )
    assert bad_acc.status == 400, bad_acc.text()

    # Zero-income explicit daily limit succeeds (e.g. living off savings)
    custom_res = api_context.post(
        "/api/v1/budgets",
        data={"name": "Savings Runway", "description": "Living off savings", "custom_daily_spend": 80.0, "account_ids": [chk["id"]]},
        headers=headers,
    )
    assert custom_res.status == 201, custom_res.text()
    custom_budget = custom_res.json()
    assert custom_budget["daily_spend_limit"] == 80.0
    assert custom_budget["daily_income"] == 0.0

    # Auto mode with income ($20/day) > bills ($10/day) -> $10/day
    auto_res = api_context.post(
        "/api/v1/budgets",
        data={"name": "Household Spending", "account_ids": [chk["id"]], "recurring_transaction_ids": [inc["id"], bill["id"]]},
        headers=headers,
    )
    assert auto_res.status == 201, auto_res.text()
    auto_budget = auto_res.json()
    assert auto_budget["daily_income"] == 20.0
    assert auto_budget["daily_bills"] == 10.0
    assert auto_budget["daily_spend_limit"] == 10.0

    # Owner isolation
    assert api_context.get(f"/api/v1/budgets/{auto_budget['id']}", headers=other_headers).status == 404
    assert api_context.get(f"/api/v1/budgets/{auto_budget['id']}/view", headers=other_headers).status == 404

    # List returns both budgets
    listed = api_context.get("/api/v1/budgets", headers=headers)
    assert listed.status == 200
    assert len(listed.json()) == 2

    # Hard delete removes budget cleanly
    assert api_context.delete(f"/api/v1/budgets/{custom_budget['id']}", headers=headers).status == 204
    assert api_context.get(f"/api/v1/budgets/{custom_budget['id']}", headers=headers).status == 404


def test_budgets_variance_transfers_refunds_and_pins(api_context: APIRequestContext):
    """Verify symmetric bill variance, +/-5 day credit card payment exclusion, unlinked refunds, recurring apply, and pinning."""
    user, token = create_authenticated_user(api_context)
    username = user["username"]
    is_subscriber = bool(decode_jwt_unverified(token).get("subscriber", False))
    headers = {"Authorization": f"Bearer {token}"}

    chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "Everyday Checking", "type": "checking", "description": "Checking account"},
        headers=headers,
    ).json()
    cc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Everyday Credit Card", "type": "credit card", "description": "Credit card account"},
        headers=headers,
    ).json()

    bill = api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk["id"], "amount": -150.0, "frequency": "monthly", "name": "Electric", "entity": "Electric Utility"},
        headers=headers,
    ).json()
    inc = api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk["id"], "amount": 36500.0, "frequency": "yearly", "name": "Paycheck", "entity": "Employer Payroll"},
        headers=headers,
    ).json()

    today = date.today()
    d0 = (today - timedelta(days=3)).isoformat()
    d1 = (today - timedelta(days=2)).isoformat()
    d2 = (today - timedelta(days=1)).isoformat()
    d3 = today.isoformat()

    bud_res = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Household Budget",
            "start_date": d0,
            "custom_daily_spend": 50.0,
            "account_ids": [chk["id"], cc["id"]],
            "recurring_transaction_ids": [bill["id"], inc["id"]],
        },
        headers=headers,
    )
    assert bud_res.status == 201, bud_res.text()
    bud = bud_res.json()

    # Day 0: $40 grocery spend on CC + paired internal transfer (-$500 checking d0 / +$500 CC d2 -> excluded!)
    assert api_context.post(f"/api/v1/accounts/{cc['id']}/records", data={"value": -40.0, "date_sent": d0, "entity": "Corner Grocery"}, headers=headers).status == 201
    assert api_context.post(f"/api/v1/accounts/{chk['id']}/records", data={"value": -500.0, "date_sent": d0, "entity": "Card Payment"}, headers=headers).status == 201
    assert api_context.post(f"/api/v1/accounts/{cc['id']}/records", data={"value": 500.0, "date_sent": d2, "entity": "Payment Received"}, headers=headers).status == 201

    # Day 1: Apply recurring bill (-$150), then edit actual amount to -$180 (+$30 overage); plus manually excluded -$200
    applied = api_context.post(
        f"/api/v1/recurring-transactions/{bill['id']}/apply",
        data={"date": d1},
        headers=headers,
    )
    assert applied.status == 201, applied.text()
    applied_rec = applied.json()["record"]
    assert applied_rec["recurring_transaction_id"] == bill["id"]
    upd_rec = api_context.put(
        f"/api/v1/accounts/{chk['id']}/records/{applied_rec['id']}",
        data={
            "value": -180.0,
            "date_sent": d1,
            "entity": "Electric Utility",
            "recurring_transaction_id": bill["id"],
            "exclude_from_budget": False,
        },
        headers=headers,
    )
    assert upd_rec.status == 200, upd_rec.text()
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={"value": -200.0, "date_sent": d1, "entity": "Manual Transfer", "exclude_from_budget": True},
        headers=headers,
    ).status == 201

    # Day 2: Variable bill underage (-$110 vs -$150 => -$40 credit) + linked income +$2000 (0) + -$100 spend => net spend $60 (daily fail)
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={"value": -110.0, "date_sent": d2, "entity": "Electric Utility", "recurring_transaction_id": bill["id"]},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={"value": 2000.0, "date_sent": d2, "entity": "Employer Payroll", "recurring_transaction_id": inc["id"]},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{cc['id']}/records",
        data={"value": -100.0, "date_sent": d2, "entity": "Hardware Store"},
        headers=headers,
    ).status == 201

    # Day 3: Unlinked merchant refund +$25 + -$10 coffee => net spend -$15 (variance +$65)
    assert api_context.post(f"/api/v1/accounts/{cc['id']}/records", data={"value": 25.0, "date_sent": d3, "entity": "Hardware Return"}, headers=headers).status == 201
    assert api_context.post(f"/api/v1/accounts/{cc['id']}/records", data={"value": -10.0, "date_sent": d3, "entity": "Coffee Shop"}, headers=headers).status == 201

    view_res = api_context.get(f"/api/v1/budgets/{bud['id']}/view?as_of_date={d3}", headers=headers)
    assert view_res.status == 200, view_res.text()
    view = view_res.json()
    points = view["daily_points"]
    assert len(points) == 4
    assert [round(p["spend"], 2) for p in points] == [40.0, 30.0, 60.0, -15.0]
    assert view["days_under_daily"] == 3
    assert view["days_failed_daily"] == 1
    assert view["days_under_cumulative"] == 4
    assert view["days_failed_cumulative"] == 0
    assert round(view["total_variance"], 2) == 85.0

    # Same-day as_of_date == start_date yields strictly 1 day AND still pairs the -$500 debit on d0 with the +$500 credit on d2 (+2 days after as_of_date)
    one_day_res = api_context.get(f"/api/v1/budgets/{bud['id']}/view?as_of_date={d0}", headers=headers)
    assert one_day_res.status == 200, one_day_res.text()
    assert one_day_res.json()["total_days"] == 1
    assert len(one_day_res.json()["daily_points"]) == 1
    assert round(one_day_res.json()["daily_points"][0]["spend"], 2) == 40.0

    # Deleting linked income transitions an auto-mode budget cleanly to a persisted custom_daily_spend fallback,
    # and a metadata-only rename does NOT fail with BUDGET_EXCEEDS_INCOME or create a duplicate budget_history row.
    auto_bud = api_context.post(
        "/api/v1/budgets",
        data={
            "name": "Auto Mode Budget",
            "start_date": d0,
            "account_ids": [chk["id"]],
            "recurring_transaction_ids": [inc["id"], bill["id"]],
        },
        headers=headers,
    ).json()
    expected_fallback_limit = auto_bud["daily_spend_limit"]
    assert api_context.delete(f"/api/v1/recurring-transactions/{inc['id']}", headers=headers).status == 204
    after_inc_del = api_context.get(f"/api/v1/budgets/{auto_bud['id']}", headers=headers)
    assert after_inc_del.status == 200
    assert after_inc_del.json()["custom_daily_spend"] == expected_fallback_limit

    hist_before = api_context.get(f"/api/v1/budgets/{auto_bud['id']}/view?as_of_date={d3}", headers=headers).json()["history"]
    rename_res = api_context.put(
        f"/api/v1/budgets/{auto_bud['id']}",
        data={
            "name": "Auto Mode Renamed",
            "description": "Metadata only",
            "custom_daily_spend": expected_fallback_limit,
            "as_of_date": d3,
        },
        headers=headers,
    )
    assert rename_res.status == 200, rename_res.text()
    hist_after = api_context.get(f"/api/v1/budgets/{auto_bud['id']}/view?as_of_date={d3}", headers=headers).json()["history"]
    assert len(hist_after) == len(hist_before)

    # Pinning a budget via settings works for subscriber, returns 403 for basic
    pin_res = api_context.patch(
        f"/api/v1/users/{username}/settings",
        data={"pinned_balances": [{"kind": "budget", "id": bud["id"]}]},
        headers=headers,
    )
    if is_subscriber:
        assert pin_res.status == 200, pin_res.text()
        assert pin_res.json()["settings"]["pinned_balances"] == [{"kind": "budget", "id": bud["id"]}]
    else:
        assert pin_res.status == 403, pin_res.text()
        assert pin_res.json()["error"] == "PREMIUM_REQUIRED"
