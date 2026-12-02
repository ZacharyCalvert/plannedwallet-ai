# Planned Wallet - Database Schema & API Specification

## 1. Database Schema

The database is PostgreSQL 16. All table schemas and constraints are defined in `backend-api/internal/database/init.sql`.

### 1.1 `users`
Stores registered user accounts with encrypted credentials and TOTP secrets.
- `id` (UUID, Primary Key)
- `username` (VARCHAR(50), Unique, Not Null)
- `email` (VARCHAR(255), Unique, Not Null)
- `password_hash` (VARCHAR(255), Not Null) - bcrypt hashed password
- `totp_secret` (VARCHAR(64), Not Null, Default '') - RFC 6238 TOTP base32 secret
- `token_version` (INTEGER, Not Null, Default 1) - Incremented on password change and account recovery and verified on `/token/refresh` to prevent refreshing previously issued web JWT sessions
- `last_totp_step` (BIGINT, Not Null, Default 0) - Tracks the latest accepted 30-second TOTP counter step for replay prevention when enabled
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())

### 1.2 `accounts`
Stores financial accounts owned by an administrator/owner user.
- `id` (UUID, Primary Key)
- `admin_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `name` (VARCHAR(100), Not Null) - Must contain at most 4 digits (`0-9`) to prevent storing account, routing, credit card, or Social Security numbers
- `type` (VARCHAR(50), Not Null) - Account type: `checking`, `savings`, `credit card`, `asset`, `snapshot`
- `description` (VARCHAR(255), Not Null) - Must contain at most 4 digits (`0-9`)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())

### 1.3 `account_access`
Enforces multi-user access control and sharing permissions.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `access_level` (VARCHAR(20), Not Null) - Allowed: `'read'`, `'edit'`, `'admin'`
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_account_access_account_user UNIQUE (account_id, user_id)`
- **Indexes**: `idx_account_access_user_id`, `idx_account_access_account_id`

### 1.4 `categories`
Stores transaction categories for `checking`, `savings`, and `credit card` records.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Nullable, FK -> `users(id)` ON DELETE CASCADE) - `NULL` for global default categories (`Housing`, `Transportation`, `Groceries`, `Utilities`, `Healthcare`, `Insurance`, `Debt`, `Income`)
- `name` (VARCHAR(100), Not Null)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraints**: `UNIQUE NULLS NOT DISTINCT (user_id, name)`, `uq_categories_user_lower_name (user_id, LOWER(name)) NULLS NOT DISTINCT`
- **Index**: `idx_categories_user_id`

### 1.5 `reconcile_reports`
Stores completed reconciliation reports for `checking`, `savings`, and `credit card` accounts.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `name` (VARCHAR(100), Not Null, Default '') - Optional label (e.g. `Jan2026`, `Year-End`)
- `report_date` (DATE, Not Null) - Report date (also applied as `date_cleared` for any attached record missing a cleared date)
- `starting_balance` (DOUBLE PRECISION, Not Null)
- `ending_balance` (DOUBLE PRECISION, Not Null) - Enforced to equal `starting_balance + SUM(attached records)`
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_reconcile_reports_account_date (account_id, report_date DESC)`

### 1.6 `checking_records`
Stores transaction line items for `checking`, `savings`, and `credit card` accounts.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `category_id` (UUID, Nullable, FK -> `categories(id)` ON DELETE SET NULL) - Optional transaction category; set to `NULL` if a user-owned category is deleted
- `reconcile_report_id` (UUID, Nullable, FK -> `reconcile_reports(id)` ON DELETE SET NULL) - Links a record to at most one reconcile report; reconciled records lock `value`, `date_sent`, `date_cleared`, and `entity` (`409 Conflict` on edits)
- `recurring_transaction_id` (UUID, Nullable, FK -> `recurring_transactions(id)` ON DELETE SET NULL) - Optional link to a recurring bill or income (auto-populated on recurring Apply; used for symmetric variable bill variance in budgets)
- `exclude_from_budget` (BOOLEAN, Not Null, Default `FALSE`) - When `TRUE`, excludes the transaction from budget discretionary spend calculations (auto-set to `TRUE` on recurring transfer legs)
- `value` (DOUBLE PRECISION, Not Null) - Positive (credits/deposits) or negative (debits/expenses)
- `date_sent` (DATE, Not Null)
- `date_cleared` (DATE, Nullable)
- `entity` (VARCHAR(255), Not Null) - Payee or payer
- `description` (VARCHAR(500), Not Null, Default '')
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Indexes**: `idx_checking_records_account_datesent (account_id, date_sent DESC)`, `idx_checking_records_category_id (category_id)`, `idx_checking_records_reconcile_report_id (reconcile_report_id)`, `idx_checking_records_recurring_tx_id (recurring_transaction_id)`

### 1.5 `assets`
Stores asset definitions (e.g. Bitcoin, Silver, Stocks).
- `id` (UUID, Primary Key)
- `user_id` (UUID, Nullable, FK -> `users(id)` ON DELETE CASCADE) - `NULL` for globally available assets
- `label` (VARCHAR(100), Not Null) - Asset ticker/symbol (e.g. `btc`, `slv-oz`)
- `description` (VARCHAR(200), Not Null, Default '')
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraints**:
  - `CONSTRAINT uq_assets_user_label UNIQUE NULLS NOT DISTINCT (user_id, label)`
  - `CREATE UNIQUE INDEX uq_assets_user_lower_label ON assets (user_id, LOWER(label)) NULLS NOT DISTINCT`
- **Indexes**: `idx_assets_user_id`, `idx_assets_label`

### 1.6 `asset_values`
Stores date-keyed valuation points for assets.
- `id` (UUID, Primary Key)
- `asset_id` (UUID, Not Null, FK -> `assets(id)` ON DELETE CASCADE)
- `value` (DOUBLE PRECISION, Not Null) - USD price per unit
- `value_date` (DATE, Not Null)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_asset_values_asset_date UNIQUE (asset_id, value_date)`
- **Index**: `idx_asset_values_asset_date (asset_id, value_date DESC)`

