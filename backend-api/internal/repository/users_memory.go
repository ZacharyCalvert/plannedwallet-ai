package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

func (m *MemoryRepository) CreateUser(_ context.Context, user *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lowerUsername := strings.ToLower(user.Username)
	lowerEmail := strings.ToLower(user.Email)

	if _, exists := m.usersByUsername[lowerUsername]; exists {
		return ErrConflict
	}
	if _, exists := m.usersByEmail[lowerEmail]; exists {
		return ErrConflict
	}

	copied := *user
	if copied.TokenVersion <= 0 {
		copied.TokenVersion = 1
	}
	user.TokenVersion = copied.TokenVersion
	m.users[user.ID] = &copied
	m.usersByUsername[lowerUsername] = &copied
	m.usersByEmail[lowerEmail] = &copied
	return nil
}

func (m *MemoryRepository) GetUserByUsername(_ context.Context, username string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.usersByUsername[strings.ToLower(username)]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *user
	return &copied, nil
}

func (m *MemoryRepository) GetUserByEmail(_ context.Context, email string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.usersByEmail[strings.ToLower(email)]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *user
	return &copied, nil
}

func (m *MemoryRepository) GetUserByID(_ context.Context, id string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *user
	return &copied, nil
}

func (m *MemoryRepository) deleteUserOwnedAccounts(userID string) {
	for id, acc := range m.accounts {
		if acc.AdminID == userID {
			delete(m.accounts, id)
			m.cascadeDeleteAccountData(id)
		}
	}
}

func (m *MemoryRepository) deleteUserOwnedCategories(userID string) {
	for catID, cat := range m.categories {
		if cat.UserID != nil && *cat.UserID == userID {
			delete(m.categories, catID)
			m.nullifyDeletedCategory(catID)
		}
	}
}

func (m *MemoryRepository) nullifyDeletedCategory(categoryID string) {
	now := time.Now().UTC()
	for _, cr := range m.checkingRecords {
		if cr.CategoryID != nil && *cr.CategoryID == categoryID {
			cr.CategoryID = nil
			cr.UpdatedAt = now
		}
	}
	for _, rt := range m.recurringTransactions {
		if rt.CategoryID != nil && *rt.CategoryID == categoryID {
			rt.CategoryID = nil
			rt.UpdatedAt = now
		}
	}
}

func (m *MemoryRepository) deleteAssetReferences(assetID string) {
	for k, av := range m.assetValues {
		if av.AssetID == assetID {
			delete(m.assetValues, k)
		}
	}
	for k, aa := range m.accountAssets {
		if aa.AssetID == assetID {
			delete(m.accountAssets, k)
		}
	}
	for k, as := range m.assetStores {
		if as.AssetID == assetID {
			m.deleteStoreRecordsByStoreID(as.ID)
			delete(m.assetStores, k)
		}
	}
}

func (m *MemoryRepository) deleteStoreRecordsByStoreID(storeID string) {
	for rk, asr := range m.assetStoreRecords {
		if asr.AssetStoreID == storeID {
			delete(m.assetStoreRecords, rk)
		}
	}
}

func (m *MemoryRepository) deleteUserOwnedAssets(userID string) {
	for id, asset := range m.assets {
		if asset.UserID != nil && *asset.UserID == userID {
			delete(m.assets, id)
			m.deleteAssetReferences(id)
		}
	}
}

func (m *MemoryRepository) deleteUserOwnedPerspectives(userID string) {
	for pID, p := range m.perspectives {
		if p.UserID == userID {
			delete(m.perspectives, pID)
			delete(m.perspectiveSettings, pID)
			m.deletePerspectiveLinks(pID)
		}
	}
	for bID, b := range m.budgets {
		if b.UserID == userID {
			delete(m.budgets, bID)
			m.deleteBudgetChildrenLocked(bID)
		}
	}
}

