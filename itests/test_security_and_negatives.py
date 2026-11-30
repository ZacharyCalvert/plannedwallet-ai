import hashlib
import uuid
import pytest
from playwright.sync_api import APIRequestContext
from conftest import compute_totp_code, load_frontend_pdf_bytes
from test_checking import create_authenticated_user
from test_users_auth import generate_user_data

def test_user_isolation_default_denial(api_context: APIRequestContext):
    """
    Confirm User A cannot access User B's accounts, records, or account assets by default.
    Both accounts and records must return 404 (preventing enumeration/information disclosure).
    """
    user_a, token_a = create_authenticated_user(api_context)
    user_b, token_b = create_authenticated_user(api_context)
    headers_a = {"Authorization": f"Bearer {token_a}"}
    headers_b = {"Authorization": f"Bearer {token_b}"}

    # 1. User A creates a checking account and checking record
    chk_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "User A Checking", "type": "checking", "description": "Confidential account"},
        headers=headers_a,
    )
    assert chk_res.status == 201
    chk_a_id = chk_res.json()["id"]

    rec_res = api_context.post(
        f"/api/v1/accounts/{chk_a_id}/records",
        data={"value": 1500.00, "date_sent": "2026-11-10", "entity": "Employer", "description": "Salary"},
        headers=headers_a,
    )
    assert rec_res.status == 201
    rec_a_id = rec_res.json()["id"]

    # 2. User A creates an asset account, asset, valuation, and holding
    ast_acc_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "User A Vault", "type": "asset", "description": "Secret precious metals"},
        headers=headers_a,
    )
    assert ast_acc_res.status == 201
    ast_a_id = ast_acc_res.json()["id"]

    asset_res = api_context.post(
        "/api/v1/assets",
        data={"label": f"slv_{uuid.uuid4().hex[:4]}", "description": "Silver bullion"},
        headers=headers_a,
    )
    assert asset_res.status == 201
    asset_a_id = asset_res.json()["id"]

    api_context.post(
        f"/api/v1/assets/{asset_a_id}/values",
        data={"value": 35.00, "value_date": "2026-11-12"},
        headers=headers_a,
    )

    holding_res = api_context.post(
        f"/api/v1/accounts/{ast_a_id}/assets",
        data={"asset_id": asset_a_id, "quantity": 100.0},
        headers=headers_a,
    )
    assert holding_res.status == 201
    holding_a_id = holding_res.json()["id"]

    # 3. User A creates a snapshot account and snapshot record
    snp_acc_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "User A Snapshot", "type": "snapshot", "description": "Secret snapshot account"},
        headers=headers_a,
    )
    assert snp_acc_res.status == 201
    snp_a_id = snp_acc_res.json()["id"]

    snap_rec_res = api_context.post(
        f"/api/v1/accounts/{snp_a_id}/snapshots",
        data={"value": 12000.0, "snapshot_date": "2026-11-12"},
        headers=headers_a,
    )
    assert snap_rec_res.status == 201
    snap_a_id = snap_rec_res.json()["id"]

    # 4. User B creates their own account
    b_chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "User B Checking", "type": "checking", "description": "User B personal"},
        headers=headers_b,
    )
    assert b_chk.status == 201
    chk_b_id = b_chk.json()["id"]

    # --- VERIFY USER B CANNOT ACCESS USER A'S CHECKING ACCOUNT ---
    # List accounts: User B should only see their own account
    list_res = api_context.get("/api/v1/accounts", headers=headers_b)
    assert list_res.status == 200
    b_accounts = list_res.json()
    b_account_ids = [a["id"] for a in b_accounts]
    assert chk_b_id in b_account_ids
    assert chk_a_id not in b_account_ids
    assert ast_a_id not in b_account_ids

    # Direct access to User A's checking account: 404
    assert api_context.get(f"/api/v1/accounts/{chk_a_id}", headers=headers_b).status == 404
    assert api_context.patch(f"/api/v1/accounts/{chk_a_id}", data={"name": "Hijacked"}, headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{chk_a_id}/records", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{chk_a_id}/records/{rec_a_id}", headers=headers_b).status == 404

    # Mutations on User A's checking account by User B: 404
    assert api_context.post(
        f"/api/v1/accounts/{chk_a_id}/records",
        data={"value": -50.0, "date_sent": "2026-11-10", "entity": "Hacker"},
        headers=headers_b,
    ).status == 404

    assert api_context.put(
        f"/api/v1/accounts/{chk_a_id}/records/{rec_a_id}",
        data={"value": -999.0, "date_sent": "2026-11-10", "entity": "Tampered"},
        headers=headers_b,
    ).status == 404

    assert api_context.delete(f"/api/v1/accounts/{chk_a_id}/records/{rec_a_id}", headers=headers_b).status == 404

    # --- VERIFY USER B CANNOT ACCESS USER A'S ASSET ACCOUNT OR ASSETS ---
    assert api_context.get(f"/api/v1/accounts/{ast_a_id}", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{ast_a_id}/assets", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{ast_a_id}/assets/summary", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{ast_a_id}/assets/{asset_a_id}", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{ast_a_id}/assets/{holding_a_id}", headers=headers_b).status == 404

    # Mutations on User A's asset account by User B: 404
    assert api_context.post(
        f"/api/v1/accounts/{ast_a_id}/assets",
        data={"asset_id": asset_a_id, "quantity": 50.0},
        headers=headers_b,
    ).status == 404

    assert api_context.put(
        f"/api/v1/accounts/{ast_a_id}/assets/{asset_a_id}",
        data={"quantity": 1.0},
        headers=headers_b,
    ).status == 404

    assert api_context.delete(f"/api/v1/accounts/{ast_a_id}/assets/{asset_a_id}", headers=headers_b).status == 404

    # User B attempting to grant or revoke access to User A's account: denied
    assert api_context.post(
        f"/api/v1/accounts/{ast_a_id}/access",
        data={"user_id": user_b["id"], "access_level": "admin"},
        headers=headers_b,
    ).status in [403, 404]

    assert api_context.delete(
        f"/api/v1/accounts/{ast_a_id}/access/{user_b['id']}",
        headers=headers_b,
    ).status in [403, 404]

    # --- VERIFY USER B CANNOT ACCESS USER A'S SNAPSHOT ACCOUNT OR SNAPSHOTS ---
    assert snp_a_id not in b_account_ids
    assert api_context.get(f"/api/v1/accounts/{snp_a_id}", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{snp_a_id}/snapshots", headers=headers_b).status == 404
    assert api_context.get(f"/api/v1/accounts/{snp_a_id}/snapshots/{snap_a_id}", headers=headers_b).status == 404

    # Mutations on User A's snapshot account by User B: 404
    assert api_context.post(
        f"/api/v1/accounts/{snp_a_id}/snapshots",
        data={"value": 15000.0, "snapshot_date": "2026-11-13"},
        headers=headers_b,
    ).status == 404

    assert api_context.put(
        f"/api/v1/accounts/{snp_a_id}/snapshots/{snap_a_id}",
        data={"value": 1.0, "snapshot_date": "2026-11-12"},
        headers=headers_b,
    ).status == 404

    assert api_context.delete(
        f"/api/v1/accounts/{snp_a_id}/snapshots/{snap_a_id}",
        headers=headers_b,
    ).status == 404


def test_sql_injection_attempts_have_no_impact(api_context: APIRequestContext):
    """
    Confirm SQL injection attempts across path parameters and request payloads
    do not compromise tables, alter query structures, or affect existing data.
    """
    user, token = create_authenticated_user(api_context)
    headers = {"Authorization": f"Bearer {token}"}

    # 1. Seed legitimate data
    acc_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Integrity Check Account", "type": "checking", "description": "Baseline account"},
        headers=headers,
    )
    assert acc_res.status == 201
    account_id = acc_res.json()["id"]

    rec_res = api_context.post(
        f"/api/v1/accounts/{account_id}/records",
        data={"value": 100.00, "date_sent": "2026-11-10", "entity": "Safe Entity", "description": "Safe Desc"},
        headers=headers,
    )
    assert rec_res.status == 201
    record_id = rec_res.json()["id"]

    asset_label = f"safe_{uuid.uuid4().hex[:4]}"
    ast_res = api_context.post(
        "/api/v1/assets",
        data={"label": asset_label, "description": "Baseline asset"},
        headers=headers,
    )
    assert ast_res.status == 201
    asset_id = ast_res.json()["id"]

    # 2. Path parameter injection attacks
    malicious_ids = [
        "123' OR '1'='1' --",
        "'; DROP TABLE accounts; --",
        "'; DROP TABLE users; --",
        "'; DROP TABLE checking_records; --",
        "'; DROP TABLE assets; --",
        "'; DROP TABLE asset_values; --",
        "'; DROP TABLE account_assets; --",
        "1' UNION SELECT * FROM accounts--",
    ]

    for attack_str in malicious_ids:
        # Checking account path
        res1 = api_context.get(f"/api/v1/accounts/{attack_str}", headers=headers)
        assert res1.status in [400, 404], f"Expected 400/404 on SQL injection in accountId: {res1.status}"

        # Checking record path
        res2 = api_context.get(f"/api/v1/accounts/{account_id}/records/{attack_str}", headers=headers)
        assert res2.status in [400, 404]

        # Asset path
        res3 = api_context.get(f"/api/v1/assets/{attack_str}", headers=headers)
        assert res3.status in [400, 404]

    # 3. Payload injection attacks (verifying string parameters are safely escaped)
    payload_attacks = [
        "Robert'); DROP TABLE accounts;--",
        "'; DROP TABLE users; --",
        "' OR '1'='1",
        "admin'--",
    ]

    for attack_str in payload_attacks:
        # In account creation
        api_context.post(
            "/api/v1/accounts",
            data={"name": f"Account {attack_str[:20]}", "type": "checking", "description": attack_str},
            headers=headers,
        )

        # In checking record creation
        api_context.post(
            f"/api/v1/accounts/{account_id}/records",
            data={"value": -1.0, "date_sent": "2026-11-10", "entity": attack_str[:50], "description": attack_str},
            headers=headers,
        )

    # 4. Verify system and database integrity
    # Table 'accounts' exists and baseline data intact
    get_acc = api_context.get(f"/api/v1/accounts/{account_id}", headers=headers)
    assert get_acc.status == 200, f"Account was corrupted or dropped: {get_acc.text()}"
    assert get_acc.json()["name"] == "Integrity Check Account"

    # Table 'checking_records' exists and baseline data intact
    get_rec = api_context.get(f"/api/v1/accounts/{account_id}/records/{record_id}", headers=headers)
    assert get_rec.status == 200, f"Checking records table was corrupted: {get_rec.text()}"
    assert get_rec.json()["value"] == 100.00

    # Table 'assets' exists and baseline data intact
    get_ast = api_context.get(f"/api/v1/assets/{asset_id}", headers=headers)
    assert get_ast.status == 200, f"Assets table was corrupted: {get_ast.text()}"
    assert get_ast.json()["label"] == asset_label

    # Table 'users' exists and new user can still be registered and authenticated
    new_user, new_token = create_authenticated_user(api_context)
    assert new_token is not None and len(new_token) > 0


