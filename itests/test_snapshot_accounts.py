import uuid
import pytest
from playwright.sync_api import APIRequestContext
from conftest import decode_jwt_unverified
from test_checking import create_authenticated_user

def test_snapshot_account_lifecycle_and_trending(api_context: APIRequestContext):
    """
    Test full lifecycle of a snapshot account:
    - Create snapshot account (e.g. Trading Account)
    - Add yesterday's valuation (1200.00) and today's valuation (1210.00)
    - Add an earlier valuation (1180.50)
    - Verify snapshots list is ordered chronologically by snapshot_date ASC
    - Test date filtering with start_date and end_date
    - Retrieve single snapshot by ID
    - Update a snapshot valuation
    - Delete a snapshot
    """
    user_a, token_a = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token_a}"}

    # 1. Create snapshot account
    acc_res = api_context.post(
        "/api/v1/accounts",
        data={
            "name": "Trading Account",
            "type": "snapshot",
            "description": "Manual valuations",
        },
        headers=headers,
    )
    assert acc_res.status == 201, f"Failed to create snapshot account: {acc_res.text()}"
    account = acc_res.json()
    account_id = account["id"]
    assert account["type"] == "snapshot"

    # 2. Add snapshots out of chronological order to verify sorting
    # Nov 10: 1200.00 (yesterday)
    res_nov10 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 1200.00, "snapshot_date": "2026-11-10"},
        headers=headers,
    )
    assert res_nov10.status == 201, f"Failed to add snapshot: {res_nov10.text()}"
    snap_nov10 = res_nov10.json()
    assert snap_nov10["value"] == 1200.00
    assert snap_nov10["snapshot_date"] == "2026-11-10"

    # Nov 11: 1210.00 (today)
    res_nov11 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 1210.00, "snapshot_date": "2026-11-11"},
        headers=headers,
    )
    assert res_nov11.status == 201
    snap_nov11 = res_nov11.json()
    assert snap_nov11["value"] == 1210.00

    # Nov 08: 1180.50 (earlier)
    res_nov08 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 1180.50, "snapshot_date": "2026-11-08"},
        headers=headers,
    )
    assert res_nov08.status == 201
    snap_nov08 = res_nov08.json()

    # 3. List snapshots - verify chronological ordering (Nov 08 -> Nov 10 -> Nov 11)
    list_res = api_context.get(f"/api/v1/accounts/{account_id}/snapshots", headers=headers)
    assert list_res.status == 200
    snapshots = list_res.json()
    assert len(snapshots) == 3
    assert [s["snapshot_date"] for s in snapshots] == ["2026-11-08", "2026-11-10", "2026-11-11"]
    assert [s["value"] for s in snapshots] == [1180.50, 1200.00, 1210.00]

    # 4. Filter snapshots by start_date and end_date
    filter_res = api_context.get(
        f"/api/v1/accounts/{account_id}/snapshots?start_date=2026-11-10&end_date=2026-11-11",
        headers=headers,
    )
    assert filter_res.status == 200
    filtered = filter_res.json()
    assert len(filtered) == 2
    assert [s["snapshot_date"] for s in filtered] == ["2026-11-10", "2026-11-11"]

    # 5. Get single snapshot by ID
    get_res = api_context.get(
        f"/api/v1/accounts/{account_id}/snapshots/{snap_nov10['id']}",
        headers=headers,
    )
    assert get_res.status == 200
    assert get_res.json()["value"] == 1200.00
    assert get_res.json()["snapshot_date"] == "2026-11-10"

    # 6. Update snapshot valuation
    put_res = api_context.put(
        f"/api/v1/accounts/{account_id}/snapshots/{snap_nov10['id']}",
        data={"value": 1205.50, "snapshot_date": "2026-11-10"},
        headers=headers,
    )
    assert put_res.status == 200
    assert put_res.json()["value"] == 1205.50

    # 7. Delete snapshot
    del_res = api_context.delete(
        f"/api/v1/accounts/{account_id}/snapshots/{snap_nov08['id']}",
        headers=headers,
    )
    assert del_res.status == 204

    # Verify count decreased to 2
    list_after = api_context.get(f"/api/v1/accounts/{account_id}/snapshots", headers=headers).json()
    assert len(list_after) == 2
    assert [s["snapshot_date"] for s in list_after] == ["2026-11-10", "2026-11-11"]