### 1.7 `asset_stores`
Maps asset classes to unique labeled storage locations / holdings within an asset account.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `asset_id` (UUID, Not Null, FK -> `assets(id)` ON DELETE CASCADE)
- `label` (VARCHAR(100), Not Null) - Unique label within account (e.g. "red", "blue", "attic box", "silver mattress")
- `description` (VARCHAR(500), Not Null, Default `''`)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraints**: `CONSTRAINT uq_asset_stores_account_asset_label UNIQUE (account_id, asset_id, label)`, `uq_asset_stores_account_asset_lower_label (account_id, asset_id, LOWER(label))`
- **Indexes**: `idx_asset_stores_account_id`, `idx_asset_stores_asset_id`

### 1.8 `asset_store_records`
Stores point-in-time quantity records by date for a given asset store.
- `id` (UUID, Primary Key)
- `asset_store_id` (UUID, Not Null, FK -> `asset_stores(id)` ON DELETE CASCADE)
- `quantity` (DOUBLE PRECISION, Not Null, `CHECK (quantity > 0)`)
- `record_date` (DATE, Not Null)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_asset_store_records_store_date UNIQUE (asset_store_id, record_date)`
- **Indexes**: `idx_asset_store_records_store_id`, `idx_asset_store_records_store_date (asset_store_id, record_date DESC)`

### 1.9 `account_assets`
Legacy asset mapping table retained for backward compatibility.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `asset_id` (UUID, Not Null, FK -> `assets(id)` ON DELETE CASCADE)
- `quantity` (DOUBLE PRECISION, Not Null, `CHECK (quantity > 0)`)
- `asset_date` (DATE, Not Null, Default `CURRENT_DATE`)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_account_assets_account_asset_date UNIQUE (account_id, asset_id, asset_date)`
- **Indexes**: `idx_account_assets_account_id`, `idx_account_assets_asset_id`, `idx_account_assets_account_date (account_id, asset_date DESC)`

### 1.10 `account_snapshots`
Stores manual point-in-time valuations for `snapshot` accounts.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `value` (DOUBLE PRECISION, Not Null) - Account valuation in USD
- `snapshot_date` (DATE, Not Null)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_account_snapshots_account_date UNIQUE (account_id, snapshot_date)`
- **Index**: `idx_account_snapshots_account_date (account_id, snapshot_date ASC)`

### 1.10.1 `account_snapshot_flows`
Stores money-in (positive) and money-out (negative) cash flows for `snapshot` and `asset` accounts so premium users can track net contributions and total gain/loss over time. Multiple cash flows are permitted on the same date.
- `id` (UUID, Primary Key)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `amount` (DOUBLE PRECISION, Not Null, `CHECK (amount <> 0)`) - Positive for money in, negative for money out
- `flow_date` (DATE, Not Null) - Effective date of the contribution or withdrawal (`YYYY-MM-DD`)
- `description` (VARCHAR(255), Not Null, Default `''`) - Optional user note
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_account_snapshot_flows_account_date (account_id, flow_date ASC, created_at ASC)`

### 1.11 `captchas`
Shared backing store for ephemeral CAPTCHA challenges to support 12-factor stateless application instances. Expired challenges older than 5 minutes are purged on application startup and expired on retrieval.
- `id` (VARCHAR(64), Primary Key) - Challenge identifier
- `digits` (BYTEA, Not Null) - Challenge solution digits
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_captchas_created_at (created_at)`

### 1.12 `subscriptions`
Stores paid subscriber membership records defining service periods for users.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `paid_date` (DATE, Not Null) - Date payment was recorded
- `subscriber_ends` (DATE, Not Null) - Final full day of paid services being active
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Indexes**: `idx_subscriptions_user_id`, `idx_subscriptions_user_ends (user_id, subscriber_ends DESC)`

### 1.13 `perspectives`
Stores multi-account aggregated perspective metadata.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `name` (VARCHAR(100), Not Null)
- `description` (VARCHAR(255), Not Null, Default `''`)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_perspectives_user_id (user_id)`