func (m *MemoryRepository) deletePerspectiveLinks(perspectiveID string) {
	for k, pa := range m.perspectiveAccounts {
		if pa.PerspectiveID == perspectiveID {
			delete(m.perspectiveAccounts, k)
		}
	}
	for k, pax := range m.perspectiveAccess {
		if pax.PerspectiveID == perspectiveID {
			delete(m.perspectiveAccess, k)
		}
	}
}

func (m *MemoryRepository) deleteUserAccessAndRecords(userID string) {
	for k, aa := range m.accountAccess {
		if aa.UserID == userID {
			delete(m.accountAccess, k)
		}
	}
	for k, pax := range m.perspectiveAccess {
		if pax.UserID == userID {
			delete(m.perspectiveAccess, k)
		}
	}
	for k, sub := range m.subscriptions {
		if sub.UserID == userID {
			delete(m.subscriptions, k)
		}
	}
	for k, rt := range m.recurringTransactions {
		if rt.UserID == userID {
			delete(m.recurringTransactions, k)
		}
	}
	for k, pa := range m.policyAgreements {
		if pa.UserID == userID {
			delete(m.policyAgreements, k)
		}
	}
	for k, rk := range m.recoveryKeys {
		if rk.UserID == userID {
			delete(m.recoveryKeys, k)
		}
	}
}

func (m *MemoryRepository) DeleteUser(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	user, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	delete(m.users, id)
	delete(m.usersByUsername, strings.ToLower(user.Username))
	delete(m.usersByEmail, strings.ToLower(user.Email))

	m.deleteUserOwnedAccounts(id)
	m.deleteUserOwnedCategories(id)
	m.deleteUserOwnedAssets(id)
	m.deleteUserOwnedPerspectives(id)
	m.deleteUserAccessAndRecords(id)
	delete(m.userSettings, id)
	for tokenID, mt := range m.mobileTokens {
		if mt.UserID == id {
			delete(m.mobileTokens, tokenID)
		}
	}
	return nil
}

func (m *MemoryRepository) UpdateUserPassword(_ context.Context, userID, newPasswordHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	user, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	user.PasswordHash = newPasswordHash
	if user.TokenVersion <= 0 {
		user.TokenVersion = 1
	}
	user.TokenVersion++
	return nil
}

func (m *MemoryRepository) ConsumeTOTPStep(_ context.Context, userID string, step int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	user, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	if step <= user.LastTOTPStep {
		return ErrConflict
	}
	user.LastTOTPStep = step
	return nil
}

func (m *MemoryRepository) CreateSubscription(_ context.Context, sub *models.Subscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.users[sub.UserID]; !ok {
		return ErrNotFound
	}
	if _, ok := m.subscriptions[sub.ID]; ok {
		return ErrConflict
	}
	copied := *sub
	m.subscriptions[sub.ID] = &copied
	return nil
}

func (m *MemoryRepository) GetSubscriptionByID(_ context.Context, id string) (*models.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sub, ok := m.subscriptions[id]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *sub
	return &copied, nil
}

func (m *MemoryRepository) ListSubscriptionsByUserID(_ context.Context, userID string) ([]*models.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Subscription
	for _, sub := range m.subscriptions {
		if sub.UserID == userID {
			copied := *sub
			result = append(result, &copied)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].SubscriberEnds == result[j].SubscriberEnds {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		}
		return result[i].SubscriberEnds > result[j].SubscriberEnds
	})
	if result == nil {
		result = make([]*models.Subscription, 0)
	}
	return result, nil
}

func (m *MemoryRepository) IsUserSubscriber(_ context.Context, userID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	today := time.Now().UTC().Format("2006-01-02")
	for _, sub := range m.subscriptions {
		if sub.UserID == userID && sub.SubscriberEnds >= today {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemoryRepository) DeleteSubscription(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.subscriptions[id]; !ok {
		return ErrNotFound
	}
	delete(m.subscriptions, id)
	return nil
}
