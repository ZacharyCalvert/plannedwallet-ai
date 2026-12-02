from datetime import date, datetime, timedelta, timezone
from playwright.sync_api import APIRequestContext
from conftest import decode_jwt_unverified
from test_checking import create_authenticated_user


def test_recurring_schedule_frequency_validation(api_context: APIRequestContext):
    """Validate valid and invalid combinations of frequency and schedule rules."""
    _, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    valid_payloads = [
        {"amount": -65.00, "frequency": "monthly", "last_date_applied": "2026-10-01", "entity": "Internet Utility"},
        {
            "amount": 1800.00,
            "frequency": "weekly",
            "schedule": {"type": "weekday", "scope": "week", "weekday": "friday"},
            "name": "Paycheck",
            "entity": "Employer Payroll",
        },
        {
            "amount": -450.00,
            "frequency": "monthly",
            "interval": 6,
            "last_date_applied": "2026-11-16",
            "entity": "Semi-Annual Insurance",
        },
    ]

    for payload in valid_payloads:
        res = api_context.post("/api/v1/recurring-transactions", data=payload, headers=headers)
        assert res.status == 201, f"Expected 201 for {payload}: {res.text()}"
        if payload.get("interval") == 6:
            body = res.json()
            assert body["interval"] == 6
            assert body["next_due_date"] == "2027-05-16"

    invalid_payloads = [
        {"amount": 0, "frequency": "monthly", "entity": "Zero Amount"},
        {"amount": -100.00, "frequency": "monthly", "interval": 0, "entity": "Invalid Zero Interval"},
        {
            "amount": -100.00,
            "frequency": "yearly",
            "schedule": {"type": "nth_weekday", "scope": "month", "nth": 1, "weekday": "sunday"},
            "entity": "Invalid Yearly Scope",
        },
        {
            "amount": -100.00,
            "frequency": "weekly",
            "schedule": {"type": "nth_weekday", "scope": "week", "nth": 2, "weekday": "monday"},
            "entity": "Invalid Weekly Nth",
        },
    ]

    for payload in invalid_payloads:
        res = api_context.post("/api/v1/recurring-transactions", data=payload, headers=headers)
        assert res.status == 400, f"Expected 400 for invalid payload {payload}: {res.status} {res.text()}"