def test_snapshot_uniqueness_constraint_and_conflicts(api_context: APIRequestContext):
    """
    Verify unique constraint on (account_id, snapshot_date):
    - Attempting to record two valuations on the same date produces 409 Conflict
    - Attempting to update a snapshot's date to match an existing date produces 409 Conflict
    """
    user_a, token_a = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token_a}"}

    acc_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Crypto Snapshot", "type": "snapshot", "description": "Crypto cold storage"},
        headers=headers,
    )
    assert acc_res.status == 201
    account_id = acc_res.json()["id"]

    # First record on 2026-11-12
    res1 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 50000.00, "snapshot_date": "2026-11-12"},
        headers=headers,
    )
    assert res1.status == 201

    # Second record on the same date -> 409 Conflict
    res2 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 51000.00, "snapshot_date": "2026-11-12"},
        headers=headers,
    )
    assert res2.status == 409, f"Expected 409 on duplicate date, got {res2.status}: {res2.text()}"

    # Add record on 2026-11-13
    res3 = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 52000.00, "snapshot_date": "2026-11-13"},
        headers=headers,
    )
    assert res3.status == 201
    snap_nov13_id = res3.json()["id"]

    # Try updating 2026-11-13 snapshot to 2026-11-12 -> 409 Conflict
    put_conflict = api_context.put(
        f"/api/v1/accounts/{account_id}/snapshots/{snap_nov13_id}",
        data={"value": 53000.00, "snapshot_date": "2026-11-12"},
        headers=headers,
    )
    assert put_conflict.status == 409, f"Expected 409 on date collision, got {put_conflict.status}: {put_conflict.text()}"


def test_snapshot_account_access_control(api_context: APIRequestContext):
    """
    Verify multi-user permissions on snapshot accounts:
    - Reader can view snapshots, but is denied (403) from adding, updating, or deleting.
    - Editor can add, update, and delete snapshots.
    - Unshared user gets 404 Not Found.
    """
    owner, owner_token = create_authenticated_user(api_context)
    reader, reader_token = create_authenticated_user(api_context)
    editor, editor_token = create_authenticated_user(api_context)
    unshared, unshared_token = create_authenticated_user(api_context)

    owner_hdr = {"Authorization": f"Bearer {owner_token}"}
    reader_hdr = {"Authorization": f"Bearer {reader_token}"}
    editor_hdr = {"Authorization": f"Bearer {editor_token}"}
    unshared_hdr = {"Authorization": f"Bearer {unshared_token}"}

    # Owner creates snapshot account
    acc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Shared Trading Account", "type": "snapshot", "description": "Shared"},
        headers=owner_hdr,
    ).json()
    account_id = acc["id"]

    # Grant 'read' to reader, 'edit' to editor
    api_context.post(
        f"/api/v1/accounts/{account_id}/access",
        data={"user_id": reader["id"], "access_level": "read"},
        headers=owner_hdr,
    )
    api_context.post(
        f"/api/v1/accounts/{account_id}/access",
        data={"user_id": editor["id"], "access_level": "edit"},
        headers=owner_hdr,
    )

    # 1. Editor can create a snapshot
    res_edit_post = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 10000.00, "snapshot_date": "2026-11-01"},
        headers=editor_hdr,
    )
    assert res_edit_post.status == 201
    snapshot_id = res_edit_post.json()["id"]

    # 2. Reader can view snapshots
    res_read_list = api_context.get(f"/api/v1/accounts/{account_id}/snapshots", headers=reader_hdr)
    assert res_read_list.status == 200
    assert len(res_read_list.json()) == 1

    # 3. Reader is forbidden (403) from mutations
    res_read_post = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 10500.00, "snapshot_date": "2026-11-02"},
        headers=reader_hdr,
    )
    assert res_read_post.status == 403

    res_read_put = api_context.put(
        f"/api/v1/accounts/{account_id}/snapshots/{snapshot_id}",
        data={"value": 11000.00, "snapshot_date": "2026-11-01"},
        headers=reader_hdr,
    )
    assert res_read_put.status == 403

    res_read_del = api_context.delete(
        f"/api/v1/accounts/{account_id}/snapshots/{snapshot_id}",
        headers=reader_hdr,
    )
    assert res_read_del.status == 403

    # 4. Unshared user gets 404 Not Found (no leaking)
    res_unshared_get = api_context.get(f"/api/v1/accounts/{account_id}/snapshots", headers=unshared_hdr)
    assert res_unshared_get.status == 404

    res_unshared_post = api_context.post(
        f"/api/v1/accounts/{account_id}/snapshots",
        data={"value": 9999.00, "snapshot_date": "2026-11-02"},
        headers=unshared_hdr,
    )
    assert res_unshared_post.status == 404

    # 5. Editor can update and delete
    res_edit_put = api_context.put(
        f"/api/v1/accounts/{account_id}/snapshots/{snapshot_id}",
        data={"value": 10200.00, "snapshot_date": "2026-11-01"},
        headers=editor_hdr,
    )
    assert res_edit_put.status == 200

    res_edit_del = api_context.delete(
        f"/api/v1/accounts/{account_id}/snapshots/{snapshot_id}",
        headers=editor_hdr,
    )
    assert res_edit_del.status == 204


