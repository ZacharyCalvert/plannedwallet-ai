package repository

import (
	"context"
	"errors"
	"time"

	"github.com/plannedwallet/internal/models"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource conflict")
)

// HealthRepository verifies storage connectivity.
type HealthRepository interface {
	Ping(ctx context.Context) error
}

// UserRepository manages user identity, credentials, and lifecycle.
type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	DeleteUser(ctx context.Context, id string) error
	UpdateUserPassword(ctx context.Context, userID, newPasswordHash string) error
	ConsumeTOTPStep(ctx context.Context, userID string, step int64) error
}

// AccountRepository manages financial accounts and multi-user access grants.
type AccountRepository interface {
	CreateAccount(ctx context.Context, account *models.Account) error
	GetAccountByID(ctx context.Context, id string) (*models.Account, error)
	ListAccountsByUserID(ctx context.Context, userID string) ([]*models.Account, error)
	UpdateAccount(ctx context.Context, accountID, name, description string, updatedAt time.Time) (*models.Account, error)
	UpdateAccountAlert(ctx context.Context, accountID string, alertOn *string, alertDay *int, updatedAt time.Time) (*models.Account, error)
	DeleteAccount(ctx context.Context, accountID, adminID string) error
	GrantAccountAccess(ctx context.Context, access *models.AccountAccess) error
	GetAccountAccess(ctx context.Context, accountID, userID string) (*models.AccountAccess, error)
	ListAccountAccess(ctx context.Context, accountID string) ([]*models.AccountAccess, error)
	RevokeAccountAccess(ctx context.Context, accountID, userID string) error
}

// CheckingRepository manages ledger transaction records for checking/savings/credit card accounts.
type CheckingRepository interface {
	CreateCheckingRecord(ctx context.Context, record *models.CheckingRecord) error
	CreateCheckingRecordsBulk(ctx context.Context, records []*models.CheckingRecord) error
	GetCheckingRecordByID(ctx context.Context, accountID, recordID string) (*models.CheckingRecord, error)
	ListCheckingRecords(ctx context.Context, accountID string, cleared *bool, startDate, endDate *string) ([]*models.CheckingRecord, error)
	UpdateCheckingRecord(ctx context.Context, record *models.CheckingRecord) error
	DeleteCheckingRecord(ctx context.Context, accountID, recordID string) error
}

// ReconcileRepository manages statement reconciliation reports.
type ReconcileRepository interface {
	CreateReconcileReport(ctx context.Context, report *models.ReconcileReport, recordIDs []string) error
	GetReconcileReportByID(ctx context.Context, accountID, reportID string) (*models.ReconcileReport, []*models.CheckingRecord, error)
	ListReconcileReports(ctx context.Context, accountID string) ([]*models.ReconcileReport, map[string][]*models.CheckingRecord, error)
	DeleteReconcileReport(ctx context.Context, accountID, reportID string) error
}

// CategoryRepository manages transaction categories.
type CategoryRepository interface {
	CreateCategory(ctx context.Context, category *models.Category) error
	GetCategoryByID(ctx context.Context, id string) (*models.Category, error)
	ListCategoriesForUser(ctx context.Context, userID string) ([]*models.Category, error)
	DeleteCategory(ctx context.Context, id string) error
}

// AssetRepository manages asset classes, unit valuations, and direct account holdings.
type AssetRepository interface {
	CreateAsset(ctx context.Context, asset *models.Asset) error
	GetAssetByID(ctx context.Context, id string) (*models.Asset, error)
	ListAssets(ctx context.Context, userID, label *string) ([]*models.Asset, error)
	UpdateAsset(ctx context.Context, asset *models.Asset) error
	DeleteAsset(ctx context.Context, id string) error
	CreateAssetValue(ctx context.Context, av *models.AssetValue) error
	GetAssetValueByID(ctx context.Context, assetID, valueID string) (*models.AssetValue, error)
	ListAssetValues(ctx context.Context, assetID string, startDate, endDate *string) ([]*models.AssetValue, error)
	UpdateAssetValue(ctx context.Context, av *models.AssetValue) error
	DeleteAssetValue(ctx context.Context, assetID, valueID string) error
	AddAccountAsset(ctx context.Context, aa *models.AccountAsset) error
	GetAccountAsset(ctx context.Context, accountID, identifier string) (*models.AccountAsset, error)
	ListAccountAssets(ctx context.Context, accountID string) ([]*models.AccountAssetDetail, error)
	UpdateAccountAsset(ctx context.Context, aa *models.AccountAsset) error
	DeleteAccountAsset(ctx context.Context, accountID, identifier string) error
}