def test_recurring_bills_incomes_apply_names_and_cascades(api_context: APIRequestContext):
    """Test negative (bill) and positive (income) recurring transactions, short names, reminders, apply, and cascades."""
    _, owner_token = create_authenticated_user(api_context)
    _, other_token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {owner_token}"}
    other_headers = {"Authorization": f"Bearer {other_token}"}

    chk_acc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Checking", "type": "checking", "description": "Recurring checking"},
        headers=headers,
    ).json()
    snap_acc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Retirement Snapshot", "type": "snapshot", "description": "Non-record account"},
        headers=headers,
    ).json()
    custom_cat = api_context.post(
        "/api/v1/categories",
        data={"name": "Municipal Utilities"},
        headers=headers,
    ).json()

    # Short name >= 20 chars rejected
    too_long = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "amount": -125.00,
            "frequency": "monthly",
            "name": "12345678901234567890",
            "entity": "Regional Electric Utility",
        },
        headers=headers,
    )
    assert too_long.status == 400

    # Create overdue bill (< 0) and overdue income (> 0)
    overdue_applied = (date.today() - timedelta(days=45)).isoformat()
    bill_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "amount": -142.75,
            "last_date_applied": overdue_applied,
            "frequency": "monthly",
            "schedule": {"type": "day_of_period", "scope": "month", "day": 1},
            "name": "Electric",
            "entity": "City Electric Utility",
            "description": "Monthly electric service",
            "reminder": True,
        },
        headers=headers,
    )
    assert bill_res.status == 201, bill_res.text()
    bill = bill_res.json()
    assert bill["name"] == "Electric"
    assert bill["due_status"] == "overdue"

    income_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_acc["id"],
            "amount": 2500.00,
            "last_date_applied": overdue_applied,
            "frequency": "monthly",
            "schedule": {"type": "day_of_period", "scope": "month", "day": 15},
            "name": "Paycheck",
            "entity": "Employer Payroll",
            "description": "Monthly direct deposit",
            "reminder": True,
        },
        headers=headers,
    )
    assert income_res.status == 201, income_res.text()
    income = income_res.json()

    # Private isolation + reminders endpoint
    assert api_context.get(f"/api/v1/recurring-transactions/{bill['id']}", headers=other_headers).status == 404
    rem_ids = {item["id"] for item in api_context.get("/api/v1/recurring-transactions/reminders", headers=headers).json()}
    assert bill["id"] in rem_ids and income["id"] in rem_ids

    # Reject category without account & snapshot link
    assert api_context.put(
        f"/api/v1/recurring-transactions/{bill['id']}",
        data={
            "category_id": custom_cat["id"],
            "amount": -142.75,
            "frequency": "monthly",
            "name": "Electric",
            "entity": "City Electric Utility",
        },
        headers=headers,
    ).status == 400
    assert api_context.put(
        f"/api/v1/recurring-transactions/{bill['id']}",
        data={
            "account_id": snap_acc["id"],
            "amount": -142.75,
            "frequency": "monthly",
            "name": "Electric",
            "entity": "City Electric Utility",
        },
        headers=headers,
    ).status == 400

    # Link bill and apply both bill & income
    link_res = api_context.put(
        f"/api/v1/recurring-transactions/{bill['id']}",
        data={
            "account_id": chk_acc["id"],
            "category_id": custom_cat["id"],
            "amount": -142.75,
            "last_date_applied": overdue_applied,
            "frequency": "monthly",
            "schedule": {"type": "day_of_period", "scope": "month", "day": 1},
            "name": "Electric",
            "entity": "City Electric Utility",
            "description": "Monthly electric service",
            "reminder": True,
        },
        headers=headers,
    )
    assert link_res.status == 200

    apply_date = date.today().isoformat()
    applied_bill = api_context.post(
        f"/api/v1/recurring-transactions/{bill['id']}/apply",
        data={"date": apply_date},
        headers=headers,
    ).json()
    assert applied_bill["record"]["value"] == -142.75
    assert applied_bill["record"]["entity"] == "City Electric Utility"
    assert applied_bill["recurring_transaction"]["last_date_applied"] == apply_date

    applied_inc = api_context.post(
        f"/api/v1/recurring-transactions/{income['id']}/apply",
        data={"date": apply_date},
        headers=headers,
    ).json()
    assert applied_inc["record"]["value"] == 2500.00
    assert applied_inc["record"]["entity"] == "Employer Payroll"
    assert applied_inc["recurring_transaction"]["last_date_applied"] == apply_date

    # Category and account deletion cascades
    assert api_context.delete(f"/api/v1/categories/{custom_cat['id']}", headers=headers).status == 204
    after_cat = api_context.get(f"/api/v1/recurring-transactions/{bill['id']}", headers=headers).json()
    assert after_cat["category_id"] is None and after_cat["account_id"] == chk_acc["id"]

    assert api_context.delete(f"/api/v1/accounts/{chk_acc['id']}", headers=headers).status == 204
    after_acc = api_context.get(f"/api/v1/recurring-transactions/{bill['id']}", headers=headers).json()
    assert after_acc["account_id"] is None and after_acc["category_id"] is None


