CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    totp_secret VARCHAR(64) NOT NULL DEFAULT '',
    token_version INTEGER NOT NULL DEFAULT 1,
    last_totp_step BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS token_version INTEGER NOT NULL DEFAULT 1;
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_totp_step BIGINT NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_lower_email ON users (LOWER(email));

CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY,
    admin_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL,
    description VARCHAR(255) NOT NULL,
    alert_on DATE,
    alert_day SMALLINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE accounts ADD COLUMN IF NOT EXISTS alert_on DATE;
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS alert_day SMALLINT;
ALTER TABLE accounts DROP CONSTRAINT IF EXISTS chk_accounts_alert_day;
ALTER TABLE accounts ADD CONSTRAINT chk_accounts_alert_day CHECK (alert_day IS NULL OR (alert_day >= 1 AND alert_day <= 31));

CREATE TABLE IF NOT EXISTS account_access (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    access_level VARCHAR(20) NOT NULL CHECK (access_level IN ('read', 'edit', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_account_access_account_user UNIQUE (account_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_account_access_user_id ON account_access(user_id);
CREATE INDEX IF NOT EXISTS idx_account_access_account_id ON account_access(account_id);

CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_categories_user_name UNIQUE NULLS NOT DISTINCT (user_id, name)
);

CREATE INDEX IF NOT EXISTS idx_categories_user_id ON categories(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_categories_user_lower_name ON categories (user_id, LOWER(name)) NULLS NOT DISTINCT;

INSERT INTO categories (id, user_id, name) VALUES
    ('00000000-0000-4000-8000-000000000001', NULL, 'Housing'),
    ('00000000-0000-4000-8000-000000000002', NULL, 'Transportation'),
    ('00000000-0000-4000-8000-000000000003', NULL, 'Groceries'),
    ('00000000-0000-4000-8000-000000000004', NULL, 'Utilities'),
    ('00000000-0000-4000-8000-000000000005', NULL, 'Healthcare'),
    ('00000000-0000-4000-8000-000000000006', NULL, 'Insurance'),
    ('00000000-0000-4000-8000-000000000007', NULL, 'Debt'),
    ('00000000-0000-4000-8000-000000000008', NULL, 'Income')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS reconcile_reports (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL DEFAULT '',
    report_date DATE NOT NULL,
    starting_balance DOUBLE PRECISION NOT NULL,
    ending_balance DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reconcile_reports_account_date ON reconcile_reports(account_id, report_date DESC);

CREATE TABLE IF NOT EXISTS checking_records (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    reconcile_report_id UUID REFERENCES reconcile_reports(id) ON DELETE SET NULL,
    value DOUBLE PRECISION NOT NULL,
    date_sent DATE NOT NULL,
    date_cleared DATE,
    entity VARCHAR(255) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE checking_records ADD COLUMN IF NOT EXISTS category_id UUID REFERENCES categories(id) ON DELETE SET NULL;
ALTER TABLE checking_records ADD COLUMN IF NOT EXISTS reconcile_report_id UUID REFERENCES reconcile_reports(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_checking_records_account_datesent ON checking_records(account_id, date_sent DESC);
CREATE INDEX IF NOT EXISTS idx_checking_records_category_id ON checking_records(category_id);
CREATE INDEX IF NOT EXISTS idx_checking_records_reconcile_report_id ON checking_records(reconcile_report_id);

CREATE TABLE IF NOT EXISTS assets (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    label VARCHAR(100) NOT NULL,
    description VARCHAR(200) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_assets_user_label UNIQUE NULLS NOT DISTINCT (user_id, label)
);

CREATE INDEX IF NOT EXISTS idx_assets_user_id ON assets(user_id);
CREATE INDEX IF NOT EXISTS idx_assets_label ON assets(label);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assets_user_lower_label ON assets (user_id, LOWER(label)) NULLS NOT DISTINCT;

CREATE TABLE IF NOT EXISTS asset_values (
    id UUID PRIMARY KEY,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    value DOUBLE PRECISION NOT NULL,
    value_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_values_asset_date UNIQUE (asset_id, value_date)
);

CREATE INDEX IF NOT EXISTS idx_asset_values_asset_date ON asset_values(asset_id, value_date DESC);

CREATE TABLE IF NOT EXISTS asset_stores (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    label VARCHAR(100) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_stores_account_asset_label UNIQUE (account_id, asset_id, label)
);

CREATE INDEX IF NOT EXISTS idx_asset_stores_account_id ON asset_stores(account_id);
CREATE INDEX IF NOT EXISTS idx_asset_stores_asset_id ON asset_stores(asset_id);
ALTER TABLE asset_stores DROP CONSTRAINT IF EXISTS uq_asset_stores_account_label;
DROP INDEX IF EXISTS uq_asset_stores_account_lower_label;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'uq_asset_stores_account_asset_label'
    ) THEN
        ALTER TABLE asset_stores ADD CONSTRAINT uq_asset_stores_account_asset_label UNIQUE (account_id, asset_id, label);
    END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_stores_account_asset_lower_label ON asset_stores (account_id, asset_id, LOWER(label));

CREATE TABLE IF NOT EXISTS asset_store_records (
    id UUID PRIMARY KEY,
    asset_store_id UUID NOT NULL REFERENCES asset_stores(id) ON DELETE CASCADE,
    quantity DOUBLE PRECISION NOT NULL CHECK (quantity > 0),
    record_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_store_records_store_date UNIQUE (asset_store_id, record_date)
);

CREATE INDEX IF NOT EXISTS idx_asset_store_records_store_id ON asset_store_records(asset_store_id);
CREATE INDEX IF NOT EXISTS idx_asset_store_records_store_date ON asset_store_records(asset_store_id, record_date DESC);

CREATE TABLE IF NOT EXISTS account_assets (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    quantity DOUBLE PRECISION NOT NULL CHECK (quantity > 0),
    asset_date DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_account_assets_account_asset_date UNIQUE (account_id, asset_id, asset_date)
);

CREATE INDEX IF NOT EXISTS idx_account_assets_account_id ON account_assets(account_id);
CREATE INDEX IF NOT EXISTS idx_account_assets_asset_id ON account_assets(asset_id);
CREATE INDEX IF NOT EXISTS idx_account_assets_account_date ON account_assets(account_id, asset_date DESC);

CREATE TABLE IF NOT EXISTS account_snapshots (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    value DOUBLE PRECISION NOT NULL,
    snapshot_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_account_snapshots_account_date UNIQUE (account_id, snapshot_date)
);

CREATE INDEX IF NOT EXISTS idx_account_snapshots_account_date ON account_snapshots(account_id, snapshot_date ASC);

CREATE TABLE IF NOT EXISTS account_snapshot_flows (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount DOUBLE PRECISION NOT NULL CHECK (amount <> 0),
    flow_date DATE NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_account_snapshot_flows_account_date ON account_snapshot_flows(account_id, flow_date ASC, created_at ASC);

CREATE TABLE IF NOT EXISTS captchas (
    id VARCHAR(64) PRIMARY KEY,
    digits BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_captchas_created_at ON captchas(created_at);

CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    paid_date DATE NOT NULL,
    subscriber_ends DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_ends ON subscriptions(user_id, subscriber_ends DESC);

CREATE TABLE IF NOT EXISTS policy_agreements (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    terms_sha256 VARCHAR(64) NOT NULL,
    privacy_sha256 VARCHAR(64) NOT NULL DEFAULT '',
    terms_approved BOOLEAN NOT NULL DEFAULT FALSE,
    privacy_approved BOOLEAN NOT NULL DEFAULT FALSE,
    us_adult_consumer_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    client_ip VARCHAR(64) NOT NULL,
    agreed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE policy_agreements ADD COLUMN IF NOT EXISTS privacy_sha256 VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE policy_agreements ADD COLUMN IF NOT EXISTS us_adult_consumer_confirmed BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE policy_agreements DROP COLUMN IF EXISTS us_customer;

CREATE INDEX IF NOT EXISTS idx_policy_agreements_user_active ON policy_agreements(user_id, active);
CREATE INDEX IF NOT EXISTS idx_policy_agreements_user_agreed_at ON policy_agreements(user_id, agreed_at DESC);

CREATE TABLE IF NOT EXISTS user_recovery_keys (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_hash VARCHAR(255) NOT NULL,
    key_hint VARCHAR(32) NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    used_at TIMESTAMPTZ,
    used_ip VARCHAR(64) NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_user_recovery_keys_user_active ON user_recovery_keys(user_id, active);
CREATE INDEX IF NOT EXISTS idx_user_recovery_keys_user_created ON user_recovery_keys(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS perspectives (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_perspectives_user_id ON perspectives(user_id);

CREATE TABLE IF NOT EXISTS perspective_settings (
    id UUID PRIMARY KEY,
    perspective_id UUID NOT NULL REFERENCES perspectives(id) ON DELETE CASCADE,
    show_financial_trend BOOLEAN NOT NULL DEFAULT TRUE,
    show_categories BOOLEAN NOT NULL DEFAULT FALSE,
    show_earmarks BOOLEAN NOT NULL DEFAULT FALSE,
    calculate_average_daily_spend BOOLEAN NOT NULL DEFAULT FALSE,
    track_ruined_date BOOLEAN NOT NULL DEFAULT FALSE,
    custom_daily_spend DOUBLE PRECISION,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_perspective_settings_perspective UNIQUE (perspective_id)
);

ALTER TABLE perspective_settings ADD COLUMN IF NOT EXISTS show_categories BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE perspective_settings ADD COLUMN IF NOT EXISTS show_earmarks BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE perspective_settings DROP COLUMN IF EXISTS calculate_average_return_yoy;

CREATE INDEX IF NOT EXISTS idx_perspective_settings_perspective_id ON perspective_settings(perspective_id);

CREATE TABLE IF NOT EXISTS perspective_accounts (
    id UUID PRIMARY KEY,
    perspective_id UUID NOT NULL REFERENCES perspectives(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_perspective_accounts_perspective_account UNIQUE (perspective_id, account_id)
);

CREATE INDEX IF NOT EXISTS idx_perspective_accounts_perspective_id ON perspective_accounts(perspective_id);
CREATE INDEX IF NOT EXISTS idx_perspective_accounts_account_id ON perspective_accounts(account_id);

CREATE TABLE IF NOT EXISTS perspective_access (
    id UUID PRIMARY KEY,
    perspective_id UUID NOT NULL REFERENCES perspectives(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    access_level VARCHAR(20) NOT NULL CHECK (access_level IN ('read', 'edit', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_perspective_access_perspective_user UNIQUE (perspective_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_perspective_access_perspective_id ON perspective_access(perspective_id);
CREATE INDEX IF NOT EXISTS idx_perspective_access_user_id ON perspective_access(user_id);

CREATE TABLE IF NOT EXISTS recurring_transactions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Primary/source transactional account (checking, savings, or credit card) where
    -- the recurring transaction is applied (receives the signed `amount`: deduction for bills, addition for income).
    account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    -- Optional destination account for recurring transfer bills (amount < 0 only, must differ from account_id).
    -- When applied, atomically credits +ABS(amount) as a checking_records addition (for checking/savings/credit card)
    -- or as an account_snapshot_flows money-in entry (for snapshot and asset accounts, premium subscribers only).
    transfer_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    amount DOUBLE PRECISION NOT NULL CHECK (amount <> 0),
    last_date_applied DATE,
    frequency VARCHAR(20) NOT NULL CONSTRAINT chk_recurring_frequency CHECK (frequency IN ('weekly', 'bi-monthly', 'monthly', 'yearly')),
    interval INTEGER NOT NULL DEFAULT 1 CHECK (interval >= 1),
    schedule JSONB,
    name VARCHAR(19) NOT NULL DEFAULT '' CHECK (char_length(name) < 20),
    entity VARCHAR(255) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    reminder BOOLEAN NOT NULL DEFAULT FALSE,
    notify_days INTEGER,
    earmark BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE recurring_transactions ADD COLUMN IF NOT EXISTS transfer_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL;
ALTER TABLE recurring_transactions ADD COLUMN IF NOT EXISTS notify_days INTEGER;
ALTER TABLE recurring_transactions ADD COLUMN IF NOT EXISTS earmark BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_recurring_transactions_user_id ON recurring_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_account_id ON recurring_transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_transfer_account_id ON recurring_transactions(transfer_account_id);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_category_id ON recurring_transactions(category_id);
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS recurring_transactions_frequency_check;
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_frequency;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_frequency CHECK (frequency IN ('weekly', 'bi-monthly', 'monthly', 'yearly'));
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_notify_days;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_notify_days CHECK (notify_days IS NULL OR (notify_days >= 1 AND notify_days <= 90));
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_reminder_notify_days;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_reminder_notify_days CHECK (reminder OR notify_days IS NULL);
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_earmark_bill_only;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_earmark_bill_only CHECK (NOT earmark OR amount < 0);
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_transfer_bill_only;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_transfer_bill_only CHECK (transfer_account_id IS NULL OR amount < 0);
ALTER TABLE recurring_transactions DROP CONSTRAINT IF EXISTS chk_recurring_transfer_distinct_accounts;
ALTER TABLE recurring_transactions ADD CONSTRAINT chk_recurring_transfer_distinct_accounts CHECK (transfer_account_id IS NULL OR transfer_account_id <> account_id);

CREATE TABLE IF NOT EXISTS perspective_recurring_transactions (
    id UUID PRIMARY KEY,
    perspective_id UUID NOT NULL REFERENCES perspectives(id) ON DELETE CASCADE,
    recurring_transaction_id UUID NOT NULL REFERENCES recurring_transactions(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_perspective_recurring_tx UNIQUE (perspective_id, recurring_transaction_id)
);

CREATE INDEX IF NOT EXISTS idx_perspective_recurring_tx_perspective_id ON perspective_recurring_transactions(perspective_id);
CREATE INDEX IF NOT EXISTS idx_perspective_recurring_tx_recurring_id ON perspective_recurring_transactions(recurring_transaction_id);

DROP INDEX IF EXISTS idx_bills_category_id;
DROP INDEX IF EXISTS idx_bills_account_id;
DROP INDEX IF EXISTS idx_bills_user_id;
DROP TABLE IF EXISTS bills CASCADE;
DROP INDEX IF EXISTS idx_incomes_category_id;
DROP INDEX IF EXISTS idx_incomes_account_id;
DROP INDEX IF EXISTS idx_incomes_user_id;
DROP TABLE IF EXISTS incomes CASCADE;

CREATE TABLE IF NOT EXISTS user_settings (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    settings JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_settings_user UNIQUE (user_id)
);

CREATE INDEX IF NOT EXISTS idx_user_settings_user_id ON user_settings(user_id);

CREATE TABLE IF NOT EXISTS mobile_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_hash VARCHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_mobile_tokens_user_id ON mobile_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_mobile_tokens_user_active ON mobile_tokens(user_id) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mobile_tokens_expires_at ON mobile_tokens(expires_at);

CREATE TABLE IF NOT EXISTS budgets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    budget_type VARCHAR(20) NOT NULL DEFAULT 'spend' CHECK (budget_type IN ('spend', 'ledger')),
    daily_spend_limit DOUBLE PRECISION NOT NULL CHECK (daily_spend_limit > 0),
    start_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE budgets ADD COLUMN IF NOT EXISTS start_date DATE;

CREATE INDEX IF NOT EXISTS idx_budgets_user_id ON budgets(user_id);

CREATE TABLE IF NOT EXISTS budget_accounts (
    budget_id UUID NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (budget_id, account_id)
);

CREATE INDEX IF NOT EXISTS idx_budget_accounts_account_id ON budget_accounts(account_id);

CREATE TABLE IF NOT EXISTS budget_excluded_categories (
    budget_id UUID NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (budget_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_budget_excluded_categories_category_id ON budget_excluded_categories(category_id);

CREATE TABLE IF NOT EXISTS budget_ledger_entries (
    id UUID PRIMARY KEY,
    budget_id UUID NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    source_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    amount DOUBLE PRECISION NOT NULL CHECK (amount <> 0),
    entry_date DATE NOT NULL,
    entity VARCHAR(255) NOT NULL DEFAULT '',
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_budget_ledger_entries_budget_date ON budget_ledger_entries(budget_id, entry_date DESC, created_at DESC);

CREATE TABLE IF NOT EXISTS account_loan_details (
    account_id UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    start_date DATE NOT NULL,
    original_principal DOUBLE PRECISION NOT NULL CHECK (original_principal > 0),
    tracking_start_date DATE,
    tracking_start_principal DOUBLE PRECISION CHECK (tracking_start_principal IS NULL OR tracking_start_principal >= 0),
    last_paid_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_loan_tracking_baseline_pair CHECK (
        (tracking_start_date IS NULL AND tracking_start_principal IS NULL)
        OR (tracking_start_date IS NOT NULL AND tracking_start_principal IS NOT NULL)
    )
);

CREATE TABLE IF NOT EXISTS account_loan_records (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    payment_date DATE NOT NULL,
    payment_amount DOUBLE PRECISION NOT NULL CHECK (payment_amount >= 0),
    principal_remaining DOUBLE PRECISION NOT NULL CHECK (principal_remaining >= 0),
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_account_loan_records_account_date ON account_loan_records(account_id, payment_date ASC, created_at ASC);





