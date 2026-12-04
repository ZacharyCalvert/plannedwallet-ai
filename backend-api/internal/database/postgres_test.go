package database

import (
	"strings"
	"testing"
)

func TestInitSQLEmbedded_Tables(t *testing.T) {
	if initSQL == "" {
		t.Fatal("expected embedded initSQL to be non-empty")
	}

	expectedTables := []string{
		"users", "accounts", "account_access", "categories", "reconcile_reports", "checking_records",
		"assets", "asset_values", "asset_stores", "asset_store_records",
		"account_assets", "account_snapshots", "account_snapshot_flows", "captchas", "subscriptions", "user_settings",
		"perspectives", "perspective_settings", "perspective_accounts", "perspective_recurring_transactions", "perspective_access", "recurring_transactions",
	}
	for _, table := range expectedTables {
		if !strings.Contains(initSQL, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Errorf("expected initSQL to contain CREATE TABLE IF NOT EXISTS for %s", table)
		}
	}
}

func TestInitSQLEmbedded_Subscriptions(t *testing.T) {
	expectedSubSnippets := []string{
		"CREATE TABLE IF NOT EXISTS subscriptions",
		"user_id UUID NOT NULL REFERENCES users(id)",
		"paid_date DATE NOT NULL",
		"subscriber_ends DATE NOT NULL",
		"idx_subscriptions_user_id",
		"idx_subscriptions_user_ends",
	}
	for _, snippet := range expectedSubSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_Constraints(t *testing.T) {
	expectedConstraints := []string{
		"uq_asset_stores_account_asset_label UNIQUE (account_id, asset_id, label)",
		"uq_asset_stores_account_asset_lower_label ON asset_stores (account_id, asset_id, LOWER(label))",
		"uq_asset_store_records_store_date UNIQUE (asset_store_id, record_date)",
		"uq_account_snapshots_account_date UNIQUE (account_id, snapshot_date)",
		"uq_account_assets_account_asset_date UNIQUE (account_id, asset_id, asset_date)",
		"uq_assets_user_label UNIQUE NULLS NOT DISTINCT (user_id, label)",
		"uq_assets_user_lower_label ON assets (user_id, LOWER(label)) NULLS NOT DISTINCT",
		"uq_asset_values_asset_date UNIQUE (asset_id, value_date)",
		"uq_perspective_settings_perspective UNIQUE (perspective_id)",
		"uq_perspective_accounts_perspective_account UNIQUE (perspective_id, account_id)",
		"uq_perspective_recurring_tx UNIQUE (perspective_id, recurring_transaction_id)",
		"ALTER TABLE perspective_settings ADD COLUMN IF NOT EXISTS show_categories",
		"ALTER TABLE perspective_settings ADD COLUMN IF NOT EXISTS show_earmarks",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS token_version INTEGER NOT NULL DEFAULT 1",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS last_totp_step BIGINT NOT NULL DEFAULT 0",
		"ALTER TABLE perspective_settings DROP COLUMN IF EXISTS calculate_average_return_yoy",
		"uq_perspective_access_perspective_user UNIQUE (perspective_id, user_id)",
		"uq_categories_user_name UNIQUE NULLS NOT DISTINCT (user_id, name)",
		"uq_categories_user_lower_name ON categories (user_id, LOWER(name)) NULLS NOT DISTINCT",
		"uq_user_settings_user UNIQUE (user_id)",
	}
	for _, c := range expectedConstraints {
		if !strings.Contains(initSQL, c) {
			t.Errorf("expected initSQL to contain constraint: %s", c)
		}
	}
}

func TestInitSQLEmbedded_Categories(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS categories",
		"idx_categories_user_id",
		"idx_checking_records_category_id",
		"category_id UUID REFERENCES categories(id) ON DELETE SET NULL",
		"'Housing'",
		"'Transportation'",
		"'Groceries'",
		"'Utilities'",
		"'Healthcare'",
		"'Insurance'",
		"'Debt'",
		"'Income'",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_ReconcileReports(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS reconcile_reports",
		"report_date DATE NOT NULL",
		"starting_balance DOUBLE PRECISION NOT NULL",
		"ending_balance DOUBLE PRECISION NOT NULL",
		"idx_reconcile_reports_account_date",
		"reconcile_report_id UUID REFERENCES reconcile_reports(id) ON DELETE SET NULL",
		"idx_checking_records_reconcile_report_id",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_RecurringTransactions(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS recurring_transactions",
		"user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"account_id UUID REFERENCES accounts(id) ON DELETE SET NULL",
		"category_id UUID REFERENCES categories(id) ON DELETE SET NULL",
		"amount DOUBLE PRECISION NOT NULL CHECK (amount <> 0)",
		"last_date_applied DATE",
		"frequency VARCHAR(20) NOT NULL CONSTRAINT chk_recurring_frequency CHECK (frequency IN ('weekly', 'bi-monthly', 'monthly', 'yearly'))",
		"interval INTEGER NOT NULL DEFAULT 1 CHECK (interval >= 1)",
		"schedule JSONB",
		"name VARCHAR(19) NOT NULL DEFAULT '' CHECK (char_length(name) < 20)",
		"entity VARCHAR(255) NOT NULL",
		"reminder BOOLEAN NOT NULL DEFAULT FALSE",
		"notify_days INTEGER",
		"ADD CONSTRAINT chk_recurring_notify_days CHECK (notify_days IS NULL OR (notify_days >= 1 AND notify_days <= 90))",
		"ADD CONSTRAINT chk_recurring_reminder_notify_days CHECK (reminder OR notify_days IS NULL)",
		"earmark BOOLEAN NOT NULL DEFAULT FALSE",
		"ADD CONSTRAINT chk_recurring_earmark_bill_only CHECK (NOT earmark OR amount < 0)",
		"transfer_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL",
		"idx_recurring_transactions_transfer_account_id",
		"ADD CONSTRAINT chk_recurring_transfer_bill_only CHECK (transfer_account_id IS NULL OR amount < 0)",
		"ADD CONSTRAINT chk_recurring_transfer_distinct_accounts CHECK (transfer_account_id IS NULL OR transfer_account_id <> account_id)",
		"idx_recurring_transactions_user_id",
		"idx_recurring_transactions_account_id",
		"idx_recurring_transactions_category_id",
		"DROP INDEX IF EXISTS idx_bills_category_id",
		"DROP INDEX IF EXISTS idx_bills_account_id",
		"DROP INDEX IF EXISTS idx_bills_user_id",
		"DROP TABLE IF EXISTS bills CASCADE",
		"DROP INDEX IF EXISTS idx_incomes_category_id",
		"DROP INDEX IF EXISTS idx_incomes_account_id",
		"DROP INDEX IF EXISTS idx_incomes_user_id",
		"DROP TABLE IF EXISTS incomes CASCADE",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_UserDeleteCascades(t *testing.T) {
	expected := []string{
		"admin_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"user_id UUID REFERENCES users(id) ON DELETE CASCADE",
	}
	for _, snippet := range expected {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain cascade snippet %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_PolicyAgreements(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS policy_agreements",
		"user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"terms_sha256 VARCHAR(64) NOT NULL",
		"privacy_sha256 VARCHAR(64) NOT NULL",
		"terms_approved BOOLEAN NOT NULL",
		"privacy_approved BOOLEAN NOT NULL",
		"us_adult_consumer_confirmed BOOLEAN NOT NULL",
		"active BOOLEAN NOT NULL DEFAULT TRUE",
		"client_ip VARCHAR(64) NOT NULL",
		"agreed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()",
		"idx_policy_agreements_user_active",
		"idx_policy_agreements_user_agreed_at",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_UserRecoveryKeys(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS user_recovery_keys",
		"user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"key_hash VARCHAR(255) NOT NULL",
		"key_hint VARCHAR(32) NOT NULL DEFAULT ''",
		"active BOOLEAN NOT NULL DEFAULT TRUE",
		"created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()",
		"used_at TIMESTAMPTZ",
		"used_ip VARCHAR(64) NOT NULL DEFAULT ''",
		"idx_user_recovery_keys_user_active",
		"idx_user_recovery_keys_user_created",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_MobileTokens(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS mobile_tokens",
		"user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE",
		"device_hash VARCHAR(64) NOT NULL",
		"expires_at TIMESTAMPTZ NOT NULL",
		"revoked_at TIMESTAMPTZ",
		"idx_mobile_tokens_user_id",
		"idx_mobile_tokens_user_active",
		"idx_mobile_tokens_expires_at",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_AccountSnapshotFlows(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS account_snapshot_flows",
		"account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE",
		"amount DOUBLE PRECISION NOT NULL CHECK (amount <> 0)",
		"flow_date DATE NOT NULL",
		"description VARCHAR(255) NOT NULL DEFAULT ''",
		"idx_account_snapshot_flows_account_date",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_AlterColumnsBeforeIndexes(t *testing.T) {
	pairs := []struct {
		alter string
		index string
	}{
		{
			alter: "ALTER TABLE checking_records ADD COLUMN IF NOT EXISTS category_id",
			index: "CREATE INDEX IF NOT EXISTS idx_checking_records_category_id",
		},
		{
			alter: "ALTER TABLE checking_records ADD COLUMN IF NOT EXISTS reconcile_report_id",
			index: "CREATE INDEX IF NOT EXISTS idx_checking_records_reconcile_report_id",
		},
		{
			alter: "ALTER TABLE recurring_transactions ADD COLUMN IF NOT EXISTS transfer_account_id",
			index: "CREATE INDEX IF NOT EXISTS idx_recurring_transactions_transfer_account_id",
		},
	}
	for _, pair := range pairs {
		alterIdx := strings.Index(initSQL, pair.alter)
		indexIdx := strings.Index(initSQL, pair.index)
		if alterIdx == -1 || indexIdx == -1 || alterIdx > indexIdx {
			t.Errorf("expected %q (%d) before %q (%d) for idempotent upgrades on existing databases", pair.alter, alterIdx, pair.index, indexIdx)
		}
	}
}

func TestInitSQLEmbedded_AccountAlertColumns(t *testing.T) {
	expectedSnippets := []string{
		"alert_on DATE",
		"alert_day SMALLINT",
		"chk_accounts_alert_day",
		"ALTER TABLE accounts ADD COLUMN IF NOT EXISTS alert_on DATE",
		"ALTER TABLE accounts ADD COLUMN IF NOT EXISTS alert_day SMALLINT",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_Budgets(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS budgets",
		"budget_type VARCHAR(20) NOT NULL DEFAULT 'spend' CHECK (budget_type IN ('spend', 'ledger'))",
		"daily_spend_limit DOUBLE PRECISION NOT NULL CHECK (daily_spend_limit > 0)",
		"ALTER TABLE budgets ADD COLUMN IF NOT EXISTS start_date DATE",
		"CREATE TABLE IF NOT EXISTS budget_accounts",
		"CREATE TABLE IF NOT EXISTS budget_excluded_categories",
		"CREATE TABLE IF NOT EXISTS budget_ledger_entries",
		"idx_budgets_user_id",
		"idx_budget_accounts_account_id",
		"idx_budget_excluded_categories_category_id",
		"idx_budget_ledger_entries_budget_date",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}

func TestInitSQLEmbedded_Loans(t *testing.T) {
	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS account_loan_details",
		"original_principal DOUBLE PRECISION NOT NULL CHECK (original_principal > 0)",
		"tracking_start_date DATE",
		"tracking_start_principal DOUBLE PRECISION CHECK (tracking_start_principal IS NULL OR tracking_start_principal >= 0)",
		"last_paid_date DATE",
		"chk_loan_tracking_baseline_pair",
		"CREATE TABLE IF NOT EXISTS account_loan_records",
		"payment_amount DOUBLE PRECISION NOT NULL CHECK (payment_amount >= 0)",
		"principal_remaining DOUBLE PRECISION NOT NULL CHECK (principal_remaining >= 0)",
		"idx_account_loan_records_account_date",
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(initSQL, snippet) {
			t.Errorf("expected initSQL to contain %q", snippet)
		}
	}
}