def test_recurring_schedule_patterns_and_next_due_dates(api_context: APIRequestContext):
    """Validate next_due_date computation for common monthly, interval, and yearly schedule patterns."""
    _, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    cases = [
        (
            "1st of the month",
            {
                "amount": -100.00,
                "frequency": "monthly",
                "last_date_applied": "2026-10-01",
                "schedule": {"type": "day_of_period", "scope": "month", "day": 1},
                "entity": "Monthly Rent",
            },
            "2026-11-01",
        ),
        (
            "15th of the month",
            {
                "amount": -85.00,
                "frequency": "monthly",
                "last_date_applied": "2026-11-15",
                "schedule": {"type": "day_of_period", "scope": "month", "day": 15},
                "entity": "Mid-Month Loan",
            },
            "2026-12-15",
        ),
        (
            "last of the month (Feb clamping)",
            {
                "amount": -60.00,
                "frequency": "monthly",
                "last_date_applied": "2026-01-31",
                "schedule": {"type": "day_of_period", "scope": "month", "day": 31},
                "entity": "Month-End Trash Service",
            },
            "2026-02-28",
        ),
        (
            "last of the month (Apr 30 clamping)",
            {
                "amount": -60.00,
                "frequency": "monthly",
                "last_date_applied": "2026-03-31",
                "schedule": {"type": "day_of_period", "scope": "month", "day": 31},
                "entity": "Month-End Sewer Service",
            },
            "2026-04-30",
        ),
        (
            "every 6 months",
            {
                "amount": -450.00,
                "frequency": "monthly",
                "interval": 6,
                "last_date_applied": "2026-11-16",
                "entity": "Semi-Annual Property Policy",
            },
            "2027-05-16",
        ),
        (
            "every 1st of the year",
            {
                "amount": -250.00,
                "frequency": "yearly",
                "last_date_applied": "2026-01-01",
                "schedule": {"type": "day_of_period", "scope": "year", "day": 1},
                "entity": "New Year Association Dues",
            },
            "2027-01-01",
        ),
        (
            "April 14th every year",
            {
                "amount": -300.00,
                "frequency": "yearly",
                "last_date_applied": "2026-04-14",
                "schedule": {"type": "month_day", "scope": "year", "month": 4, "day": 14},
                "entity": "Spring Tax Prep Fee",
            },
            "2027-04-14",
        ),
        (
            "1st Monday of the month",
            {
                "amount": -125.00,
                "frequency": "monthly",
                "last_date_applied": "2026-11-02",
                "schedule": {"type": "nth_weekday", "scope": "month", "nth": 1, "weekday": "monday"},
                "entity": "First Monday Grounds Care",
            },
            "2026-12-07",
        ),
        (
            "Last Monday of the month",
            {
                "amount": -140.00,
                "frequency": "monthly",
                "last_date_applied": "2026-10-26",
                "schedule": {"type": "nth_weekday", "scope": "month", "nth": -1, "weekday": "monday"},
                "entity": "Last Monday Maintenance",
            },
            "2026-11-30",
        ),
        (
            "November 1st every year",
            {
                "amount": -520.00,
                "frequency": "yearly",
                "last_date_applied": "2026-11-01",
                "schedule": {"type": "month_day", "scope": "year", "month": 11, "day": 1},
                "entity": "Annual Homeowner Dues",
            },
            "2027-11-01",
        ),
        (
            "Bi-monthly 1st and 15th payroll",
            {
                "amount": 2500.00,
                "frequency": "bi-monthly",
                "last_date_applied": "2026-11-15",
                "schedule": {"type": "first_fifteenth", "scope": "bi-monthly"},
                "name": "Paycheck",
                "entity": "Employer Payroll",
            },
            "2026-12-01",
        ),
        (
            "Bi-monthly 15th and last day payroll",
            {
                "amount": 2500.00,
                "frequency": "bi-monthly",
                "last_date_applied": "2026-11-15",
                "schedule": {"type": "fifteenth_last", "scope": "bi-monthly"},
                "name": "Paycheck",
                "entity": "Employer Payroll",
            },
            "2026-11-30",
        ),
    ]

    for label, payload, expected_due in cases:
        res = api_context.post("/api/v1/recurring-transactions", data=payload, headers=headers)
        assert res.status == 201, f"{label} create failed: {res.status} {res.text()}"
        created = res.json()
        assert created["next_due_date"] == expected_due, (
            f"{label}: expected next_due_date={expected_due}, got {created['next_due_date']}"
        )