def test_duplicate_asset_creation_rejected(api_context: APIRequestContext):
    """
    Confirm creating duplicate assets is rejected:
    - Same label for same user -> 409 Conflict
    - Uppercase / lowercase / mixed-case label -> 409 Conflict
    - Leading / trailing whitespace variations -> 409 Conflict
    - Duplicate asset holding in the same account -> 409 Conflict
    - Duplicate valuation for the same asset on the same date -> 409 Conflict
    - Verify another user CAN create the same label independently (per-user scoping)
    """
    user1, token1 = create_authenticated_user(api_context)
    user2, token2 = create_authenticated_user(api_context)
    headers1 = {"Authorization": f"Bearer {token1}"}
    headers2 = {"Authorization": f"Bearer {token2}"}

    uid = uuid.uuid4().hex[:6]
    base_label = f"asset_{uid}"

    # 1. User 1 creates initial asset
    init_res = api_context.post(
        "/api/v1/assets",
        data={"label": base_label, "description": "Original asset definition"},
        headers=headers1,
    )
    assert init_res.status == 201, f"Failed to create initial asset: {init_res.text()}"
    asset1 = init_res.json()
    assert asset1["label"] == base_label

    # 2. Reject exact duplicate label
    dup_exact = api_context.post(
        "/api/v1/assets",
        data={"label": base_label, "description": "Exact duplicate label"},
        headers=headers1,
    )
    assert dup_exact.status == 409, f"Expected 409 on exact duplicate, got {dup_exact.status}"

    # 3. Reject uppercase variation
    dup_upper = api_context.post(
        "/api/v1/assets",
        data={"label": base_label.upper(), "description": "Uppercase duplicate label"},
        headers=headers1,
    )
    assert dup_upper.status == 409, f"Expected 409 on uppercase duplicate, got {dup_upper.status}"

    # 4. Reject mixed case variation
    dup_mixed = api_context.post(
        "/api/v1/assets",
        data={"label": base_label.capitalize(), "description": "Capitalized duplicate label"},
        headers=headers1,
    )
    assert dup_mixed.status == 409, f"Expected 409 on mixed case duplicate, got {dup_mixed.status}"

    # 5. Reject whitespace padded variation
    dup_spaces = api_context.post(
        "/api/v1/assets",
        data={"label": f"   {base_label}   ", "description": "Whitespace padded duplicate"},
        headers=headers1,
    )
    assert dup_spaces.status == 409, f"Expected 409 on padded duplicate, got {dup_spaces.status}"

    # 6. Reject duplicate asset holding within the same account
    acc_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Vault", "type": "asset", "description": "Holding account"},
        headers=headers1,
    )
    acc_id = acc_res.json()["id"]

    add_holding1 = api_context.post(
        f"/api/v1/accounts/{acc_id}/assets",
        data={"asset_id": asset1["id"], "quantity": 10.0},
        headers=headers1,
    )
    assert add_holding1.status == 201

    add_holding_dup = api_context.post(
        f"/api/v1/accounts/{acc_id}/assets",
        data={"asset_id": asset1["id"], "quantity": 5.0},
        headers=headers1,
    )
    assert add_holding_dup.status == 409, f"Expected 409 on duplicate account asset holding, got {add_holding_dup.status}"

    # 7. Reject duplicate valuation for the same asset on the same date
    val_res1 = api_context.post(
        f"/api/v1/assets/{asset1['id']}/values",
        data={"value": 100.0, "value_date": "2026-11-12"},
        headers=headers1,
    )
    assert val_res1.status == 201

    val_res_dup = api_context.post(
        f"/api/v1/assets/{asset1['id']}/values",
        data={"value": 105.0, "value_date": "2026-11-12"},
        headers=headers1,
    )
    assert val_res_dup.status == 409, f"Expected 409 on duplicate asset valuation date, got {val_res_dup.status}"

    # 8. User 2 CAN create the same label (per-user scoping)
    u2_res = api_context.post(
        "/api/v1/assets",
        data={"label": base_label, "description": "User 2 asset with same label"},
        headers=headers2,
    )
    assert u2_res.status == 201, f"Expected User 2 to successfully create asset with same label, got {u2_res.status}"

    # User 2 cannot duplicate their own asset
    u2_dup = api_context.post(
        "/api/v1/assets",
        data={"label": base_label, "description": "User 2 duplicate"},
        headers=headers2,
    )
    assert u2_dup.status == 409, f"Expected User 2 duplicate to fail with 409, got {u2_dup.status}"


