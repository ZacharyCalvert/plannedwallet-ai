package repository

import (
	"context"
	"time"

	"github.com/plannedwallet/internal/models"
)

func cloneAccount(acc *models.Account) *models.Account {
	copied := *acc
	if acc.AlertOn != nil {
		v := *acc.AlertOn
		copied.AlertOn = &v
	}
	if acc.AlertDay != nil {
		v := *acc.AlertDay
		copied.AlertDay = &v
	}
	copied.LoanDetails = cloneLoanDetails(acc.LoanDetails)
	return &copied
}

func (m *MemoryRepository) hydrateAccountLocked(acc *models.Account) *models.Account {
	copied := cloneAccount(acc)
	if copied.Type == "loan" {
		if d, ok := m.loanDetails[copied.ID]; ok {
			copied.LoanDetails = cloneLoanDetails(d)
		}
	}
	return copied
}

func (m *MemoryRepository) CreateAccount(_ context.Context, account *models.Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	copied := cloneAccount(account)
	m.accounts[account.ID] = copied
	if account.LoanDetails != nil {
		m.loanDetails[account.ID] = cloneLoanDetails(account.LoanDetails)
	}
	return nil
}

func (m *MemoryRepository) GetAccountByID(_ context.Context, id string) (*models.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	acc, ok := m.accounts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return m.hydrateAccountLocked(acc), nil
}

func (m *MemoryRepository) ListAccountsByUserID(_ context.Context, userID string) ([]*models.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Account
	for _, acc := range m.accounts {
		hasAccess := acc.AdminID == userID
		if !hasAccess {
			key := acc.ID + ":" + userID
			_, hasAccess = m.accountAccess[key]
		}
		if hasAccess {
			result = append(result, m.hydrateAccountLocked(acc))
		}
	}
	return result, nil
}

func (m *MemoryRepository) UpdateAccount(_ context.Context, accountID, name, description string, updatedAt time.Time) (*models.Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	acc, ok := m.accounts[accountID]
	if !ok {
		return nil, ErrNotFound
	}
	acc.Name = name
	acc.Description = description
	acc.UpdatedAt = updatedAt
	return m.hydrateAccountLocked(acc), nil
}

func (m *MemoryRepository) UpdateAccountAlert(_ context.Context, accountID string, alertOn *string, alertDay *int, updatedAt time.Time) (*models.Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	acc, ok := m.accounts[accountID]
	if !ok {
		return nil, ErrNotFound
	}
	if alertOn != nil {
		v := *alertOn
		acc.AlertOn = &v
	} else {
		acc.AlertOn = nil
	}
	if alertDay != nil {
		v := *alertDay
		acc.AlertDay = &v
	} else {
		acc.AlertDay = nil
	}
	acc.UpdatedAt = updatedAt
	return m.hydrateAccountLocked(acc), nil
}

func (m *MemoryRepository) cascadeDeleteAccountStores(accountID string) {
	for k, as := range m.assetStores {
		if as.AccountID == accountID {
			for rk, asr := range m.assetStoreRecords {
				if asr.AssetStoreID == as.ID {
					delete(m.assetStoreRecords, rk)
				}
			}
			delete(m.assetStores, k)
		}
	}
}

func (m *MemoryRepository) cascadeDeleteAccountData(id string) {
	for k, aa := range m.accountAccess {
		if aa.AccountID == id {
			delete(m.accountAccess, k)
		}
	}
	for k, rep := range m.reconcileReports {
		if rep.AccountID == id {
			delete(m.reconcileReports, k)
		}
	}
	for k, cr := range m.checkingRecords {
		if cr.AccountID == id {
			delete(m.checkingRecords, k)
		}
	}
	for k, ca := range m.accountAssets {
		if ca.AccountID == id {
			delete(m.accountAssets, k)
		}
	}
	for k, snap := range m.accountSnapshots {
		if snap.AccountID == id {
			delete(m.accountSnapshots, k)
		}
	}
	for k, pa := range m.perspectiveAccounts {
		if pa.AccountID == id {
			delete(m.perspectiveAccounts, k)
		}
	}
	now := time.Now().UTC()
	for _, rt := range m.recurringTransactions {
		if rt.AccountID != nil && *rt.AccountID == id {
			rt.AccountID = nil
			rt.CategoryID = nil
			rt.TransferAccountID = nil
			rt.UpdatedAt = now
		}
	}
	m.cascadeDeleteAccountStores(id)
	m.cascadeDeleteAccountSnapshotFlows(id)
	m.cascadeUnlinkTransferAccount(id)
	m.cascadeUnlinkBudgetAccount(id)
	m.cascadeDeleteAccountLoans(id)
}

func (m *MemoryRepository) cascadeUnlinkTransferAccount(accountID string) {
	now := time.Now().UTC()
	for _, rt := range m.recurringTransactions {
		if rt.TransferAccountID != nil && *rt.TransferAccountID == accountID {
			rt.TransferAccountID = nil
			rt.UpdatedAt = now
		}
	}
}

func (m *MemoryRepository) cascadeDeleteAccountSnapshotFlows(accountID string) {
	for k, flow := range m.accountSnapshotFlows {
		if flow.AccountID == accountID {
			delete(m.accountSnapshotFlows, k)
		}
	}
}

func (m *MemoryRepository) DeleteAccount(_ context.Context, accountID, adminID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	acc, ok := m.accounts[accountID]
	if !ok || acc.AdminID != adminID {
		return ErrNotFound
	}
	delete(m.accounts, accountID)
	m.cascadeDeleteAccountData(accountID)
	return nil
}

func (m *MemoryRepository) GrantAccountAccess(_ context.Context, access *models.AccountAccess) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	copied := *access
	key := access.AccountID + ":" + access.UserID
	m.accountAccess[key] = &copied
	return nil
}

func (m *MemoryRepository) GetAccountAccess(_ context.Context, accountID, userID string) (*models.AccountAccess, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := accountID + ":" + userID
	acc, ok := m.accountAccess[key]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *acc
	return &copied, nil
}

func (m *MemoryRepository) ListAccountAccess(_ context.Context, accountID string) ([]*models.AccountAccess, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.AccountAccess
	for _, acc := range m.accountAccess {
		if acc.AccountID == accountID {
			copied := *acc
			result = append(result, &copied)
		}
	}
	return result, nil
}

func (m *MemoryRepository) RevokeAccountAccess(_ context.Context, accountID, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := accountID + ":" + userID
	if _, ok := m.accountAccess[key]; !ok {
		return ErrNotFound
	}
	delete(m.accountAccess, key)
	return nil
}