### 1.14 `perspective_settings`
Stores analytical viewing preferences and calculation settings.
- `id` (UUID, Primary Key)
- `perspective_id` (UUID, Not Null, FK -> `perspectives(id)` ON DELETE CASCADE)
- `show_financial_trend` (BOOLEAN, Not Null, Default TRUE)
- `show_categories` (BOOLEAN, Not Null, Default FALSE)
- `show_earmarks` (BOOLEAN, Not Null, Default FALSE) - When TRUE for the perspective owner, reduces current cycle trend and `current_total_value` by linked earmarked bills
- `calculate_average_daily_spend` (BOOLEAN, Not Null, Default FALSE)
- `track_ruined_date` (BOOLEAN, Not Null, Default FALSE)
- `custom_daily_spend` (DOUBLE PRECISION, Nullable)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_perspective_settings_perspective UNIQUE (perspective_id)`
- **Index**: `idx_perspective_settings_perspective_id (perspective_id)`

### 1.15 `perspective_accounts`
Maps financial accounts into aggregated perspectives.
- `id` (UUID, Primary Key)
- `perspective_id` (UUID, Not Null, FK -> `perspectives(id)` ON DELETE CASCADE)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_perspective_accounts_perspective_account UNIQUE (perspective_id, account_id)`
- **Indexes**: `idx_perspective_accounts_perspective_id`, `idx_perspective_accounts_account_id`

### 1.16 `perspective_access`
Multi-user sharing and role-based permissions (`read`, `edit`, `admin`) for perspectives.
- `id` (UUID, Primary Key)
- `perspective_id` (UUID, Not Null, FK -> `perspectives(id)` ON DELETE CASCADE)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `access_level` (VARCHAR(20), Not Null) - `'read'`, `'edit'`, `'admin'`
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_perspective_access_perspective_user UNIQUE (perspective_id, user_id)`
- **Indexes**: `idx_perspective_access_perspective_id`, `idx_perspective_access_user_id`

### 1.17 `policy_agreements`
Immutable-style ledger recording when users accepted the Privacy Policy, Terms of Use, and 18+ US adult consumer confirmation.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `terms_sha256` (VARCHAR(64), Not Null) - SHA-256 hex digest of the Terms of Use PDF presented to the user (must match `PW_TERMS` when policy enforcement is active)
- `privacy_sha256` (VARCHAR(64), Not Null) - SHA-256 hex digest of the Privacy & Security Policy PDF presented to the user (must match `PW_PRIVACY` when policy enforcement is active)
- `terms_approved` (BOOLEAN, Not Null)
- `privacy_approved` (BOOLEAN, Not Null)
- `us_adult_consumer_confirmed` (BOOLEAN, Not Null) - Affirmative confirmation that the user is at least 18 years of age and a customer located in the United States
- `active` (BOOLEAN, Not Null, Default TRUE) - Can be flagged `FALSE` across existing rows when policies change to require re-approval
- `client_ip` (VARCHAR(45), Not Null) - Client IP captured at agreement time
- `agreed_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Indexes**: `idx_policy_agreements_user_active (user_id, active)`, `idx_policy_agreements_user_agreed_at (user_id, agreed_at DESC)`

### 1.18 `user_recovery_keys`
Single-use ledger storing Argon2id-hashed 12-word recovery phrases and rotation/consumption audit history.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `key_hash` (VARCHAR(255), Not Null) - PHC-encoded Argon2id digest (`m=19456,t=2,p=1`) of the normalized 12-word phrase
- `key_hint` (VARCHAR(32), Not Null, Default `''`) - Masked trailing hint (e.g., `••••mber`)
- `active` (BOOLEAN, Not Null, Default TRUE) - Enforces single-use consumption (`FALSE` once recovered or rotated)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `used_at` (TIMESTAMPTZ, Nullable) - UTC timestamp when consumed during account recovery
- `used_ip` (VARCHAR(64), Not Null, Default `''`) - Client IP resolved via `resolveClientIP` at recovery time
- **Indexes**: `idx_user_recovery_keys_user_active (user_id, active)`, `idx_user_recovery_keys_user_created (user_id, created_at DESC)`

### 1.19 `mobile_tokens`
Persists 6-month device-bound widget JWT identifiers (`jti`) for validation and revocation on password change, recovery, or deletion.
- `id` (UUID, Primary Key) - JWT `jti`
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `device_hash` (VARCHAR(64), Not Null) - Lowercase SHA-256 hex digest of `X-Mobile-Identifier`
- `expires_at` (TIMESTAMPTZ, Not Null)
- `revoked_at` (TIMESTAMPTZ, Nullable)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `last_used_at` (TIMESTAMPTZ, Nullable)
- **Indexes**: `idx_mobile_tokens_user_id`, `idx_mobile_tokens_user_active (user_id) WHERE revoked_at IS NULL`, `idx_mobile_tokens_expires_at (expires_at)` (used at server startup to purge expired 6-month token/revocation records)