def test_sql_injection_protects_accounts_logins_recovery_and_ledgers(
    api_context: APIRequestContext, raw_context: APIRequestContext
):
    """
    Validate unauthenticated and authenticated SQL injection attacks cannot drop tables,
    bypass login/recovery, tamper with ledgers, or corrupt existing user accounts and records.
    """
    # 1. Seed Victim (User A) with accounts, records, categories, perspectives, recurring items, policy ledger, and recovery key
    victim = generate_user_data(prefix="sqli_vic")
    reg_a = api_context.post("/api/v1/users", data=victim)
    assert reg_a.status == 201
    victim_reg = reg_a.json()
    victim_phrase = victim_reg["recovery_phrase"]
    victim_totp_secret = victim_reg["totp_secret"]

    tok_a_res = api_context.post(
        f"/api/v1/users/{victim['username']}/token",
        data={"password": victim["password"], "totp_code": compute_totp_code(victim_totp_secret)},
    )
    assert tok_a_res.status == 200
    hdr_a = {"Authorization": f"Bearer {tok_a_res.json()['access_token']}"}

    terms_sha256 = hashlib.sha256(load_frontend_pdf_bytes(raw_context, "terms-of-use.pdf")).hexdigest()
    privacy_sha256 = hashlib.sha256(load_frontend_pdf_bytes(raw_context, "privacy-and-security-policy.pdf")).hexdigest()
    pol_res = api_context.post(
        f"/api/v1/users/{victim['username']}/policy-agreements",
        data={
            "terms_approved": True,
            "privacy_approved": True,
            "us_adult_consumer_confirmed": True,
            "terms_sha256": terms_sha256,
            "privacy_sha256": privacy_sha256,
        },
        headers=hdr_a,
    )
    assert pol_res.status == 201
    pol_id = pol_res.json()["id"]

    acc_a = api_context.post(
        "/api/v1/accounts",
        data={"name": "Victim Primary Checking", "type": "checking", "description": "Baseline protected checking"},
        headers=hdr_a,
    ).json()["id"]
    rec_a = api_context.post(
        f"/api/v1/accounts/{acc_a}/records",
        data={"value": 2500.0, "date_sent": "2026-11-10", "entity": "Employer Payroll", "description": "Direct deposit"},
        headers=hdr_a,
    ).json()["id"]
    cat_a = api_context.post("/api/v1/categories", data={"name": f"Dining_{uuid.uuid4().hex[:6]}"}, headers=hdr_a).json()["id"]
    persp_a = api_context.post(
        "/api/v1/perspectives",
        data={"name": "Victim Net Worth", "account_ids": [acc_a]},
        headers=hdr_a,
    ).json()["id"]
    rt_a = api_context.post(
        "/api/v1/recurring-transactions",
        data={"amount": -120.0, "frequency": "monthly", "interval": 1, "entity": "Electric Utility", "account_id": acc_a},
        headers=hdr_a,
    ).json()["id"]

    # 2. Authenticate separate Attacker (User B)
    attacker, token_b = create_authenticated_user(api_context)
    hdr_b = {"Authorization": f"Bearer {token_b}"}

    sqli_targets = [
        f"{victim['username']}' OR '1'='1",
        "'; DROP TABLE users; --",
        "'; DROP TABLE accounts; --",
        "'; DROP TABLE policy_agreements; --",
        "'; DROP TABLE user_recovery_keys; --",
        f"{victim['username']}'; DELETE FROM policy_agreements; --",
        f"{victim['username']}' UNION SELECT id, username, email, password_hash, totp_secret, created_at FROM users --",
        "1' OR 1=1 --",
    ]

    # 3. Unauthenticated Login & Recovery SQLi attacks
    for payload in sqli_targets:
        login_attack = api_context.post(
            f"/api/v1/users/{payload}/token",
            data={"password": "' OR '1'='1", "totp_code": "' OR '1'='1"},
        )
        assert login_attack.status in (400, 401, 404)
        assert "access_token" not in login_attack.text()

        login_victim_attack = api_context.post(
            f"/api/v1/users/{victim['username']}/token",
            data={"password": payload, "totp_code": "123456"},
        )
        assert login_victim_attack.status == 401

        rec_attack_path = api_context.post(
            f"/api/v1/users/{payload}/recover",
            data={"recovery_phrase": payload, "new_password": "HijackedPassword123!"},
        )
        assert rec_attack_path.status in (400, 401, 404)

        rec_attack_victim = api_context.post(
            f"/api/v1/users/{victim['username']}/recover",
            data={"recovery_phrase": payload, "new_password": "HijackedPassword123!"},
        )
        assert rec_attack_victim.status == 401

    # 4. Authenticated User B SQLi attacks across user, ledger, rotation, and resource endpoints
    for payload in sqli_targets:
        assert api_context.get(f"/api/v1/users/{payload}", headers=hdr_b).status in (400, 403, 404)
        assert api_context.delete(f"/api/v1/users/{payload}", headers=hdr_b).status in (400, 403, 404)
        assert api_context.post(f"/api/v1/users/{payload}/token/refresh", headers=hdr_b).status in (400, 403, 404)
        assert api_context.get(f"/api/v1/users/{payload}/policy-agreements", headers=hdr_b).status in (400, 403, 404)
        assert api_context.post(
            f"/api/v1/users/{payload}/policy-agreements",
            data={"terms_approved": True, "privacy_approved": True, "us_adult_consumer_confirmed": True, "terms_sha256": payload, "privacy_sha256": payload},
            headers=hdr_b,
        ).status in (400, 403, 404)
        assert api_context.post(
            f"/api/v1/users/{payload}/recovery-key/rotate",
            data={"password": payload, "totp_code": "000000"},
            headers=hdr_b,
        ).status in (400, 403, 404)

        # Cross-resource & query-parameter SQLi by authenticated attacker User B
        assert api_context.get(f"/api/v1/accounts/{acc_a}/records?cleared={payload}", headers=hdr_b).status in (400, 404)
        assert api_context.get(f"/api/v1/accounts/{acc_a}/records?start_date={payload}", headers=hdr_b).status in (400, 404)
        assert api_context.get(f"/api/v1/perspectives/{payload}/view", headers=hdr_b).status in (400, 404, 500)
        assert api_context.delete(f"/api/v1/categories/{payload}", headers=hdr_b).status in (400, 404, 500)
        assert api_context.delete(f"/api/v1/recurring-transactions/{payload}", headers=hdr_b).status in (400, 404, 500)

        # Authenticated SQLi payloads on User B's own resources must safely parameterize (never error 500 or alter Victim A)
        b_cat = api_context.post("/api/v1/categories", data={"name": f"{payload[:25]}_{uuid.uuid4().hex[:4]}"}, headers=hdr_b)
        assert b_cat.status != 500
        b_persp = api_context.post("/api/v1/perspectives", data={"name": payload[:50]}, headers=hdr_b)
        assert b_persp.status != 500
        b_rt = api_context.post(
            "/api/v1/recurring-transactions",
            data={"amount": -10.0, "frequency": "monthly", "interval": 1, "entity": payload[:60]},
            headers=hdr_b,
        )
        assert b_rt.status != 500

    # User B injecting SQL in own policy-agreements terms_sha256 must fail validation (400) without harming policy_agreements
    b_pol_sqli = api_context.post(
        f"/api/v1/users/{attacker['username']}/policy-agreements",
        data={
            "terms_approved": True,
            "privacy_approved": True,
            "us_adult_consumer_confirmed": True,
            "terms_sha256": "'; DROP TABLE policy_agreements; --",
            "privacy_sha256": privacy_sha256,
        },
        headers=hdr_b,
    )
    assert b_pol_sqli.status == 400

    # 5. Confirm ALL Victim (User A) state — login, accounts, records, ledgers, and recovery — remains intact
    fresh_login = api_context.post(
        f"/api/v1/users/{victim['username']}/token",
        data={"password": victim["password"], "totp_code": compute_totp_code(victim_totp_secret)},
    )
    assert fresh_login.status == 200
    fresh_hdr_a = {"Authorization": f"Bearer {fresh_login.json()['access_token']}"}

    assert api_context.get(f"/api/v1/accounts/{acc_a}", headers=fresh_hdr_a).status == 200
    assert api_context.get(f"/api/v1/accounts/{acc_a}/records/{rec_a}", headers=fresh_hdr_a).json()["value"] == 2500.0
    assert any(c["id"] == cat_a for c in api_context.get("/api/v1/categories", headers=fresh_hdr_a).json())
    assert api_context.get(f"/api/v1/perspectives/{persp_a}/view", headers=fresh_hdr_a).status == 200
    assert api_context.get(f"/api/v1/recurring-transactions/{rt_a}", headers=fresh_hdr_a).status == 200

    ledger_entries = api_context.get(f"/api/v1/users/{victim['username']}/policy-agreements", headers=fresh_hdr_a).json()
    assert len(ledger_entries) == 1 and ledger_entries[0]["id"] == pol_id and ledger_entries[0]["active"] is True

    # Victim's legitimate 12-word recovery phrase still works after all attacks
    recovered = api_context.post(
        f"/api/v1/users/{victim['username']}/recover",
        data={"recovery_phrase": victim_phrase, "new_password": "PostAuditValidPassword1!"},
    )
    assert recovered.status == 200
    post_rec_tok = api_context.post(
        f"/api/v1/users/{victim['username']}/token",
        data={"password": "PostAuditValidPassword1!", "totp_code": compute_totp_code(recovered.json()["totp_secret"])},
    )
    assert post_rec_tok.status == 200

    assert api_context.delete(
        f"/api/v1/users/{victim['username']}",
        headers={"Authorization": f"Bearer {post_rec_tok.json()['access_token']}"},
    ).status == 204
    assert api_context.delete(f"/api/v1/users/{attacker['username']}", headers=hdr_b).status == 204