def test_snapshot_account_type_restrictions(api_context: APIRequestContext):
    """
    Verify cross-type validation rules:
    - Checking accounts reject snapshot operations (400 Bad Request)
    - Snapshot accounts reject checking record operations (400 Bad Request)
    - Snapshot accounts reject asset operations (400 Bad Request)
    """
    user_a, token_a = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token_a}"}

    # Create a checking account
    chk_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Checking Account", "type": "checking", "description": "Daily expenses"},
        headers=headers,
    )
    assert chk_res.status == 201
    chk_id = chk_res.json()["id"]

    # Create a snapshot account
    snap_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Snapshot Account", "type": "snapshot", "description": "Manual trend"},
        headers=headers,
    )
    assert snap_res.status == 201
    snap_id = snap_res.json()["id"]

    # 1. Checking account rejects snapshot operations
    res_chk_snap = api_context.post(
        f"/api/v1/accounts/{chk_id}/snapshots",
        data={"value": 500.00, "snapshot_date": "2026-11-12"},
        headers=headers,
    )
    assert res_chk_snap.status == 400
    assert "INVALID_ACCOUNT_TYPE" in res_chk_snap.text()

    # 2. Snapshot account rejects checking records
    res_snap_rec = api_context.post(
        f"/api/v1/accounts/{snap_id}/records",
        data={
            "value": 100.00,
            "date_sent": "2026-11-12",
            "entity": "Trader",
            "description": "Invalid for snapshot account",
        },
        headers=headers,
    )
    assert res_snap_rec.status == 400
    assert "INVALID_ACCOUNT_TYPE" in res_snap_rec.text()

    # 3. Snapshot account rejects asset holding operations
    uid = uuid.uuid4().hex[:6]
    asset = api_context.post(
        "/api/v1/assets",
        data={"label": f"tkn_{uid}", "description": "Test Token"},
        headers=headers,
    ).json()

    res_snap_asset = api_context.post(
        f"/api/v1/accounts/{snap_id}/assets",
        data={"asset_id": asset["id"], "quantity": 10.0},
        headers=headers,
    )
    assert res_snap_asset.status == 400
    assert "INVALID_ACCOUNT_TYPE" in res_snap_asset.text()


def test_snapshot_account_cash_flows_crud_and_filtering(api_context: APIRequestContext):
    """
    Verify snapshot account money-in / money-out cash flow lifecycle:
    - Multiple flows on the same date are allowed
    - Positive (money in) and negative (money out) amounts, chronological ordering, date filters
    - Zero amount and non-snapshot account types are rejected with 400
    - Full GET, PUT, DELETE lifecycle
    """
    _, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    snap_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Day Trading Portfolio", "type": "snapshot", "description": "Active portfolio"},
        headers=headers,
    )
    assert snap_res.status == 201
    snap_id = snap_res.json()["id"]

    chk_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Everyday Checking", "type": "checking", "description": "Checking account"},
        headers=headers,
    )
    assert chk_res.status == 201
    chk_id = chk_res.json()["id"]

    # When running with SUBSCRIBER_ALWAYS_ON=false (basic users), verify 403 PREMIUM_REQUIRED gating
    if decode_jwt_unverified(token).get("subscriber") is False:
        res_basic_get = api_context.get(f"/api/v1/accounts/{snap_id}/flows", headers=headers)
        assert res_basic_get.status == 403
        assert res_basic_get.json().get("error") == "PREMIUM_REQUIRED"
        res_basic_post = api_context.post(
            f"/api/v1/accounts/{snap_id}/flows",
            data={"amount": 1000.0, "flow_date": "2026-01-10"},
            headers=headers,
        )
        assert res_basic_post.status == 403
        assert res_basic_post.json().get("error") == "PREMIUM_REQUIRED"
        return

    # Non-snapshot account rejects cash flows
    res_bad_type = api_context.post(
        f"/api/v1/accounts/{chk_id}/flows",
        data={"amount": 1000.0, "flow_date": "2026-01-10"},
        headers=headers,
    )
    assert res_bad_type.status == 400
    assert "INVALID_ACCOUNT_TYPE" in res_bad_type.text()

    # Zero amount rejected
    res_zero = api_context.post(
        f"/api/v1/accounts/{snap_id}/flows",
        data={"amount": 0, "flow_date": "2026-01-10"},
        headers=headers,
    )
    assert res_zero.status == 400

    # Create two same-day deposits + later withdrawal
    f1 = api_context.post(
        f"/api/v1/accounts/{snap_id}/flows",
        data={"amount": 10000.0, "flow_date": "2026-01-15", "description": "Initial funding"},
        headers=headers,
    )
    assert f1.status == 201
    f1_data = f1.json()
    assert f1_data["amount"] == 10000.0
    assert f1_data["description"] == "Initial funding"

    f2 = api_context.post(
        f"/api/v1/accounts/{snap_id}/flows",
        data={"amount": 5000.0, "flow_date": "2026-01-15", "description": "Same-day top up"},
        headers=headers,
    )
    assert f2.status == 201

    f3 = api_context.post(
        f"/api/v1/accounts/{snap_id}/flows",
        data={"amount": -4000.0, "flow_date": "2026-04-01", "description": "Partial cash out"},
        headers=headers,
    )
    assert f3.status == 201
    f3_id = f3.json()["id"]

    # List all chronologically
    res_list = api_context.get(f"/api/v1/accounts/{snap_id}/flows", headers=headers)
    assert res_list.status == 200
    items = res_list.json()
    assert len(items) == 3
    assert [it["amount"] for it in items] == [10000.0, 5000.0, -4000.0]

    # Date filter
    res_filtered = api_context.get(
        f"/api/v1/accounts/{snap_id}/flows?start_date=2026-02-01&end_date=2026-05-01",
        headers=headers,
    )
    assert res_filtered.status == 200
    assert len(res_filtered.json()) == 1
    assert res_filtered.json()[0]["id"] == f3_id

    # Get by ID + Update + Delete
    res_get = api_context.get(f"/api/v1/accounts/{snap_id}/flows/{f3_id}", headers=headers)
    assert res_get.status == 200
    assert res_get.json()["amount"] == -4000.0

    res_put = api_context.put(
        f"/api/v1/accounts/{snap_id}/flows/{f3_id}",
        data={"amount": -4500.0, "flow_date": "2026-04-05", "description": "Updated cash out"},
        headers=headers,
    )
    assert res_put.status == 200
    assert res_put.json()["amount"] == -4500.0
    assert res_put.json()["flow_date"] == "2026-04-05"
    assert res_put.json()["description"] == "Updated cash out"

    res_del = api_context.delete(f"/api/v1/accounts/{snap_id}/flows/{f3_id}", headers=headers)
    assert res_del.status == 204

    res_after_del = api_context.get(f"/api/v1/accounts/{snap_id}/flows/{f3_id}", headers=headers)
    assert res_after_del.status == 404