### 1.20 `recurring_transactions`
Unified user-scoped schedule ledger for recurring bills (`amount < 0`) and income (`amount > 0`).
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `account_id` (UUID, Nullable, FK -> `accounts(id)` ON DELETE SET NULL)
- `transfer_account_id` (UUID, Nullable, FK -> `accounts(id)` ON DELETE SET NULL, `CHECK (transfer_account_id IS NULL OR amount < 0)`, `CHECK (transfer_account_id IS NULL OR transfer_account_id <> account_id)`) - Optional destination account for transfer bills (`checking`, `savings`, `credit card`, `snapshot`, or `asset`; premium subscribers only — skipped gracefully on apply if lapsed to basic)
- `category_id` (UUID, Nullable, FK -> `categories(id)` ON DELETE SET NULL)
- `amount` (DOUBLE PRECISION, Not Null, `CHECK (amount <> 0)`)
- `last_date_applied` (DATE, Nullable)
- `frequency` (VARCHAR(20), Not Null, `CHECK (frequency IN ('weekly', 'bi-monthly', 'monthly', 'yearly'))`)
- `interval` (INTEGER, Not Null, Default `1`, `CHECK (interval >= 1)`)
- `schedule` (JSONB, Nullable)
- `name` (VARCHAR(19), Not Null, Default `''`, `CHECK (char_length(name) < 20)`)
- `entity` (VARCHAR(255), Not Null)
- `description` (VARCHAR(500), Not Null, Default `''`)
- `reminder` (BOOLEAN, Not Null, Default `FALSE`)
- `notify_days` (INTEGER, Nullable, `CHECK (notify_days IS NULL OR (notify_days >= 1 AND notify_days <= 90))`, `CHECK (reminder OR notify_days IS NULL)`) - Custom lead time in days before `next_due_date` (`1..90`), or `NULL` to use frequency defaults
- `earmark` (BOOLEAN, Not Null, Default `FALSE`, `CHECK (NOT earmark OR amount < 0)`) - Enables current-cycle balance earmarking for bills (`amount < 0`) only
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Indexes**: `idx_recurring_transactions_user_id`, `idx_recurring_transactions_account_id`, `idx_recurring_transactions_transfer_account_id`, `idx_recurring_transactions_category_id`

### 1.21 `budgets`
Stores user-scoped daily spending budgets. No database `CHECK` constraint enforces `income > bills`; auto vs. explicit daily-limit rules are enforced strictly in the controller and UI contract.
- `id` (UUID, Primary Key)
- `user_id` (UUID, Not Null, FK -> `users(id)` ON DELETE CASCADE)
- `name` (VARCHAR(100), Not Null)
- `description` (VARCHAR(255), Not Null, Default `''`)
- `start_date` (DATE, Not Null, Default `CURRENT_DATE`) - Inclusive start date for daily budget tracking
- `custom_daily_spend` (DOUBLE PRECISION, Nullable) - Explicit positive daily spend limit; when `NULL`, computed automatically as `daily_income - daily_bills`
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- `updated_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_budgets_user_id (user_id)`