def test_login_and_user_endpoint_enumeration_consistency(api_context: APIRequestContext):
    """
    Verify /token, /recover, and protected :username endpoints return uniform error payloads
    regardless of whether a target username exists or which credential factor failed.
    """
    target_user = generate_user_data(prefix="enum_target")
    target_reg = api_context.post("/api/v1/users", data=target_user)
    assert target_reg.status == 201
    target_secret = target_reg.json()["totp_secret"]
    target_totp = compute_totp_code(target_secret)
    wrong_totp = "000000" if target_totp != "000000" else "999999"

    probe_user, probe_token = create_authenticated_user(api_context)
    probe_hdr = {"Authorization": f"Bearer {probe_token}"}
    missing_username = f"missing_{uuid.uuid4().hex[:10]}"

    # 1. Login (/token): unknown user, wrong password, wrong TOTP, and both wrong must match identically
    login_attempts = [
        api_context.post(
            f"/api/v1/users/{missing_username}/token",
            data={"password": target_user["password"], "totp_code": target_totp},
        ),
        api_context.post(
            f"/api/v1/users/{target_user['username']}/token",
            data={"password": "WrongPassword123!", "totp_code": target_totp},
        ),
        api_context.post(
            f"/api/v1/users/{target_user['username']}/token",
            data={"password": target_user["password"], "totp_code": wrong_totp},
        ),
        api_context.post(
            f"/api/v1/users/{target_user['username']}/token",
            data={"password": "WrongPassword123!", "totp_code": wrong_totp},
        ),
    ]
    login_bodies = []
    for res in login_attempts:
        assert res.status == 401
        body = res.json()
        assert body.get("error") == "INVALID_CREDENTIALS"
        login_bodies.append((set(body.keys()), body.get("error"), body.get("message")))
    assert len(set((tuple(sorted(k)), e, m) for k, e, m in login_bodies)) == 1

    # 2. Recovery (/recover): unknown user and bad recovery phrase match identically
    bad_phrase = " ".join(["abandon"] * 12)
    rec_missing = api_context.post(
        f"/api/v1/users/{missing_username}/recover",
        data={"recovery_phrase": bad_phrase, "new_password": "CandidateNewPassword1!"},
    )
    rec_wrong = api_context.post(
        f"/api/v1/users/{target_user['username']}/recover",
        data={"recovery_phrase": bad_phrase, "new_password": "CandidateNewPassword1!"},
    )
    assert rec_missing.status == rec_wrong.status == 401
    assert rec_missing.json().get("error") == rec_wrong.json().get("error") == "INVALID_RECOVERY_CREDENTIAL"
    assert rec_missing.json().get("message") == rec_wrong.json().get("message")

    # 3. Protected :username endpoints (including password change): existing vs missing target both return 403 FORBIDDEN
    for method, suffix, payload in (
        ("GET", "", None),
        (
            "POST",
            "/password",
            {
                "old_password": target_user["password"],
                "new_password": "CandidateNewPassword1!",
                "new_password_confirm": "CandidateNewPassword1!",
                "totp_code": target_totp,
            },
        ),
    ):
        if method == "GET":
            res_existing = api_context.get(f"/api/v1/users/{target_user['username']}{suffix}", headers=probe_hdr)
            res_missing = api_context.get(f"/api/v1/users/{missing_username}{suffix}", headers=probe_hdr)
        else:
            res_existing = api_context.post(
                f"/api/v1/users/{target_user['username']}{suffix}", headers=probe_hdr, data=payload
            )
            res_missing = api_context.post(
                f"/api/v1/users/{missing_username}{suffix}", headers=probe_hdr, data=payload
            )
        assert res_existing.status == res_missing.status == 403
        assert res_existing.json().get("error") == res_missing.json().get("error") == "FORBIDDEN"
        assert res_existing.json().get("message") == res_missing.json().get("message")

    # Cleanup
    target_tok = api_context.post(
        f"/api/v1/users/{target_user['username']}/token",
        data={"password": target_user["password"], "totp_code": compute_totp_code(target_secret)},
    )
    assert target_tok.status == 200
    assert api_context.delete(
        f"/api/v1/users/{target_user['username']}",
        headers={"Authorization": f"Bearer {target_tok.json()['access_token']}"},
    ).status == 204
    assert api_context.delete(f"/api/v1/users/{probe_user['username']}", headers=probe_hdr).status == 204