// AssetStoreRepository manages labeled asset storage locations and quantity history records.
type AssetStoreRepository interface {
	CreateAssetStore(ctx context.Context, store *models.AssetStore) error
	GetAssetStoreByID(ctx context.Context, accountID, storeID string) (*models.AssetStoreDetail, error)
	GetAssetStoreByAccountAndLabel(ctx context.Context, accountID, label string) (*models.AssetStore, error)
	ListAssetStores(ctx context.Context, accountID string) ([]*models.AssetStoreDetail, error)
	UpdateAssetStore(ctx context.Context, store *models.AssetStore) error
	DeleteAssetStore(ctx context.Context, accountID, storeID string) error
	CreateAssetStoreRecord(ctx context.Context, rec *models.AssetStoreRecord) error
	GetAssetStoreRecordByID(ctx context.Context, storeID, recordID string) (*models.AssetStoreRecord, error)
	ListAssetStoreRecords(ctx context.Context, storeID string) ([]*models.AssetStoreRecord, error)
	UpdateAssetStoreRecord(ctx context.Context, rec *models.AssetStoreRecord) error
	DeleteAssetStoreRecord(ctx context.Context, storeID, recordID string) error
	GetAssetStoreTrend(ctx context.Context, storeID string) ([]models.AssetStoreTrendPoint, error)
}

// SnapshotRepository manages point-in-time valuations and cash flows for snapshot/asset accounts.
type SnapshotRepository interface {
	CreateAccountSnapshot(ctx context.Context, snapshot *models.AccountSnapshot) error
	GetAccountSnapshotByID(ctx context.Context, accountID, snapshotID string) (*models.AccountSnapshot, error)
	ListAccountSnapshots(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.AccountSnapshot, error)
	UpdateAccountSnapshot(ctx context.Context, snapshot *models.AccountSnapshot) error
	DeleteAccountSnapshot(ctx context.Context, accountID, snapshotID string) error
	CreateAccountSnapshotFlow(ctx context.Context, flow *models.AccountSnapshotFlow) error
	GetAccountSnapshotFlowByID(ctx context.Context, accountID, flowID string) (*models.AccountSnapshotFlow, error)
	ListAccountSnapshotFlows(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.AccountSnapshotFlow, error)
	UpdateAccountSnapshotFlow(ctx context.Context, flow *models.AccountSnapshotFlow) error
	DeleteAccountSnapshotFlow(ctx context.Context, accountID, flowID string) error
}

// PerspectiveRepository manages perspectives, settings, links, and access grants.
type PerspectiveRepository interface {
	CreatePerspective(ctx context.Context, p *models.Perspective) error
	GetPerspectiveByID(ctx context.Context, id string) (*models.Perspective, error)
	ListPerspectivesByUserID(ctx context.Context, userID string) ([]*models.Perspective, error)
	UpdatePerspective(ctx context.Context, p *models.Perspective) error
	DeletePerspective(ctx context.Context, id string) error
	GetPerspectiveSettings(ctx context.Context, perspectiveID string) (*models.PerspectiveSettings, error)
	UpsertPerspectiveSettings(ctx context.Context, settings *models.PerspectiveSettings) error
	AddPerspectiveAccount(ctx context.Context, pa *models.PerspectiveAccount) error
	RemovePerspectiveAccount(ctx context.Context, perspectiveID, accountID string) error
	ListPerspectiveAccountIDs(ctx context.Context, perspectiveID string) ([]string, error)
	AddPerspectiveRecurringTransaction(ctx context.Context, link *models.PerspectiveRecurringTransaction) error
	RemovePerspectiveRecurringTransaction(ctx context.Context, perspectiveID, recurringTransactionID string) error
	ListPerspectiveRecurringTransactionIDs(ctx context.Context, perspectiveID string) ([]string, error)
	GrantPerspectiveAccess(ctx context.Context, access *models.PerspectiveAccess) error
	GetPerspectiveAccess(ctx context.Context, perspectiveID, userID string) (*models.PerspectiveAccess, error)
	ListPerspectiveAccess(ctx context.Context, perspectiveID string) ([]*models.PerspectiveAccess, error)
	RevokePerspectiveAccess(ctx context.Context, perspectiveID, userID string) error
}

// RecurringRepository manages recurring bills, income schedules, and atomic apply transactions.
type RecurringRepository interface {
	CreateRecurringTransaction(ctx context.Context, rt *models.RecurringTransaction) error
	GetRecurringTransactionByID(ctx context.Context, userID, recurringID string) (*models.RecurringTransaction, error)
	ListRecurringTransactionsByUserID(ctx context.Context, userID string) ([]*models.RecurringTransaction, error)
	UpdateRecurringTransaction(ctx context.Context, rt *models.RecurringTransaction) error
	DeleteRecurringTransaction(ctx context.Context, userID, recurringID string) error
	ApplyRecurringTransactionToAccount(ctx context.Context, rt *models.RecurringTransaction, record *models.CheckingRecord, transferRecord *models.CheckingRecord, transferFlow *models.AccountSnapshotFlow) error
}