### 1.22 `budget_accounts`
Maps transactional accounts (`checking`, `savings`, `credit card`) into a budget.
- `id` (UUID, Primary Key)
- `budget_id` (UUID, Not Null, FK -> `budgets(id)` ON DELETE CASCADE)
- `account_id` (UUID, Not Null, FK -> `accounts(id)` ON DELETE CASCADE)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_budget_accounts_budget_account UNIQUE (budget_id, account_id)`
- **Indexes**: `idx_budget_accounts_budget_id`, `idx_budget_accounts_account_id`

### 1.23 `budget_recurring_transactions`
Maps recurring bills (`amount < 0`) and income (`amount > 0`) into a budget.
- `id` (UUID, Primary Key)
- `budget_id` (UUID, Not Null, FK -> `budgets(id)` ON DELETE CASCADE)
- `recurring_transaction_id` (UUID, Not Null, FK -> `recurring_transactions(id)` ON DELETE CASCADE)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Constraint**: `CONSTRAINT uq_budget_recurring_tx UNIQUE (budget_id, recurring_transaction_id)`
- **Indexes**: `idx_budget_recurring_tx_budget_id`, `idx_budget_recurring_tx_recurring_id`

### 1.24 `budget_history`
Records historical and current daily budget limit periods whenever a budget's daily limit, linked bills, or linked income change.
- `id` (UUID, Primary Key)
- `budget_id` (UUID, Not Null, FK -> `budgets(id)` ON DELETE CASCADE)
- `start_date` (DATE, Not Null)
- `end_date` (DATE, Nullable) - `NULL` for the active period; set to `yesterday` when closed by a new period
- `daily_income` (DOUBLE PRECISION, Not Null, Default `0`)
- `daily_bills` (DOUBLE PRECISION, Not Null, Default `0`)
- `daily_spend_limit` (DOUBLE PRECISION, Not Null)
- `created_at` (TIMESTAMPTZ, Not Null, Default NOW())
- **Index**: `idx_budget_history_budget_dates (budget_id, start_date ASC, created_at ASC)`

---

## 2. Account Types & Behavior

1. **`checking`**: Transactional account tracking checking records. Cumulative balances are calculated bottom-up.
2. **`savings`**: Transactional savings account tracking checking records identically to `checking`.
3. **`credit card`**: Transactional credit card account tracking transactions identically to `checking`/`savings`.
4. **`asset`**: Holds collections of assets and quantities (`account_assets`). Current worth is computed as $\sum (\text{quantity} \times \text{latest\_value})$.
5. **`snapshot`**: Tracks point-in-time account valuations over time (`account_snapshots`). Ordered chronologically by `snapshot_date ASC, created_at ASC` to trend account worth over time without tracking individual transactions or asset quantities.

---

## 3. API Specification

All HTTP requests require the `X-Client-ID` header. Protected endpoints require the `Authorization: Bearer <JWT>` header. The JWT payload includes `user_id`, `username`, `subscriber` (boolean flag where `true` denotes a **premium user** via an active paid/trial subscription or `SUBSCRIBER_ALWAYS_ON=true`, unlocking premium quality-of-life features; basic users receive `false`), and `terms_approved` (boolean flag denoting active policy acceptance matching `PW_TERMS` when `ENFORCE_POLICY=true` or `PRODUCTION_ENV=true`).

### 3.1 Health
- `GET /api/health`: Database-confirmed health check endpoint (`{"status": "up"}`).
- `GET /api/v1/hello`: Liveness smoke test.

### 3.2 Authentication, Security & Users
- `GET /api/v1/captcha`: Generate a new visual CAPTCHA challenge (returns unique ID and base64 PNG data URI) to prevent automated bot account creations.
- `GET /api/v1/captcha/{captchaId}`: Stream raw PNG image bytes for a CAPTCHA challenge.
- `POST /api/v1/users`: User self-registration with password complexity, uniqueness checks, CAPTCHA verification, TOTP enrollment secret generation, and initial single-use 12-word recovery phrase issuance (`recovery_phrase`, `recovery_key_hint`).
- `GET /api/v1/users/{username}`: Retrieve the signed-in user's profile details (`id`, `username`, `email`, `recovery_key_hint`, `created_at`).
- `DELETE /api/v1/users/{username}`: Permanently delete the signed-in user and cascade all owned accounts, transaction records, reconcile reports, categories, assets, snapshots, subscriptions, perspectives, recurring transactions, recovery keys, policy agreements, and access grants.
- `POST /api/v1/users/{username}/token`: TOTP-authenticated JWT token exchange (issues a 15-minute / 900s JWT by default).
- `POST /api/v1/users/{username}/token/refresh`: Exchanges an existing, valid Bearer JWT for a freshly signed 15-minute JWT without re-entering credentials (including upgrading `terms_approved` to `true` after recording policy acceptance). Accepts an optional `downgrade=true` parameter (query parameter or JSON body `{"downgrade": true}`) to downgrade the current session to basic (`subscriber: false`) with no in-session upgrade path; subsequent refreshes preserve `subscriber: false`, and premium API endpoints reject requests with `403 PREMIUM_REQUIRED` until full re-authentication via `POST /api/v1/users/{username}/token`.
- `POST /api/v1/users/{username}/recover`: Unauthenticated credential recovery (`recovery_phrase`, `new_password`, `captcha_id`, `captcha_solution`). Verifies CAPTCHA and the active Argon2id-hashed 12-word recovery phrase, atomically resets password and TOTP secret, marks the used key inactive (`used_at`, `used_ip`), and issues a new rotated recovery phrase.
- `POST /api/v1/users/{username}/recovery-key/rotate`: Authenticated recovery phrase rotation (`password`, `totp_code`), deactivating prior active phrases and returning a fresh 12-word phrase.
- `POST /api/v1/users/{username}/password`: Authenticated password change requiring valid Bearer JWT for `{username}`, `old_password`, matching `new_password` and `new_password_confirm`, valid 6-digit `totp_code`, and CAPTCHA (`captcha_id`, `captcha_solution`, enforced per `REQUIRE_CAPTCHA` / `PRODUCTION_ENV`).
- `GET /api/v1/users/{username}/policy-agreements`: List policy agreement ledger entries for the signed-in user (permitted when `terms_approved: false`).
- `POST /api/v1/users/{username}/policy-agreements`: Append a policy agreement ledger entry confirming Terms of Use, Privacy Policy, US consumer status, and matching Terms PDF SHA-256 (`PW_TERMS`), capturing client IP and timestamp (permitted when `terms_approved: false`).
- `GET /api/v1/users/{username}/settings`: Retrieve premium user viewing settings (`account_order`, `daily_update_order`, `pinned_balances`). Returns `403 PREMIUM_REQUIRED` for basic users.
- `PATCH /api/v1/users/{username}/settings`: Partially update premium user viewing settings (`user_settings` JSONB). Returns `403 PREMIUM_REQUIRED` for basic users.

### 3.3 Accounts
- `POST /api/v1/accounts`: Create account (`checking`, `savings`, `credit card`, `asset`, `snapshot`).
- `GET /api/v1/accounts`: List accounts accessible by the user.
- `GET /api/v1/accounts/{accountId}`: Get account metadata.
- `PATCH /api/v1/accounts/{accountId}`: Partially update an account (`name` and/or `description`; requires `edit` or `admin` access; rejects immutable/unknown fields).
- `DELETE /api/v1/accounts/{accountId}`: Permanently delete account and cascade all associated records, holdings, snapshots, and perspective links (creator/admin only).

### 3.4 Account Access
- `POST /api/v1/accounts/{accountId}/access`: Grant or update user access permissions (`read`, `edit`, `admin`).
- `GET /api/v1/accounts/{accountId}/access/{userId}`: View user access level.
- `DELETE /api/v1/accounts/{accountId}/access/{userId}`: Revoke user access.

### 3.5 Checking Records & Categories
- `POST /api/v1/accounts/{accountId}/records`: Add transaction record (with optional `category_id`).
- `POST /api/v1/accounts/{accountId}/records/bulk`: Atomically bulk-insert up to **1,000** transaction records per request (hard limit of 1,000; rejects 0 with `INVALID_BULK_RECORDS` and >1,000 with `BULK_LIMIT_EXCEEDED`).
- `GET /api/v1/accounts/{accountId}/records`: List transaction records with cumulative running balances.
- `GET /api/v1/accounts/{accountId}/records/categories`: Get expense totals grouped by category (for pie chart visualization).
- `GET /api/v1/accounts/{accountId}/records/{recordId}`: Get single transaction record.
- `PUT /api/v1/accounts/{accountId}/records/{recordId}`: Update transaction record.
- `PATCH /api/v1/accounts/{accountId}/records/{recordId}`: Patch transaction record.
- `DELETE /api/v1/accounts/{accountId}/records/{recordId}`: Delete transaction record.
- `GET /api/v1/categories`: List accessible categories (global defaults, user-created, and categories used in accessible/shared accounts).
- `POST /api/v1/categories`: Create a user-scoped category.
- `GET /api/v1/categories/{categoryId}`: Get a single accessible category.
- `DELETE /api/v1/categories/{categoryId}`: Delete a user-created category (updates associated records to `category_id = null`; default categories cannot be deleted).
- `POST /api/v1/accounts/{accountId}/reconcile-reports`: Create a reconcile report (enforces `starting_balance + sum(records) == ending_balance`, defaults missing `date_cleared` to `report_date`, and locks reconciled records from `value`/`date_sent`/`date_cleared`/`entity` edits with `409 Conflict`).
- `GET /api/v1/accounts/{accountId}/reconcile-reports`: List completed reconcile reports for an account.
- `GET /api/v1/accounts/{accountId}/reconcile-reports/{reportId}`: Get a single reconcile report and its attached records.
- `DELETE /api/v1/accounts/{accountId}/reconcile-reports/{reportId}`: Delete a reconcile report, unlinking attached records (`reconcile_report_id = null`) without deleting the records.

### 3.6 Assets & Valuations
- `POST /api/v1/assets`: Create asset definition.
- `GET /api/v1/assets`: List assets (user-defined and system/global).
- `GET /api/v1/assets/{assetId}`: Get asset definition.
- `PUT /api/v1/assets/{assetId}`: Update asset label/description.
- `DELETE /api/v1/assets/{assetId}`: Delete asset definition (cascades valuations and holdings).
- `POST /api/v1/assets/{assetId}/values`: Record daily valuation for asset.
- `GET /api/v1/assets/{assetId}/values`: List daily valuations for asset.
- `GET /api/v1/assets/{assetId}/values/{valueId}`: Get specific valuation.
- `PUT /api/v1/assets/{assetId}/values/{valueId}`: Update valuation value or date.
- `DELETE /api/v1/assets/{assetId}/values/{valueId}`: Delete valuation.

### 3.7 Account Assets (Holdings)
- `POST /api/v1/accounts/{accountId}/assets`: Add asset holding to asset account.
- `GET /api/v1/accounts/{accountId}/assets`: List asset holdings and valuations in account.
- `GET /api/v1/accounts/{accountId}/assets/summary`: Get aggregated account valuation and breakdown.
- `GET /api/v1/accounts/{accountId}/assets/trend`: Retrieve time-series valuation points (`date`, `total_value`) tracking account worth over time.
- `GET /api/v1/accounts/{accountId}/assets/{assetId}`: Get specific asset holding.
- `PUT /api/v1/accounts/{accountId}/assets/{assetId}`: Update quantity held.
- `DELETE /api/v1/accounts/{accountId}/assets/{assetId}`: Remove asset from account.

### 3.8 Account Snapshots (Valuation Trending & Cash Flows)
- `POST /api/v1/accounts/{accountId}/snapshots`: Record point-in-time valuation (`value`, `snapshot_date`).
- `GET /api/v1/accounts/{accountId}/snapshots`: List snapshots ordered chronologically (`snapshot_date ASC, created_at ASC`), optional `start_date` and `end_date` filters.
- `GET /api/v1/accounts/{accountId}/snapshots/{snapshotId}`: Get specific snapshot record.
- `PUT /api/v1/accounts/{accountId}/snapshots/{snapshotId}`: Update snapshot valuation or date.
- `DELETE /api/v1/accounts/{accountId}/snapshots/{snapshotId}`: Delete snapshot record.
- `POST /api/v1/accounts/{accountId}/flows`: *(Premium subscriber only)* Record a snapshot cash flow (`amount` non-zero positive=in / negative=out, `flow_date`, optional `description`).
- `GET /api/v1/accounts/{accountId}/flows`: *(Premium subscriber only)* List snapshot cash flows ordered chronologically (`flow_date ASC, created_at ASC`), optional `start_date` and `end_date` filters.
- `GET /api/v1/accounts/{accountId}/flows/{flowId}`: *(Premium subscriber only)* Get specific snapshot cash flow record.
- `PUT /api/v1/accounts/{accountId}/flows/{flowId}`: *(Premium subscriber only)* Update snapshot cash flow amount, date, or description.
- `DELETE /api/v1/accounts/{accountId}/flows/{flowId}`: *(Premium subscriber only)* Delete snapshot cash flow record.

### 3.9 Perspectives & Aggregated Analytics
- `POST /api/v1/perspectives`: Create a new perspective viewing window (`name`, `description`, optional `account_ids`, optional `settings`).
- `GET /api/v1/perspectives`: List perspectives accessible by the authenticated user (owned and shared).
- `GET /api/v1/perspectives/{perspectiveId}`: Get perspective details and settings.
- `PUT /api/v1/perspectives/{perspectiveId}`: Update perspective name or description.
- `DELETE /api/v1/perspectives/{perspectiveId}`: Delete perspective (admin only).
- `GET /api/v1/perspectives/{perspectiveId}/settings`: Get perspective settings.
- `PUT /api/v1/perspectives/{perspectiveId}/settings`: Update calculation and display toggles (`show_financial_trend`, `show_categories`, `show_earmarks`, `calculate_average_daily_spend`, `track_ruined_date`, `custom_daily_spend`).
- `GET /api/v1/perspectives/{perspectiveId}/recurring-transactions`: List recurring transactions (bills and income) linked to a perspective.
- `POST /api/v1/perspectives/{perspectiveId}/recurring-transactions`: Link a recurring transaction to a perspective.
- `DELETE /api/v1/perspectives/{perspectiveId}/recurring-transactions/{recurringId}`: Unlink a recurring transaction from a perspective.
- `GET /api/v1/perspectives/{perspectiveId}/accounts`: List accounts linked to perspective.
- `POST /api/v1/perspectives/{perspectiveId}/accounts`: Link an account to perspective (`account_id`).
- `DELETE /api/v1/perspectives/{perspectiveId}/accounts/{accountId}`: Unlink an account from perspective.
- `GET /api/v1/perspectives/{perspectiveId}/access`: List user access grants on perspective.
- `GET /api/v1/perspectives/{perspectiveId}/access/{userId}`: View access grant for a specific user.
- `POST /api/v1/perspectives/{perspectiveId}/access`: Grant or update user access level (`read`, `edit`, `admin`).
- `DELETE /api/v1/perspectives/{perspectiveId}/access/{userId}`: Revoke access for a user.
- `GET /api/v1/perspectives/{perspectiveId}/view`: Retrieve comprehensive aggregated viewing window (total portfolio value, historical trend line, average daily spend, year-over-year return rate, and ruined date runway forecast).

### 3.10 System & Feature Flags
- `GET /api/v1/features`: Returns enabled backend feature flags (e.g., `{"features": ["read_only"]}` when `PW_READONLY=true`, otherwise `{"features": []}`).
  - When `PW_READONLY=true`, write operations (`POST`, `PUT`, `PATCH`, `DELETE`) return `503 Service Unavailable` (`READ_ONLY_MODE`) while retaining read (`GET`) routes, user login (`POST /api/v1/users/{username}/token`), and JWT refresh (`POST /api/v1/users/{username}/token/refresh`).
- `GET /api/v1/version`: Returns compile-time stamped binary provenance (`github_run`, `build_date`, `git_sha`) with `Cache-Control: no-store`.

### 3.11 Recurring Transactions & Reminders (`recurring_transactions`)
- Recurring transactions are strictly user-scoped (`recurring_transactions.user_id`) and represent both bills (`amount < 0`) and income (`amount > 0`) through a unified table and API.
- Supports optional short display `name` (`VARCHAR(19)`, strictly under 20 characters, e.g., `"Electric"` or `"Paycheck"` while `entity` holds `"Electric Utility"` or `"Employer Payroll"`), non-zero `amount` (`CHECK (amount <> 0)`), `frequency` (`weekly`, `bi-monthly`, `monthly`, `yearly`), `interval` (`>= 1`, default `1`, e.g., `frequency="monthly"` + `interval=6` for every 6 months), optional structured `schedule` rules validated against `frequency` (`weekday`, `first_fifteenth`, `fifteenth_last`, `day_of_period`, `nth_weekday`, `month_day`), `last_date_applied`, `reminder` alert flag, optional `notify_days` (`INTEGER NULL`, `1..90` days before `next_due_date`; requires `reminder=true`, rejected with `400 Bad Request` if `<= 0`, `> 90`, or paired with `reminder=false`; defaults to `weekly=2`, `bi-monthly=3`, `monthly=7`, `yearly=30` when `null`), `earmark` boolean flag (bills `amount < 0` only; defaults to `false`; rejected with `400 Bad Request` on income `amount > 0`), optional `account_id` (`checking`, `savings`, `credit card`), and optional `category_id` (requires `account_id`).
- Deleting a linked category sets `recurring_transactions.category_id = NULL`; deleting a linked account sets both `recurring_transactions.account_id = NULL` and `recurring_transactions.category_id = NULL` while preserving the recurring transaction.
- `POST /api/v1/recurring-transactions`: Create a recurring transaction.
- `GET /api/v1/recurring-transactions`: List recurring transactions owned by the authenticated user with computed `next_due_date`, `due_status`, and `days_until_due`.
- `GET /api/v1/recurring-transactions/reminders`: List `reminder=true` recurring transactions whose computed `due_status` is `upcoming` or `overdue`.
- `GET /api/v1/recurring-transactions/{recurringId}`: Get recurring transaction details.
- `PUT /api/v1/recurring-transactions/{recurringId}`: Update a recurring transaction.
- `DELETE /api/v1/recurring-transactions/{recurringId}`: Delete a recurring transaction.
- `POST /api/v1/recurring-transactions/{recurringId}/apply`: Atomically creates a transaction record in the target checking/savings/credit card account, creates the paired destination addition record (`transfer_record` for checking/savings/credit card) or money-in cash flow (`transfer_snapshot_flow` for snapshot accounts, premium subscribers only) when `transfer_account_id` is set, and updates `recurring_transactions.last_date_applied`.

### 3.12 Mobile Widget (`/api/v1/mobile/*`)
- Requires `X-Mobile-Identifier` header bound via SHA-256 (`device_hash` claim) on a 6-month JWT carrying `limitation: "mobile"`. Mobile-limited JWTs are rejected (`403 TOKEN_SCOPE_LIMITED`) on standard `/api/v1/*` routes, and password changes or account recovery automatically revoke active mobile tokens.
- `POST /api/v1/mobile/token`: Exchange a standard user Bearer JWT and `X-Mobile-Identifier` header for a 6-month device-bound mobile widget token.
- `GET /api/v1/mobile/accounts`: Return editable transactional accounts (`checking`, `savings`, `credit card`; `id`, `name`, `type` only, without balances or history) and categories.
- `POST /api/v1/mobile/accounts/{accountId}/records`: Add a minimal transaction record (`value`, `date_sent`, `entity`, optional `category_id`) on an editable `checking`, `savings`, or `credit card` account, returning only `{ id, account_id, created_at }`.

### 3.13 Budgets (`/api/v1/budgets/*`)
- Available to both Basic and Premium users (pinning a budget in `pinned_balances` with `kind: "budget"` requires Premium).
- Tracks daily discretionary spending from `budget.start_date` through today using `checking_records.date_sent` across linked `checking`, `savings`, and `credit card` accounts:
  - **Symmetric Variable Bill Variance**: Records linked via `recurring_transaction_id` to a budgeted bill contribute `bill.amount - record.value` (overages add spend; underages grant credit). Records linked to a budgeted income contribute `0`.
  - **Unlinked Refunds/Credits**: Unlinked positive records not matched as transfers offset discretionary spend on `date_sent`.
  - **Internal Transfer Exclusion**: 1-to-1 pair matching excludes matching `-X` / `+X` records across two distinct budgeted accounts within `±5` days on `date_sent` (preventing checking-to-credit-card double counting), alongside manual/transfer `exclude_from_budget = true` flags.
- `POST /api/v1/budgets`: Create a budget (rejects auto mode with `400 BUDGET_EXCEEDS_INCOME` if linked `daily_bills >= daily_income`; explicit `custom_daily_spend > 0` allowed even with zero income).
- `GET /api/v1/budgets`: List user-owned budgets with computed daily income, bills, spend limit, and linked IDs.
- `GET /api/v1/budgets/{budgetId}`: Get budget metadata and computed daily limits.
- `PUT /api/v1/budgets/{budgetId}`: Update budget name, description, and optional `custom_daily_spend` (records a `budget_history` segment on limit change).
- `DELETE /api/v1/budgets/{budgetId}`: Hard-delete a budget and cascade its links and history.
- `GET /api/v1/budgets/{budgetId}/view`: Retrieve full budget analytics (`daily_points`, `history`, `total_variance`, `total_net_savings`, daily & cumulative pass/fail day counts). Accepts optional `?as_of_date=YYYY-MM-DD` to align the inclusive end date with the client's local calendar date (defaults to UTC today).
- `POST /api/v1/budgets/{budgetId}/accounts`: Link a `checking`, `savings`, or `credit card` account to a budget.
- `DELETE /api/v1/budgets/{budgetId}/accounts/{accountId}`: Unlink an account from a budget.
- `POST /api/v1/budgets/{budgetId}/recurring-transactions`: Link a recurring bill or income to a budget (accepts optional `custom_daily_spend` fallback).
- `DELETE /api/v1/budgets/{budgetId}/recurring-transactions/{recurringId}`: Unlink a recurring bill or income (accepts optional `?custom_daily_spend=` fallback).