def test_security_abac_idor_session_invalidation_and_cors(api_context: APIRequestContext):
    """
    End-to-end verification of RBAC on checking records, private asset IDOR prevention,
    perspective revocation/transitive-sharing isolation, web JWT invalidation on password/recovery,
    non-enumeration 404 consistency, and CORS preflight origin rejection.
    """
    # Register 3 users: Owner (A), Collaborator (B), Outsider (C)
    user_a = generate_user_data(prefix="sec_a")
    reg_a = api_context.post("/api/v1/users", data=user_a)
    assert reg_a.status == 201
    secret_a = reg_a.json()["totp_secret"]
    phrase_a = reg_a.json()["recovery_phrase"]
    tok_a = api_context.post(
        f"/api/v1/users/{user_a['username']}/token",
        data={"password": user_a["password"], "totp_code": compute_totp_code(secret_a)},
    ).json()["access_token"]
    hdr_a = {"Authorization": f"Bearer {tok_a}"}

    user_b, tok_b = create_authenticated_user(api_context)
    hdr_b = {"Authorization": f"Bearer {tok_b}"}
    user_c, tok_c = create_authenticated_user(api_context)
    hdr_c = {"Authorization": f"Bearer {tok_c}"}

    # 1. Read-only shared user on checking account CANNOT create/update/patch/delete records (403)
    chk_a = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Checking", "type": "checking", "description": "Owner checking"},
        headers=hdr_a,
    ).json()["id"]
    rec_a = api_context.post(
        f"/api/v1/accounts/{chk_a}/records",
        data={"value": -50.0, "date_sent": "2026-11-01", "entity": "Corner Grocery"},
        headers=hdr_a,
    ).json()["id"]
    assert api_context.post(
        f"/api/v1/accounts/{chk_a}/access",
        data={"user_id": user_b["id"], "access_level": "read"},
        headers=hdr_a,
    ).status in (200, 201)

    assert api_context.get(f"/api/v1/accounts/{chk_a}/records", headers=hdr_b).status == 200
    assert api_context.post(
        f"/api/v1/accounts/{chk_a}/records",
        data={"value": -10.0, "date_sent": "2026-11-02", "entity": "Supermarket"},
        headers=hdr_b,
    ).status == 403
    assert api_context.put(
        f"/api/v1/accounts/{chk_a}/records/{rec_a}",
        data={"value": -10.0, "date_sent": "2026-11-01", "entity": "Supermarket"},
        headers=hdr_b,
    ).status == 403
    assert api_context.patch(
        f"/api/v1/accounts/{chk_a}/records/{rec_a}",
        data={"value": -10.0},
        headers=hdr_b,
    ).status == 403
    assert api_context.delete(f"/api/v1/accounts/{chk_a}/records/{rec_a}", headers=hdr_b).status == 403

    # 2. Cross-user private asset IDOR blocked (404) on stores and account assets
    priv_asset = api_context.post(
        "/api/v1/assets",
        data={"label": f"priv_asset_{uuid.uuid4().hex[:6]}", "description": "Private valuation"},
        headers=hdr_a,
    ).json()["id"]
    api_context.post(
        f"/api/v1/assets/{priv_asset}/values",
        data={"value": 500.0, "value_date": "2026-11-01"},
        headers=hdr_a,
    )
    asset_acc_b = api_context.post(
        "/api/v1/accounts",
        data={"name": "B Asset Account", "type": "asset", "description": "B holdings"},
        headers=hdr_b,
    ).json()["id"]
    assert api_context.post(
        f"/api/v1/accounts/{asset_acc_b}/stores",
        data={"asset_id": priv_asset, "label": "Stolen Ref", "quantity": 1.0},
        headers=hdr_b,
    ).status == 404
    assert api_context.post(
        f"/api/v1/accounts/{asset_acc_b}/assets",
        data={"asset_id": priv_asset, "quantity": 1.0},
        headers=hdr_b,
    ).status == 404

    # 3. Perspective transitive re-sharing and post-revocation access blocked
    snap_a = api_context.post(
        "/api/v1/accounts",
        data={"name": "A Reserve Snapshot", "type": "snapshot", "description": "A reserve"},
        headers=hdr_a,
    ).json()["id"]
    api_context.post(
        f"/api/v1/accounts/{snap_a}/snapshots",
        data={"value": 7500.0, "snapshot_date": "2026-11-01"},
        headers=hdr_a,
    )
    api_context.post(
        f"/api/v1/accounts/{snap_a}/access",
        data={"user_id": user_b["id"], "access_level": "read"},
        headers=hdr_a,
    )
    persp_b = api_context.post(
        "/api/v1/perspectives",
        data={"name": "B Perspective", "account_ids": [snap_a]},
        headers=hdr_b,
    ).json()["id"]
    api_context.post(
        f"/api/v1/perspectives/{persp_b}/access",
        data={"user_id": user_c["id"], "access_level": "read"},
        headers=hdr_b,
    )
    # User C has NO access to User A's account -> must not see it via User B's perspective
    view_c = api_context.get(f"/api/v1/perspectives/{persp_b}/view", headers=hdr_c).json()
    assert view_c["current_total_value"] == 0.0
    assert len(view_c.get("accounts") or []) == 0

    # User A revokes User B's access -> User B immediately stops seeing snap_a in persp_b
    assert api_context.delete(f"/api/v1/accounts/{snap_a}/access/{user_b['id']}", headers=hdr_a).status == 204
    view_b_after = api_context.get(f"/api/v1/perspectives/{persp_b}/view", headers=hdr_b).json()
    assert view_b_after["current_total_value"] == 0.0
    assert len(view_b_after.get("accounts") or []) == 0

    # 4. Non-enumeration: Outsider C probing wrong-type account or private asset/category gets 404
    assert api_context.get(f"/api/v1/accounts/{chk_a}/snapshots", headers=hdr_c).status == 404
    assert api_context.delete(f"/api/v1/assets/{priv_asset}", headers=hdr_c).status == 404
    priv_cat = api_context.post(
        "/api/v1/categories", data={"name": f"SecretCat_{uuid.uuid4().hex[:6]}"}, headers=hdr_a
    ).json()["id"]
    assert api_context.delete(f"/api/v1/categories/{priv_cat}", headers=hdr_c).status == 404

    # 5. CORS preflight with disallowed Origin against allowed Host rejected with 403
    cors_res = api_context.fetch(
        "/api/v1/hello",
        method="OPTIONS",
        headers={"Host": "www.plannedwallet.com", "Origin": "https://untrusted.example"},
    )
    assert cors_res.status == 403
    assert "access-control-allow-origin" not in {k.lower(): v for k, v in cors_res.headers.items()}

    # 6. Per-username auth rate limiting returns 429 RATE_LIMIT_EXCEEDED with Retry-After
    rate_target = f"ratelimit_{uuid.uuid4().hex[:8]}"
    got_429 = False
    for _ in range(25):
        rl_res = api_context.post(
            f"/api/v1/users/{rate_target}/token",
            data={"password": "WrongPassword123!", "totp_code": "000000"},
        )
        if rl_res.status == 429:
            assert rl_res.json().get("error") == "RATE_LIMIT_EXCEEDED"
            assert "retry-after" in {k.lower(): v for k, v in rl_res.headers.items()}
            got_429 = True
            break
        assert rl_res.status == 401
    assert got_429, "Expected per-username rate limit to trigger 429 within 25 login attempts"

    # 7. Password change & account recovery invalidate prior web JWTs on /token/refresh (401 TOKEN_REVOKED)
    new_pw = "RotatedSecPassword456!"
    chg_res = api_context.post(
        f"/api/v1/users/{user_a['username']}/password",
        headers=hdr_a,
        data={
            "old_password": user_a["password"],
            "new_password": new_pw,
            "new_password_confirm": new_pw,
            "totp_code": compute_totp_code(secret_a),
        },
    )
    assert chg_res.status == 200
    stale_ref_pw = api_context.post(f"/api/v1/users/{user_a['username']}/token/refresh", headers=hdr_a)
    assert stale_ref_pw.status == 401
    assert stale_ref_pw.json().get("error") == "TOKEN_REVOKED"

    tok_a2 = api_context.post(
        f"/api/v1/users/{user_a['username']}/token",
        data={"password": new_pw, "totp_code": compute_totp_code(secret_a)},
    ).json()["access_token"]
    hdr_a2 = {"Authorization": f"Bearer {tok_a2}"}

    rec_res = api_context.post(
        f"/api/v1/users/{user_a['username']}/recover",
        data={"recovery_phrase": phrase_a, "new_password": "RecoveredSecPassword789!"},
    )
    assert rec_res.status == 200
    stale_ref_rec = api_context.post(f"/api/v1/users/{user_a['username']}/token/refresh", headers=hdr_a2)
    assert stale_ref_rec.status == 401
    assert stale_ref_rec.json().get("error") == "TOKEN_REVOKED"

    tok_a3 = api_context.post(
        f"/api/v1/users/{user_a['username']}/token",
        data={"password": "RecoveredSecPassword789!", "totp_code": compute_totp_code(rec_res.json()["totp_secret"])},
    ).json()["access_token"]

    # Cleanup
    assert api_context.delete(
        f"/api/v1/users/{user_a['username']}", headers={"Authorization": f"Bearer {tok_a3}"}
    ).status == 204
    assert api_context.delete(f"/api/v1/users/{user_b['username']}", headers=hdr_b).status == 204
    assert api_context.delete(f"/api/v1/users/{user_c['username']}", headers=hdr_c).status == 204


