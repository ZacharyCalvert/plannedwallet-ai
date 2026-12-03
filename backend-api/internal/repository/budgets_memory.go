package repository

import (
	"context"
	"sort"

	"github.com/plannedwallet/internal/models"
)

func cloneBudget(b *models.Budget) *models.Budget {
	copied := *b
	if b.StartDate != nil {
		sd := *b.StartDate
		copied.StartDate = &sd
	}
	copied.AccountIDs = append([]string{}, b.AccountIDs...)
	copied.ExcludedCategoryIDs = append([]string{}, b.ExcludedCategoryIDs...)
	sort.Strings(copied.AccountIDs)
	sort.Strings(copied.ExcludedCategoryIDs)
	return &copied
}

func removeStringFromSlice(items []string, target string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item != target {
			out = append(out, item)
		}
	}
	return out
}

func (m *MemoryRepository) cascadeUnlinkBudgetAccount(accountID string) {
	for _, b := range m.budgets {
		b.AccountIDs = removeStringFromSlice(b.AccountIDs, accountID)
	}
	for _, e := range m.budgetLedgerEntries {
		if e.SourceAccountID != nil && *e.SourceAccountID == accountID {
			e.SourceAccountID = nil
		}
	}
}

func (m *MemoryRepository) cascadeUnlinkBudgetCategory(categoryID string) {
	for _, b := range m.budgets {
		b.ExcludedCategoryIDs = removeStringFromSlice(b.ExcludedCategoryIDs, categoryID)
	}
	for _, e := range m.budgetLedgerEntries {
		if e.CategoryID != nil && *e.CategoryID == categoryID {
			e.CategoryID = nil
		}
	}
}

func (m *MemoryRepository) CreateBudget(_ context.Context, budget *models.Budget) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.budgets[budget.ID]; exists {
		return ErrConflict
	}
	m.budgets[budget.ID] = cloneBudget(budget)
	return nil
}

func (m *MemoryRepository) GetBudgetByID(_ context.Context, userID, budgetID string) (*models.Budget, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.budgets[budgetID]
	if !ok || b.UserID != userID {
		return nil, ErrNotFound
	}
	return cloneBudget(b), nil
}

func (m *MemoryRepository) ListBudgetsByUserID(_ context.Context, userID string) ([]*models.Budget, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*models.Budget, 0)
	for _, b := range m.budgets {
		if b.UserID == userID {
			result = append(result, cloneBudget(b))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func (m *MemoryRepository) UpdateBudget(_ context.Context, budget *models.Budget) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.budgets[budget.ID]
	if !ok || existing.UserID != budget.UserID {
		return ErrNotFound
	}
	updated := cloneBudget(budget)
	updated.CreatedAt = existing.CreatedAt
	m.budgets[budget.ID] = updated
	return nil
}

func (m *MemoryRepository) DeleteBudget(_ context.Context, userID, budgetID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.budgets[budgetID]
	if !ok || existing.UserID != userID {
		return ErrNotFound
	}
	delete(m.budgets, budgetID)
	for id, e := range m.budgetLedgerEntries {
		if e.BudgetID == budgetID {
			delete(m.budgetLedgerEntries, id)
		}
	}
	return nil
}
