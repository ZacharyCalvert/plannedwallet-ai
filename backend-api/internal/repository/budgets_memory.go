package repository

import (
	"context"
	"sort"

	"github.com/plannedwallet/internal/models"
)

func cloneBudget(b *models.Budget) *models.Budget {
	cp := *b
	if b.CustomDailySpend != nil {
		v := *b.CustomDailySpend
		cp.CustomDailySpend = &v
	}
	return &cp
}

func cloneBudgetHistory(h *models.BudgetHistoryEntry) *models.BudgetHistoryEntry {
	cp := *h
	if h.EndDate != nil {
		v := *h.EndDate
		cp.EndDate = &v
	}
	return &cp
}

func (m *MemoryRepository) CreateBudget(_ context.Context, budget *models.Budget, initialHistory *models.BudgetHistoryEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.budgets[budget.ID] = cloneBudget(budget)
	if initialHistory != nil {
		m.budgetHistory[initialHistory.ID] = cloneBudgetHistory(initialHistory)
	}
	return nil
}

func (m *MemoryRepository) GetBudgetByID(_ context.Context, budgetID string) (*models.Budget, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.budgets[budgetID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneBudget(b), nil
}

func (m *MemoryRepository) ListBudgetsByUserID(_ context.Context, userID string) ([]*models.Budget, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Budget
	for _, b := range m.budgets {
		if b.UserID == userID {
			result = append(result, cloneBudget(b))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

func (m *MemoryRepository) UpdateBudget(_ context.Context, budget *models.Budget) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.budgets[budget.ID]; !ok {
		return ErrNotFound
	}
	m.budgets[budget.ID] = cloneBudget(budget)
	return nil
}

func (m *MemoryRepository) deleteBudgetChildrenLocked(budgetID string) {
	for k, ba := range m.budgetAccounts {
		if ba.BudgetID == budgetID {
			delete(m.budgetAccounts, k)
		}
	}
	for k, br := range m.budgetRecurringTxs {
		if br.BudgetID == budgetID {
			delete(m.budgetRecurringTxs, k)
		}
	}
	for k, h := range m.budgetHistory {
		if h.BudgetID == budgetID {
			delete(m.budgetHistory, k)
		}
	}
}

func (m *MemoryRepository) DeleteBudget(_ context.Context, budgetID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.budgets[budgetID]; !ok {
		return ErrNotFound
	}
	delete(m.budgets, budgetID)
	m.deleteBudgetChildrenLocked(budgetID)
	return nil
}

func (m *MemoryRepository) AddBudgetAccount(_ context.Context, link *models.BudgetAccount) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := link.BudgetID + ":" + link.AccountID
	if _, exists := m.budgetAccounts[key]; exists {
		return ErrConflict
	}
	cp := *link
	m.budgetAccounts[key] = &cp
	return nil
}

func (m *MemoryRepository) RemoveBudgetAccount(_ context.Context, budgetID, accountID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := budgetID + ":" + accountID
	if _, exists := m.budgetAccounts[key]; !exists {
		return ErrNotFound
	}
	delete(m.budgetAccounts, key)
	return nil
}

func (m *MemoryRepository) ListBudgetAccountIDs(_ context.Context, budgetID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var links []*models.BudgetAccount
	for _, ba := range m.budgetAccounts {
		if ba.BudgetID == budgetID {
			links = append(links, ba)
		}
	}
	sort.Slice(links, func(i, j int) bool {
		return links[i].CreatedAt.Before(links[j].CreatedAt)
	})
	ids := make([]string, 0, len(links))
	for _, l := range links {
		ids = append(ids, l.AccountID)
	}
	return ids, nil
}

func (m *MemoryRepository) AddBudgetRecurringTransaction(_ context.Context, link *models.BudgetRecurringTransaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := link.BudgetID + ":" + link.RecurringTransactionID
	if _, exists := m.budgetRecurringTxs[key]; exists {
		return ErrConflict
	}
	cp := *link
	m.budgetRecurringTxs[key] = &cp
	return nil
}

func (m *MemoryRepository) RemoveBudgetRecurringTransaction(_ context.Context, budgetID, recurringID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := budgetID + ":" + recurringID
	if _, exists := m.budgetRecurringTxs[key]; !exists {
		return ErrNotFound
	}
	delete(m.budgetRecurringTxs, key)
	return nil
}

func (m *MemoryRepository) ListBudgetRecurringTransactionIDs(_ context.Context, budgetID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var links []*models.BudgetRecurringTransaction
	for _, br := range m.budgetRecurringTxs {
		if br.BudgetID == budgetID {
			links = append(links, br)
		}
	}
	sort.Slice(links, func(i, j int) bool {
		return links[i].CreatedAt.Before(links[j].CreatedAt)
	})
	ids := make([]string, 0, len(links))
	for _, l := range links {
		ids = append(ids, l.RecurringTransactionID)
	}
	return ids, nil
}

func (m *MemoryRepository) ListBudgetIDsByRecurringTransactionID(_ context.Context, recurringID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var ids []string
	for _, br := range m.budgetRecurringTxs {
		if br.RecurringTransactionID == recurringID {
			ids = append(ids, br.BudgetID)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

func (m *MemoryRepository) ListBudgetHistory(_ context.Context, budgetID string) ([]*models.BudgetHistoryEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.BudgetHistoryEntry
	for _, h := range m.budgetHistory {
		if h.BudgetID == budgetID {
			result = append(result, cloneBudgetHistory(h))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].StartDate == result[j].StartDate {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].StartDate < result[j].StartDate
	})
	return result, nil
}

func (m *MemoryRepository) CreateBudgetHistoryEntry(_ context.Context, entry *models.BudgetHistoryEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.budgetHistory[entry.ID] = cloneBudgetHistory(entry)
	return nil
}

func (m *MemoryRepository) UpdateBudgetHistoryEntry(_ context.Context, entry *models.BudgetHistoryEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.budgetHistory[entry.ID]
	if !ok || existing.BudgetID != entry.BudgetID {
		return ErrNotFound
	}
	m.budgetHistory[entry.ID] = cloneBudgetHistory(entry)
	return nil
}