def test_recurring_notify_days_validation_and_reminders(api_context: APIRequestContext):
    """Validate notify_days bounds (1..90 or null), reminder=false rejection, and custom upcoming window."""
    _, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    # Invalid notify_days payloads must return 400 Bad Request
    invalid_cases = [
        {"amount": -50.0, "frequency": "monthly", "entity": "Water Utility", "reminder": True, "notify_days": 0},
        {"amount": -50.0, "frequency": "monthly", "entity": "Water Utility", "reminder": True, "notify_days": -3},
        {"amount": -50.0, "frequency": "monthly", "entity": "Water Utility", "reminder": True, "notify_days": 91},
        {"amount": -50.0, "frequency": "monthly", "entity": "Water Utility", "reminder": False, "notify_days": 7},
        {"amount": -50.0, "frequency": "monthly", "entity": "Water Utility", "notify_days": 10},
    ]
    for bad in invalid_cases:
        res = api_context.post("/api/v1/recurring-transactions", data=bad, headers=headers)
        assert res.status == 400, f"Expected 400 for {bad}, got {res.status}: {res.text()}"

    # Monthly bill due in 15 days (using last_date_applied 15 days ago for ~15-16d out)
    # Use a deterministic window: apply today minus (days_in_month - 15) -> next_due_date is 15 days from today
    # Simpler: create yearly item with last_date_applied 350 days ago => next_due_date ~15 days ahead
    last_applied_15d_before_next = (date.today() - timedelta(days=350)).isoformat()
    default_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "amount": -120.0,
            "frequency": "yearly",
            "last_date_applied": last_applied_15d_before_next,
            "entity": "Annual Domain Registration",
            "reminder": True,
        },
        headers=headers,
    )
    assert default_res.status == 201, default_res.text()
    yearly_item = default_res.json()
    assert yearly_item["notify_days"] is None
    assert yearly_item["due_status"] == "upcoming"  # yearly default is 30 days

    # Tighten custom notify_days to 5 -> moves out of upcoming into scheduled
    upd_tight = api_context.put(
        f"/api/v1/recurring-transactions/{yearly_item['id']}",
        data={
            "amount": -120.0,
            "frequency": "yearly",
            "last_date_applied": last_applied_15d_before_next,
            "entity": "Annual Domain Registration",
            "reminder": True,
            "notify_days": 5,
        },
        headers=headers,
    )
    assert upd_tight.status == 200, upd_tight.text()
    tight_item = upd_tight.json()
    assert tight_item["notify_days"] == 5
    assert tight_item["due_status"] == "scheduled"

    rem_ids = {item["id"] for item in api_context.get("/api/v1/recurring-transactions/reminders", headers=headers).json()}
    assert yearly_item["id"] not in rem_ids

    # Expand custom notify_days to 90 -> re-enters upcoming and /reminders
    upd_wide = api_context.put(
        f"/api/v1/recurring-transactions/{yearly_item['id']}",
        data={
            "amount": -120.0,
            "frequency": "yearly",
            "last_date_applied": last_applied_15d_before_next,
            "entity": "Annual Domain Registration",
            "reminder": True,
            "notify_days": 90,
        },
        headers=headers,
    )
    assert upd_wide.status == 200, upd_wide.text()
    wide_item = upd_wide.json()
    assert wide_item["notify_days"] == 90
    assert wide_item["due_status"] == "upcoming"

    rem_ids_after = {item["id"] for item in api_context.get("/api/v1/recurring-transactions/reminders", headers=headers).json()}
    assert yearly_item["id"] in rem_ids_after


