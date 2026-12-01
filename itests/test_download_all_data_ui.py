import csv
import hashlib
import io
import uuid
import zipfile
from pathlib import Path
import pytest
from playwright.sync_api import APIRequestContext

from conftest import (
    compute_totp_code,
    decode_jwt_unverified,
    load_frontend_pdf_bytes,
)


def _seed_user_with_all_account_types(
    api_context: APIRequestContext,
    raw_context: APIRequestContext,
) -> dict:
    """Create a user via API and populate all 5 account types with representative data."""
    username = f"export_e2e_{uuid.uuid4().hex[:8]}"
    password = "ExportE2EPassword123!"

    reg_res = api_context.post(
        "/api/v1/users",
        data={
            "username": username,
            "email": f"{username}@example.com",
            "password": password,
        },
    )
    assert reg_res.status == 201, f"User create failed: {reg_res.text()}"
    reg_data = reg_res.json()
    totp_secret = reg_data["totp_secret"]

    tok_res = api_context.post(
        f"/api/v1/users/{username}/token",
        data={"password": password, "totp_code": compute_totp_code(totp_secret)},
    )
    assert tok_res.status == 200, f"Login failed: {tok_res.text()}"
    token = tok_res.json()["access_token"]
    headers = {"Authorization": f"Bearer {token}"}
    claims = decode_jwt_unverified(token)
    is_subscriber = claims.get("subscriber") is True

    # Ensure policy is approved if ENFORCE_POLICY is active on the server
    if claims.get("terms_approved") is False:
        terms_sha = hashlib.sha256(load_frontend_pdf_bytes(raw_context, "terms-of-use.pdf")).hexdigest()
        privacy_sha = hashlib.sha256(
            load_frontend_pdf_bytes(raw_context, "privacy-and-security-policy.pdf")
        ).hexdigest()
        agree_res = api_context.post(
            f"/api/v1/users/{username}/policy-agreements",
            data={
                "is_us_customer": True,
                "terms_of_use_sha256": terms_sha,
                "privacy_policy_sha256": privacy_sha,
            },
            headers=headers,
        )
        assert agree_res.status == 201, f"Policy agreement failed: {agree_res.text()}"

    cat_res = api_context.post(
        "/api/v1/categories",
        data={"name": "Household Supplies"},
        headers=headers,
    )
    assert cat_res.status == 201, cat_res.text()
    cat_id = cat_res.json()["id"]

    # 1. Checking account + records
    chk = api_context.post(
        "/api/v1/accounts",
        data={"name": "Primary Everyday Checking", "type": "checking", "description": "Daily checking"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={
            "value": 2400.00,
            "date_sent": "2026-02-01",
            "date_cleared": "2026-02-02",
            "entity": "Employer Payroll",
            "description": "Salary deposit",
        },
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{chk['id']}/records",
        data={
            "value": -87.50,
            "date_sent": "2026-02-05",
            "entity": "Corner Grocery",
            "description": "Weekly groceries",
            "category_id": cat_id,
        },
        headers=headers,
    ).status == 201

    # 2. Savings account + record
    sav = api_context.post(
        "/api/v1/accounts",
        data={"name": "Emergency Reserve Savings", "type": "savings", "description": "Reserve cash"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/accounts/{sav['id']}/records",
        data={
            "value": 1500.00,
            "date_sent": "2026-02-03",
            "date_cleared": "2026-02-03",
            "entity": "Reserve Transfer",
            "description": "Emergency fund",
        },
        headers=headers,
    ).status == 201

    # 3. Credit card account + record
    cc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Everyday Rewards Card", "type": "credit card", "description": "Main card"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/accounts/{cc['id']}/records",
        data={
            "value": -64.25,
            "date_sent": "2026-02-06",
            "entity": "Neighborhood Cafe",
            "description": "Lunch and coffee",
        },
        headers=headers,
    ).status == 201

    # 4. Snapshot account + valuations (+ cash flows when subscriber)
    snap = api_context.post(
        "/api/v1/accounts",
        data={"name": "Retirement Horizon Snapshot", "type": "snapshot", "description": "Portfolio"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/accounts/{snap['id']}/snapshots",
        data={"value": 12000.00, "snapshot_date": "2026-02-01"},
        headers=headers,
    ).status == 201
    assert api_context.post(
        f"/api/v1/accounts/{snap['id']}/snapshots",
        data={"value": 12850.50, "snapshot_date": "2026-02-15"},
        headers=headers,
    ).status == 201

    # 5. Asset account + asset class + valuation + store + records (+ cash flow when subscriber)
    asset_acc = api_context.post(
        "/api/v1/accounts",
        data={"name": "Precious Metals Portfolio", "type": "asset", "description": "Metal holdings"},
        headers=headers,
    ).json()
    asset_label = f"GOLD-OZ-{uuid.uuid4().hex[:5]}"
    asset = api_context.post(
        "/api/v1/assets",
        data={"label": asset_label, "description": "Gold bullion ounce"},
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/assets/{asset['id']}/values",
        data={"value": 2450.00, "value_date": "2026-02-15"},
        headers=headers,
    ).status == 201
    store = api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/stores",
        data={
            "asset_id": asset["id"],
            "label": "Vault Box Red",
            "description": "Home safe",
            "quantity": 1.5,
            "record_date": "2026-02-01",
        },
        headers=headers,
    ).json()
    assert api_context.post(
        f"/api/v1/accounts/{asset_acc['id']}/stores/{store['id']}/records",
        data={"quantity": 2.25, "record_date": "2026-02-15"},
        headers=headers,
    ).status == 201

    if is_subscriber:
        assert api_context.post(
            f"/api/v1/accounts/{snap['id']}/flows",
            data={"amount": 10000.00, "flow_date": "2026-02-01", "description": "Initial funding"},
            headers=headers,
        ).status == 201
        assert api_context.post(
            f"/api/v1/accounts/{snap['id']}/flows",
            data={"amount": -500.00, "flow_date": "2026-02-10", "description": "Cash withdrawal"},
            headers=headers,
        ).status == 201
        assert api_context.post(
            f"/api/v1/accounts/{asset_acc['id']}/flows",
            data={"amount": 4800.00, "flow_date": "2026-02-01", "description": "Bullion purchase"},
            headers=headers,
        ).status == 201

    return {
        "username": username,
        "password": password,
        "totp_secret": totp_secret,
        "headers": headers,
        "is_subscriber": is_subscriber,
        "asset_label": asset_label,
    }


def _read_csv_from_zip(zf: zipfile.ZipFile, filename: str) -> list[dict]:
    with zf.open(filename) as fp:
        text = fp.read().decode("utf-8")
    return list(csv.DictReader(io.StringIO(text)))


@pytest.mark.ui
def test_download_all_data_zip_e2e_in_browser(
    playwright_instance,
    api_context: APIRequestContext,
    raw_context: APIRequestContext,
    target_server: str,
    tmp_path: Path,
):
    """
    End-to-end headless Chromium test:
    1. Seeds a user with all 5 account types (plus cash flows when subscriber=True).
    2. Signs into the live web UI at TARGET_SERVER.
    3. Opens User Details and clicks "Download All Data".
    4. Captures the browser-generated ZIP archive, extracts every CSV, and validates
       exact filenames, headers, rows, categories, quantities, and subscriber cash flows.
    """
    root_res = raw_context.get("/")
    if root_res.status != 200 or "Planned Wallet" not in root_res.text():
        pytest.skip(f"Frontend UI is not served at {target_server} (backend-only target)")

    seeded = _seed_user_with_all_account_types(api_context, raw_context)
    browser = playwright_instance.chromium.launch(headless=True)
    try:
        context = browser.new_context(accept_downloads=True)
        page = context.new_page()
        page.goto(target_server, wait_until="networkidle")

        # Sign in through the real UI
        page.fill("#signin-username", seeded["username"])
        page.fill("#signin-password", seeded["password"])
        page.fill("#signin-totp", compute_totp_code(seeded["totp_secret"]))
        page.locator('form button[type="submit"]').click()

        # Open User Details from the top banner
        user_btn = page.locator(f'button[aria-label="View user details for {seeded["username"]}"]')
        user_btn.wait_for(state="visible", timeout=15000)
        user_btn.click()

        # Click "Download All Data" and capture the generated ZIP download
        dl_btn = page.locator('button:has-text("Download All Data")')
        dl_btn.wait_for(state="visible", timeout=10000)
        # Wait until accounts finish loading and button is enabled
        page.wait_for_function(
            """() => {
                const btns = Array.from(document.querySelectorAll('button'));
                const btn = btns.find(b => b.textContent && b.textContent.includes('Download All Data'));
                return Boolean(btn && !btn.disabled);
            }""",
            timeout=15000,
        )

        with page.expect_download(timeout=20000) as dl_info:
            dl_btn.click()

        download = dl_info.value
        assert download.suggested_filename.startswith("planned-wallet-export-")
        assert download.suggested_filename.endswith(".zip")

        zip_path = tmp_path / download.suggested_filename
        download.save_as(str(zip_path))

        with zipfile.ZipFile(zip_path, "r") as zf:
            names = set(zf.namelist())
            expected_base = {
                "Primary_Everyday_Checking.csv",
                "Emergency_Reserve_Savings.csv",
                "Everyday_Rewards_Card.csv",
                "Retirement_Horizon_Snapshot.csv",
                "Precious_Metals_Portfolio.csv",
            }
            assert expected_base.issubset(names), f"Missing expected CSVs in ZIP: {expected_base - names} (got {names})"

            # Verify checking CSV rows + category resolution
            chk_rows = _read_csv_from_zip(zf, "Primary_Everyday_Checking.csv")
            assert len(chk_rows) == 2
            assert chk_rows[0]["entity"] == "Employer Payroll"
            assert chk_rows[0]["value"] == "2400"
            assert chk_rows[0]["date_cleared"] == "2026-02-02"
            assert chk_rows[1]["entity"] == "Corner Grocery"
            assert chk_rows[1]["value"] == "-87.5"
            assert chk_rows[1]["category"] == "Household Supplies"

            # Verify savings CSV
            sav_rows = _read_csv_from_zip(zf, "Emergency_Reserve_Savings.csv")
            assert len(sav_rows) == 1
            assert sav_rows[0]["entity"] == "Reserve Transfer"
            assert sav_rows[0]["value"] == "1500"

            # Verify credit card CSV
            cc_rows = _read_csv_from_zip(zf, "Everyday_Rewards_Card.csv")
            assert len(cc_rows) == 1
            assert cc_rows[0]["entity"] == "Neighborhood Cafe"
            assert cc_rows[0]["value"] == "-64.25"

            # Verify snapshot valuations CSV
            snap_rows = _read_csv_from_zip(zf, "Retirement_Horizon_Snapshot.csv")
            assert len(snap_rows) == 2
            assert snap_rows[0]["snapshot_date"] == "2026-02-01"
            assert snap_rows[0]["value"] == "12000"
            assert snap_rows[1]["snapshot_date"] == "2026-02-15"
            assert snap_rows[1]["value"] == "12850.5"

            # Verify asset stores & quantity records CSV
            asset_rows = _read_csv_from_zip(zf, "Precious_Metals_Portfolio.csv")
            assert len(asset_rows) == 2
            assert asset_rows[0]["store_label"] == "Vault Box Red"
            assert asset_rows[0]["asset_label"] == seeded["asset_label"]
            assert asset_rows[0]["quantity"] == "1.5"
            assert asset_rows[1]["quantity"] == "2.25"

            # Verify cash flows CSVs are present ONLY when subscriber=True
            if seeded["is_subscriber"]:
                assert "Retirement_Horizon_Snapshot_cash_flows.csv" in names
                assert "Precious_Metals_Portfolio_cash_flows.csv" in names
                snap_flow_rows = _read_csv_from_zip(zf, "Retirement_Horizon_Snapshot_cash_flows.csv")
                assert len(snap_flow_rows) == 2
                assert snap_flow_rows[0]["direction"] == "money_in"
                assert snap_flow_rows[0]["amount"] == "10000"
                assert snap_flow_rows[1]["direction"] == "money_out"
                assert snap_flow_rows[1]["amount"] == "-500"

                asset_flow_rows = _read_csv_from_zip(zf, "Precious_Metals_Portfolio_cash_flows.csv")
                assert len(asset_flow_rows) == 1
                assert asset_flow_rows[0]["direction"] == "money_in"
                assert asset_flow_rows[0]["amount"] == "4800"
            else:
                assert "Retirement_Horizon_Snapshot_cash_flows.csv" not in names
                assert "Precious_Metals_Portfolio_cash_flows.csv" not in names

        context.close()
    finally:
        browser.close()
        assert (
            api_context.delete(
                f"/api/v1/users/{seeded['username']}",
                headers=seeded["headers"],
            ).status
            == 204
        )