// SubscriptionRepository manages user subscription periods and premium status.
type SubscriptionRepository interface {
	CreateSubscription(ctx context.Context, sub *models.Subscription) error
	GetSubscriptionByID(ctx context.Context, id string) (*models.Subscription, error)
	ListSubscriptionsByUserID(ctx context.Context, userID string) ([]*models.Subscription, error)
	IsUserSubscriber(ctx context.Context, userID string) (bool, error)
	DeleteSubscription(ctx context.Context, id string) error
}

// CaptchaRepository manages ephemeral visual CAPTCHA challenges.
type CaptchaRepository interface {
	SetCaptcha(ctx context.Context, id string, digits []byte) error
	GetCaptcha(ctx context.Context, id string, clear bool) ([]byte, error)
	DeleteExpiredCaptchas(ctx context.Context, olderThan time.Duration) (int64, error)
}

// PolicyRepository manages policy agreement ledger records.
type PolicyRepository interface {
	CreatePolicyAgreement(ctx context.Context, agreement *models.PolicyAgreement) error
	GetActivePolicyAgreement(ctx context.Context, userID string) (*models.PolicyAgreement, error)
	ListPolicyAgreementsByUserID(ctx context.Context, userID string) ([]*models.PolicyAgreement, error)
	DeactivateAllPolicyAgreements(ctx context.Context) error
}

// RecoveryRepository manages account recovery keys and recovery workflows.
type RecoveryRepository interface {
	CreateUserWithRecoveryKey(ctx context.Context, user *models.User, key *models.UserRecoveryKey) error
	GetActiveRecoveryKeyByUserID(ctx context.Context, userID string) (*models.UserRecoveryKey, error)
	ListRecoveryKeysByUserID(ctx context.Context, userID string) ([]*models.UserRecoveryKey, error)
	CompleteAccountRecovery(ctx context.Context, userID, newPasswordHash, newTOTPSecret, consumedKeyID, usedIP string, usedAt time.Time, replacementKey *models.UserRecoveryKey) error
	RotateRecoveryKey(ctx context.Context, userID string, newKey *models.UserRecoveryKey) error
}

// SettingsRepository manages user preference settings.
type SettingsRepository interface {
	GetUserSettings(ctx context.Context, userID string) (*models.UserSettings, error)
	UpsertUserSettings(ctx context.Context, settings *models.UserSettings) error
}

// MobileTokenRepository manages scoped mobile widget access tokens.
type MobileTokenRepository interface {
	CreateMobileToken(ctx context.Context, token *models.MobileToken) error
	GetMobileTokenByID(ctx context.Context, tokenID string) (*models.MobileToken, error)
	RevokeMobileTokensByUserID(ctx context.Context, userID string, revokedAt time.Time) error
	DeleteExpiredMobileTokens(ctx context.Context, now time.Time) (int64, error)
}

// BudgetRepository manages decoupled user budgets, account links, excluded categories, and ledger entries.
type BudgetRepository interface {
	CreateBudget(ctx context.Context, budget *models.Budget) error
	GetBudgetByID(ctx context.Context, userID, budgetID string) (*models.Budget, error)
	ListBudgetsByUserID(ctx context.Context, userID string) ([]*models.Budget, error)
	UpdateBudget(ctx context.Context, budget *models.Budget) error
	DeleteBudget(ctx context.Context, userID, budgetID string) error
	CreateBudgetLedgerEntry(ctx context.Context, entry *models.BudgetLedgerEntry) error
	GetBudgetLedgerEntryByID(ctx context.Context, budgetID, entryID string) (*models.BudgetLedgerEntry, error)
	ListBudgetLedgerEntries(ctx context.Context, budgetID string) ([]*models.BudgetLedgerEntry, error)
	UpdateBudgetLedgerEntry(ctx context.Context, entry *models.BudgetLedgerEntry) error
	DeleteBudgetLedgerEntry(ctx context.Context, budgetID, entryID string) error
}

// LoanRepository manages loan origination/baseline metadata and payment/principal tracking records.
type LoanRepository interface {
	UpsertLoanDetails(ctx context.Context, details *models.LoanDetails) error
	GetLoanDetails(ctx context.Context, accountID string) (*models.LoanDetails, error)
	CreateLoanRecord(ctx context.Context, record *models.LoanRecord) error
	GetLoanRecordByID(ctx context.Context, accountID, recordID string) (*models.LoanRecord, error)
	ListLoanRecords(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.LoanRecord, error)
	UpdateLoanRecord(ctx context.Context, record *models.LoanRecord) error
	DeleteLoanRecord(ctx context.Context, accountID, recordID string) error
}

// Repository composes all domain persistence interfaces into a single backend storage contract.
type Repository interface {
	HealthRepository
	UserRepository
	AccountRepository
	CheckingRepository
	ReconcileRepository
	CategoryRepository
	AssetRepository
	AssetStoreRepository
	SnapshotRepository
	PerspectiveRepository
	RecurringRepository
	SubscriptionRepository
	CaptchaRepository
	PolicyRepository
	RecoveryRepository
	SettingsRepository
	MobileTokenRepository
	BudgetRepository
	LoanRepository
}
