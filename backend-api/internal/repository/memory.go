package repository

import (
	"context"
	"sync"
	"time"

	"github.com/plannedwallet/internal/models"
)

type MemoryRepository struct {
	mu                      sync.RWMutex
	users                   map[string]*models.User                // id -> User
	usersByUsername         map[string]*models.User                // username -> User
	usersByEmail            map[string]*models.User                // email -> User
	accounts                map[string]*models.Account             // id -> Account
	accountAccess           map[string]*models.AccountAccess       // accountID:userID -> AccountAccess
	checkingRecords         map[string]*models.CheckingRecord      // id -> CheckingRecord
	reconcileReports        map[string]*models.ReconcileReport     // id -> ReconcileReport
	categories              map[string]*models.Category            // id -> Category
	assets                  map[string]*models.Asset               // id -> Asset
	assetValues             map[string]*models.AssetValue          // id -> AssetValue
	accountAssets           map[string]*models.AccountAsset        // id -> AccountAsset
	assetStores             map[string]*models.AssetStore          // id -> AssetStore
	assetStoreRecords       map[string]*models.AssetStoreRecord    // id -> AssetStoreRecord
	accountSnapshots        map[string]*models.AccountSnapshot     // id -> AccountSnapshot
	accountSnapshotFlows    map[string]*models.AccountSnapshotFlow // id -> AccountSnapshotFlow
	captchas                map[string]*memoryCaptcha              // id -> memoryCaptcha
	subscriptions           map[string]*models.Subscription        // id -> Subscription
	perspectives            map[string]*models.Perspective
	perspectiveSettings     map[string]*models.PerspectiveSettings
	perspectiveAccounts     map[string]*models.PerspectiveAccount
	perspectiveRecurringTxs map[string]*models.PerspectiveRecurringTransaction
	perspectiveAccess       map[string]*models.PerspectiveAccess
	recurringTransactions   map[string]*models.RecurringTransaction
	policyAgreements        map[string]*models.PolicyAgreement
	recoveryKeys            map[string]*models.UserRecoveryKey
	userSettings            map[string]*models.UserSettings // userID -> UserSettings
	mobileTokens            map[string]*models.MobileToken        // tokenID -> MobileToken
	budgets                 map[string]*models.Budget             // id -> Budget
	budgetLedgerEntries     map[string]*models.BudgetLedgerEntry  // id -> BudgetLedgerEntry
	loanDetails             map[string]*models.LoanDetails        // accountID -> LoanDetails
	loanRecords             map[string]*models.LoanRecord         // id -> LoanRecord
}

type memoryCaptcha struct {
	digits    []byte
	createdAt time.Time
}

func seedDefaultCategories(cats map[string]*models.Category) {
	defaults := []struct {
		id   string
		name string
	}{
		{"00000000-0000-4000-8000-000000000001", "Housing"},
		{"00000000-0000-4000-8000-000000000002", "Transportation"},
		{"00000000-0000-4000-8000-000000000003", "Groceries"},
		{"00000000-0000-4000-8000-000000000004", "Utilities"},
		{"00000000-0000-4000-8000-000000000005", "Healthcare"},
		{"00000000-0000-4000-8000-000000000006", "Insurance"},
		{"00000000-0000-4000-8000-000000000007", "Debt"},
		{"00000000-0000-4000-8000-000000000008", "Income"},
	}
	now := time.Now().UTC()
	for _, d := range defaults {
		cats[d.id] = &models.Category{
			ID:        d.id,
			UserID:    nil,
			Name:      d.name,
			CreatedAt: now,
			UpdatedAt: now,
		}
	}
}

func NewMemoryRepository() *MemoryRepository {
	cats := make(map[string]*models.Category)
	seedDefaultCategories(cats)
	return &MemoryRepository{
		users:                   make(map[string]*models.User),
		usersByUsername:         make(map[string]*models.User),
		usersByEmail:            make(map[string]*models.User),
		accounts:                make(map[string]*models.Account),
		accountAccess:           make(map[string]*models.AccountAccess),
		checkingRecords:         make(map[string]*models.CheckingRecord),
		reconcileReports:        make(map[string]*models.ReconcileReport),
		categories:              cats,
		assets:                  make(map[string]*models.Asset),
		assetValues:             make(map[string]*models.AssetValue),
		accountAssets:           make(map[string]*models.AccountAsset),
		assetStores:             make(map[string]*models.AssetStore),
		assetStoreRecords:       make(map[string]*models.AssetStoreRecord),
		accountSnapshots:        make(map[string]*models.AccountSnapshot),
		accountSnapshotFlows:    make(map[string]*models.AccountSnapshotFlow),
		captchas:                make(map[string]*memoryCaptcha),
		subscriptions:           make(map[string]*models.Subscription),
		perspectives:            make(map[string]*models.Perspective),
		perspectiveSettings:     make(map[string]*models.PerspectiveSettings),
		perspectiveAccounts:     make(map[string]*models.PerspectiveAccount),
		perspectiveRecurringTxs: make(map[string]*models.PerspectiveRecurringTransaction),
		perspectiveAccess:       make(map[string]*models.PerspectiveAccess),
		recurringTransactions:   make(map[string]*models.RecurringTransaction),
		policyAgreements:        make(map[string]*models.PolicyAgreement),
		recoveryKeys:            make(map[string]*models.UserRecoveryKey),
		userSettings:            make(map[string]*models.UserSettings),
		mobileTokens:            make(map[string]*models.MobileToken),
		budgets:                 make(map[string]*models.Budget),
		budgetLedgerEntries:     make(map[string]*models.BudgetLedgerEntry),
		loanDetails:             make(map[string]*models.LoanDetails),
		loanRecords:             make(map[string]*models.LoanRecord),
	}
}

func (m *MemoryRepository) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