def test_recurring_bill_earmark_lifecycle(api_context: APIRequestContext):
    """Validate earmark defaults, income rejection on POST/PUT, unscheduled $0, partial/overdue accrual, and reset on apply."""
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    chk_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Checking", "type": "checking", "description": "Earmark test account"},
        headers=headers,
    )
    assert chk_res.status == 201
    chk_id = chk_res.json()["id"]

    # 1. Default earmark=False on bills and income
    default_bill = api_context.post(
        "/api/v1/recurring-transactions",
        data={"amount": -100.0, "frequency": "monthly", "entity": "Water Utility"},
        headers=headers,
    )
    assert default_bill.status == 201
    default_body = default_bill.json()
    assert default_body["earmark"] is False
    assert default_body["earmarked_amount"] == 0.0
    assert default_body["cycle_start_date"] is None

    # 2. Positive income rejects earmark=True on both POST and PUT
    bad_post = api_context.post(
        "/api/v1/recurring-transactions",
        data={"amount": 2500.0, "frequency": "monthly", "entity": "Employer Payroll", "earmark": True},
        headers=headers,
    )
    assert bad_post.status == 400
    inc = api_context.post(
        "/api/v1/recurring-transactions",
        data={"amount": 2500.0, "frequency": "monthly", "entity": "Employer Payroll"},
        headers=headers,
    ).json()
    bad_put = api_context.put(
        f"/api/v1/recurring-transactions/{inc['id']}",
        data={"amount": 2500.0, "frequency": "monthly", "entity": "Employer Payroll", "earmark": True},
        headers=headers,
    )
    assert bad_put.status == 400

    # 3. Unscheduled earmarked bill (no last_date_applied and no schedule) => $0.00 earmarked
    unsched = api_context.post(
        "/api/v1/recurring-transactions",
        data={"amount": -500.0, "frequency": "yearly", "entity": "Unscheduled Tax", "earmark": True},
        headers=headers,
    )
    assert unsched.status == 201
    unsched_body = unsched.json()
    assert unsched_body["earmark"] is True
    assert unsched_body["earmarked_amount"] == 0.0
    assert unsched_body["cycle_start_date"] is None

    # 4. Schedule-only earmarked bill (no last_date_applied) infers 1 cycle in past
    sched_only = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "amount": -365.0,
            "frequency": "yearly",
            "schedule": {"type": "month_day", "scope": "year", "month": 1, "day": 1},
            "entity": "County Property Tax",
            "earmark": True,
        },
        headers=headers,
    )
    assert sched_only.status == 201
    sched_body = sched_only.json()
    assert sched_body["cycle_start_date"] is not None
    assert 0.0 <= sched_body["earmarked_amount"] <= 365.0

    # 5. Mid-cycle yearly bill (applied 100 days ago) accrues partial earmark (0 < amount < full)
    today = datetime.now(timezone.utc).date()
    applied_100d = (today - timedelta(days=100)).isoformat()
    mid_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_id,
            "amount": -3650.0,
            "frequency": "yearly",
            "last_date_applied": applied_100d,
            "entity": "Annual Property Tax",
            "earmark": True,
        },
        headers=headers,
    )
    assert mid_res.status == 201
    mid_body = mid_res.json()
    assert mid_body["cycle_start_date"] == applied_100d
    assert 900.0 <= mid_body["earmarked_amount"] <= 1100.0

    # 6. Applying the bill on today resets cycle_start_date to today and earmarked_amount to 0.0
    apply_res = api_context.post(
        f"/api/v1/recurring-transactions/{mid_body['id']}/apply",
        data={"date": today.isoformat()},
        headers=headers,
    )
    assert apply_res.status == 201, apply_res.text()
    applied_rt = apply_res.json()["recurring_transaction"]
    assert applied_rt["last_date_applied"] == today.isoformat()
    assert applied_rt["cycle_start_date"] == today.isoformat()
    assert applied_rt["earmarked_amount"] == 0.0

    # 7. Overdue bill caps at 100%, and toggling earmark=False clears earmark fields
    overdue_applied = (today - timedelta(days=45)).isoformat()
    over_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "amount": -420.0,
            "frequency": "monthly",
            "last_date_applied": overdue_applied,
            "entity": "Overdue Utility",
            "earmark": True,
        },
        headers=headers,
    )
    assert over_res.status == 201
    over_body = over_res.json()
    assert over_body["earmarked_amount"] == 420.0

    toggled_off = api_context.put(
        f"/api/v1/recurring-transactions/{over_body['id']}",
        data={
            "amount": -420.0,
            "frequency": "monthly",
            "last_date_applied": overdue_applied,
            "entity": "Overdue Utility",
            "earmark": False,
        },
        headers=headers,
    )
    assert toggled_off.status == 200
    off_body = toggled_off.json()
    assert off_body["earmark"] is False
    assert off_body["earmarked_amount"] == 0.0
    assert off_body["cycle_start_date"] is None

    assert api_context.delete(f"/api/v1/users/{user['username']}", headers=headers).status == 204


