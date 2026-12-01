import hashlib
import uuid
import pytest
from playwright.sync_api import APIRequestContext

from conftest import (
    compute_totp_code,
    decode_jwt_unverified,
    load_frontend_pdf_bytes,
)


def _seed_tier_test_user(
    api_context: APIRequestContext,
    raw_context: APIRequestContext,
) -> dict:
    username = f"tier_e2e_{uuid.uuid4().hex[:8]}"
    password = "TierE2EPassword123!"

    reg_res = api_context.post(
        "/api/v1/users",
        data={"username": username, "email": f"{username}@example.com", "password": password},
    )
    assert reg_res.status == 201, f"User create failed: {reg_res.text()}"
    totp_secret = reg_res.json()["totp_secret"]

    tok_res = api_context.post(
        f"/api/v1/users/{username}/token",
        data={"password": password, "totp_code": compute_totp_code(totp_secret)},
    )
    assert tok_res.status == 200, f"Login failed: {tok_res.text()}"
    token = tok_res.json()["access_token"]
    headers = {"Authorization": f"Bearer {token}"}
    claims = decode_jwt_unverified(token)
    is_subscriber = claims.get("subscriber") is True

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

    snap_res = api_context.post(
        "/api/v1/accounts",
        data={"name": "Retirement Horizon Snapshot", "type": "snapshot", "description": "Portfolio"},
        headers=headers,
    )
    assert snap_res.status == 201, f"Create snapshot failed: {snap_res.text()}"

    return {
        "username": username,
        "password": password,
        "totp_secret": totp_secret,
        "headers": headers,
        "is_subscriber": is_subscriber,
    }


@pytest.mark.ui
def test_session_tier_pill_and_downgrade_ui(
    api_context: APIRequestContext,
    raw_context: APIRequestContext,
    playwright_instance,
    target_server: str,
):
    """Browser E2E test verifying the Premium/Basic tier pill and in-session downgrade modal."""
    root_res = raw_context.get("/")
    if root_res.status != 200 or "Planned Wallet" not in root_res.text():
        pytest.skip(f"Frontend UI is not served at {target_server} (backend-only target)")

    seeded = _seed_tier_test_user(api_context, raw_context)
    browser = playwright_instance.chromium.launch(headless=True)
    try:
        context = browser.new_context()
        page = context.new_page()
        page.goto(target_server, wait_until="networkidle")

        page.fill("#signin-username", seeded["username"])
        page.fill("#signin-password", seeded["password"])
        page.fill("#signin-totp", compute_totp_code(seeded["totp_secret"]))
        page.locator('form button[type="submit"]').click()

        pill = page.locator('[data-testid="session-tier-pill"]')
        pill.wait_for(state="visible", timeout=15000)

        user_btn = page.locator(f'button[aria-label="View user details for {seeded["username"]}"]')
        user_btn.wait_for(state="visible", timeout=15000)

        if seeded["is_subscriber"]:
            assert pill.text_content().strip() == "Premium"
            assert "tier-pill-premium" in (pill.get_attribute("class") or "")

            # Cash Flows tab is initially visible on snapshot account for Premium session
            page.locator('button:has-text("Cash Flows")').wait_for(state="visible", timeout=10000)

            # Open User Details and click "Hide Premium Features"
            user_btn.click()
            downgrade_btn = page.locator('button:has-text("Hide Premium Features")')
            downgrade_btn.wait_for(state="visible", timeout=10000)
            downgrade_btn.click()

            # Verify confirmation modal messaging and confirm downgrade
            dialog = page.locator('[role="dialog"]')
            dialog.wait_for(state="visible", timeout=5000)
            dialog_text = dialog.text_content() or ""
            assert "sign out and sign back in" in dialog_text.lower()
            dialog.locator('button:has-text("Hide Premium Features")').click()

            # Pill flips to green Basic and Hide Premium Features button disappears
            page.wait_for_function(
                """() => {
                    const el = document.querySelector('[data-testid="session-tier-pill"]');
                    return Boolean(el && el.textContent && el.textContent.trim() === 'Basic');
                }""",
                timeout=10000,
            )
            assert "tier-pill-basic" in (pill.get_attribute("class") or "")
            assert page.locator('button:has-text("Hide Premium Features")').count() == 0

            # Navigate back to snapshot account and confirm Cash Flows tab is hidden
            page.locator('button:has-text("Back to Accounts")').click()
            page.locator('h2:has-text("Retirement Horizon Snapshot")').wait_for(state="visible", timeout=10000)
            assert page.locator('button:has-text("Cash Flows")').count() == 0
        else:
            assert pill.text_content().strip() == "Basic"
            assert "tier-pill-basic" in (pill.get_attribute("class") or "")

            # Open User Details and verify Hide Premium Features button is not shown
            user_btn.click()
            page.locator('h2:has-text("User Details")').wait_for(state="visible", timeout=10000)
            assert page.locator('button:has-text("Hide Premium Features")').count() == 0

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