def test_snapshot_account_cash_flows_access_control(api_context: APIRequestContext):
    """Verify read, edit, and unauthorized (404) access control on snapshot cash flows."""
    owner, owner_token = create_authenticated_user(api_context)
    reader, reader_token = create_authenticated_user(api_context)
    editor, editor_token = create_authenticated_user(api_context)
    stranger, stranger_token = create_authenticated_user(api_context)

    owner_hdr = {"Authorization": f"Bearer {owner_token}"}
    reader_hdr = {"Authorization": f"Bearer {reader_token}"}
    editor_hdr = {"Authorization": f"Bearer {editor_token}"}
    stranger_hdr = {"Authorization": f"Bearer {stranger_token}"}

    acc_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "Shared Portfolio", "type": "snapshot", "description": "Shared snapshot"},
        headers=owner_hdr,
    ).json()["id"]

    api_context.post(
        f"/api/v1/accounts/{acc_id}/access",
        data={"user_id": reader["id"], "access_level": "read"},
        headers=owner_hdr,
    )
    api_context.post(
        f"/api/v1/accounts/{acc_id}/access",
        data={"user_id": editor["id"], "access_level": "edit"},
        headers=owner_hdr,
    )

    if decode_jwt_unverified(owner_token).get("subscriber") is False:
        assert api_context.get(f"/api/v1/accounts/{acc_id}/flows", headers=owner_hdr).status == 403
        assert api_context.get(f"/api/v1/accounts/{acc_id}/flows", headers=stranger_hdr).status == 403
        return

    # Editor creates a flow
    res_create = api_context.post(
        f"/api/v1/accounts/{acc_id}/flows",
        data={"amount": 2500.0, "flow_date": "2026-03-10", "description": "Deposit"},
        headers=editor_hdr,
    )
    assert res_create.status == 201
    flow_id = res_create.json()["id"]

    # Reader can list, cannot mutate
    assert api_context.get(f"/api/v1/accounts/{acc_id}/flows", headers=reader_hdr).status == 200
    assert (
        api_context.post(
            f"/api/v1/accounts/{acc_id}/flows",
            data={"amount": 100.0, "flow_date": "2026-03-11"},
            headers=reader_hdr,
        ).status
        == 403
    )
    assert (
        api_context.delete(f"/api/v1/accounts/{acc_id}/flows/{flow_id}", headers=reader_hdr).status
        == 403
    )

    # Stranger receives 404
    assert api_context.get(f"/api/v1/accounts/{acc_id}/flows", headers=stranger_hdr).status == 404

    # Editor deletes flow
    assert (
        api_context.delete(f"/api/v1/accounts/{acc_id}/flows/{flow_id}", headers=editor_hdr).status
        == 204
    )