def test_recurring_transfer_checking_to_savings_and_snapshot(api_context: APIRequestContext):
    """
    Verify recurring transfer bills:
    - Checking -> Savings creates a deduction on checking and an addition on savings atomically
    - Rejects positive income transfers, missing source account, self-transfers, asset destinations, and bad UUIDs
    - Checking -> Snapshot creates a checking deduction + snapshot money-in flow for subscribers,
      or returns 403 PREMIUM_REQUIRED for basic non-subscribers
    """
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    chk_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Checking", "type": "checking", "description": "Checking"},
        headers=headers,
    ).json()["id"]
    sav_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "Reserve Savings", "type": "savings", "description": "Savings"},
        headers=headers,
    ).json()["id"]
    snap_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "Trading Snapshot", "type": "snapshot", "description": "Snapshot"},
        headers=headers,
    ).json()["id"]
    ast_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "Metal Holdings", "type": "asset", "description": "Assets"},
        headers=headers,
    ).json()["id"]

    # 1. Validation negative cases
    assert api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk_id, "transfer_account_id": sav_id, "amount": 250.0, "frequency": "monthly", "entity": "Bad Income"},
        headers=headers,
    ).status == 400
    assert api_context.post(
        "/api/v1/recurring-transactions",
        data={"transfer_account_id": sav_id, "amount": -250.0, "frequency": "monthly", "entity": "Missing Source"},
        headers=headers,
    ).status == 400
    assert api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk_id, "transfer_account_id": chk_id, "amount": -250.0, "frequency": "monthly", "entity": "Self Transfer"},
        headers=headers,
    ).status == 400
    bad_uuid_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={"account_id": chk_id, "transfer_account_id": "not-a-uuid", "amount": -250.0, "frequency": "monthly", "entity": "Bad UUID"},
        headers=headers,
    )
    assert bad_uuid_res.status == 400
    assert bad_uuid_res.json().get("error") == "INVALID_ID"

    # 2. Standard bill apply ALWAYS works for both basic and premium users
    std_bill = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_id,
            "amount": -125.0,
            "frequency": "monthly",
            "name": "Standard Bill",
            "entity": "Water Utility",
        },
        headers=headers,
    )
    assert std_bill.status == 201, std_bill.text()
    std_apply = api_context.post(
        f"/api/v1/recurring-transactions/{std_bill.json()['id']}/apply",
        data={"date": "2026-07-01"},
        headers=headers,
    )
    assert std_apply.status == 201, std_apply.text()
    assert std_apply.json()["record"]["account_id"] == chk_id
    assert std_apply.json()["record"]["value"] == -125.0

    # 3. Transfer bills (savings, snapshot, and asset destinations) are premium-gated
    sav_bill_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_id,
            "transfer_account_id": sav_id,
            "amount": -400.0,
            "frequency": "monthly",
            "name": "Savings Transfer",
            "entity": "Reserve Savings",
            "description": "Monthly reserve funding",
        },
        headers=headers,
    )
    snap_bill_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_id,
            "transfer_account_id": snap_id,
            "amount": -600.0,
            "frequency": "monthly",
            "name": "Portfolio Fund",
            "entity": "Trading Snapshot",
            "description": "Monthly funding",
        },
        headers=headers,
    )
    ast_bill_res = api_context.post(
        "/api/v1/recurring-transactions",
        data={
            "account_id": chk_id,
            "transfer_account_id": ast_id,
            "amount": -350.0,
            "frequency": "monthly",
            "name": "Asset Fund",
            "entity": "Metal Holdings",
        },
        headers=headers,
    )

    if decode_jwt_unverified(token).get("subscriber") is False:
        for res in (sav_bill_res, snap_bill_res, ast_bill_res):
            assert res.status == 403, f"Expected 403 PREMIUM_REQUIRED for basic user, got {res.status}: {res.text()}"
            assert res.json().get("error") == "PREMIUM_REQUIRED"
    else:
        assert sav_bill_res.status == 201, sav_bill_res.text()
        sav_bill = sav_bill_res.json()
        assert sav_bill["transfer_account_id"] == sav_id
        apply_res = api_context.post(
            f"/api/v1/recurring-transactions/{sav_bill['id']}/apply",
            data={"date": "2026-07-01"},
            headers=headers,
        )
        assert apply_res.status == 201, apply_res.text()
        applied = apply_res.json()
        assert applied["record"]["account_id"] == chk_id
        assert applied["record"]["value"] == -400.0
        assert applied["transfer_record"]["account_id"] == sav_id
        assert applied["transfer_record"]["value"] == 400.0
        sav_records = api_context.get(f"/api/v1/accounts/{sav_id}/records", headers=headers).json()
        assert len(sav_records) == 1 and sav_records[0]["value"] == 400.0

        assert snap_bill_res.status == 201, snap_bill_res.text()
        snap_apply = api_context.post(
            f"/api/v1/recurring-transactions/{snap_bill_res.json()['id']}/apply",
            data={"date": "2026-07-01"},
            headers=headers,
        )
        assert snap_apply.status == 201, snap_apply.text()
        assert snap_apply.json()["transfer_snapshot_flow"]["account_id"] == snap_id
        assert snap_apply.json()["transfer_snapshot_flow"]["amount"] == 600.0

        assert ast_bill_res.status == 201, ast_bill_res.text()
        ast_apply = api_context.post(
            f"/api/v1/recurring-transactions/{ast_bill_res.json()['id']}/apply",
            data={"date": "2026-07-01"},
            headers=headers,
        )
        assert ast_apply.status == 201, ast_apply.text()
        assert ast_apply.json()["transfer_snapshot_flow"]["account_id"] == ast_id
        assert ast_apply.json()["transfer_snapshot_flow"]["amount"] == 350.0

    assert api_context.delete(f"/api/v1/users/{user['username']}", headers=headers).status == 204