def test_malformed_uuid_safeguards_return_400_never_500(api_context: APIRequestContext):
    """
    Verify UUID validation safeguards reject malformed UUIDs in path parameters
    and request bodies with 400 INVALID_ID rather than leaking PostgreSQL 500 errors.
    """
    _, token = create_authenticated_user(api_context)
    hdr = {"Authorization": f"Bearer {token}"}

    chk_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "UUID Check Account", "type": "checking", "description": "Checking"},
        headers=hdr,
    ).json()["id"]
    snap_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "UUID Snapshot Account", "type": "snapshot", "description": "Snapshot"},
        headers=hdr,
    ).json()["id"]
    ast_id = api_context.post(
        "/api/v1/accounts",
        data={"name": "UUID Asset Account", "type": "asset", "description": "Assets"},
        headers=hdr,
    ).json()["id"]

    # 1. Malformed UUIDs in route path parameters must all return 400 INVALID_ID
    path_probes = [
        ("GET", "/api/v1/accounts/not-a-uuid"),
        ("GET", "/api/v1/accounts/not-a-uuid/flows"),
        ("GET", f"/api/v1/accounts/{snap_id}/flows/not-a-uuid"),
        ("DELETE", f"/api/v1/accounts/{snap_id}/flows/not-a-uuid"),
        ("GET", f"/api/v1/accounts/{snap_id}/snapshots/not-a-uuid"),
        ("GET", f"/api/v1/accounts/{chk_id}/records/not-a-uuid"),
        ("GET", f"/api/v1/accounts/{chk_id}/reconcile-reports/not-a-uuid"),
        ("GET", f"/api/v1/accounts/{ast_id}/stores/not-a-uuid"),
        ("GET", "/api/v1/assets/not-a-uuid"),
        ("GET", "/api/v1/categories/not-a-uuid"),
        ("GET", "/api/v1/perspectives/not-a-uuid"),
        ("GET", "/api/v1/recurring-transactions/not-a-uuid"),
    ]
    for method, path in path_probes:
        res = api_context.fetch(path, method=method, headers=hdr)
        assert res.status == 400, f"{method} {path}: expected 400, got {res.status}: {res.text()}"
        assert res.json().get("error") == "INVALID_ID"

    # 2. Malformed UUIDs in JSON request bodies must return 400 INVALID_ID (never 500)
    body_probes = [
        (
            "POST",
            f"/api/v1/accounts/{chk_id}/records",
            {"value": -15.0, "date_sent": "2026-11-10", "entity": "Market", "category_id": "not-a-uuid"},
        ),
        (
            "POST",
            f"/api/v1/accounts/{chk_id}/reconcile-reports",
            {"report_date": "2026-11-30", "starting_balance": 0.0, "ending_balance": 0.0, "record_ids": ["not-a-uuid"]},
        ),
        (
            "POST",
            f"/api/v1/accounts/{ast_id}/assets",
            {"asset_id": "not-a-uuid", "quantity": 1.0, "asset_date": "2026-11-10"},
        ),
        (
            "POST",
            f"/api/v1/accounts/{snap_id}/access",
            {"user_id": "not-a-uuid", "access_level": "read"},
        ),
        (
            "POST",
            "/api/v1/recurring-transactions",
            {"account_id": "not-a-uuid", "amount": -50.0, "frequency": "monthly", "entity": "Utility"},
        ),
        (
            "POST",
            "/api/v1/perspectives",
            {"name": "Bad Account Links", "account_ids": ["not-a-uuid"]},
        ),
    ]
    for method, path, payload in body_probes:
        res = api_context.fetch(path, method=method, headers=hdr, data=payload)
        assert res.status == 400, f"{method} {path}: expected 400, got {res.status}: {res.text()}"
        assert res.json().get("error") == "INVALID_ID"
