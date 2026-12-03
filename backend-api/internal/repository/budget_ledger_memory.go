package repository

import (
	"context"
	"sort"

	"github.com/plannedwallet/internal/models"
)

func cloneBudgetLedgerEntry(e *models.BudgetLedgerEntry) *models.BudgetLedgerEntry {
	copied := *e
	if e.SourceAccountID != nil {
		s := *e.SourceAccountID
		copied.SourceAccountID = &s
	}
	if e.CategoryID != nil {
		c := *e.CategoryID
		copied.CategoryID = &c
	}
	return &copied
}

func (m *MemoryRepository) CreateBudgetLedgerEntry(_ context.Context, entry *models.BudgetLedgerEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.budgetLedgerEntries[entry.ID]; exists {
		return ErrConflict
	}
	m.budgetLedgerEntries[entry.ID] = cloneBudgetLedgerEntry(entry)
	return nil
}

func (m *MemoryRepository) GetBudgetLedgerEntryByID(_ context.Context, budgetID, entryID string) (*models.BudgetLedgerEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	e, ok := m.budgetLedgerEntries[entryID]
	if !ok || e.BudgetID != budgetID {
		return nil, ErrNotFound
	}
	return cloneBudgetLedgerEntry(e), nil
}

func (m *MemoryRepository) ListBudgetLedgerEntries(_ context.Context, budgetID string) ([]*models.BudgetLedgerEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*models.BudgetLedgerEntry, 0)
	for _, e := range m.budgetLedgerEntries {
		if e.BudgetID == budgetID {
			result = append(result, cloneBudgetLedgerEntry(e))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].EntryDate != result[j].EntryDate {
			return result[i].EntryDate > result[j].EntryDate
		}
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func (m *MemoryRepository) UpdateBudgetLedgerEntry(_ context.Context, entry *models.BudgetLedgerEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.budgetLedgerEntries[entry.ID]
	if !ok || existing.BudgetID != entry.BudgetID {
		return ErrNotFound
	}
	updated := cloneBudgetLedgerEntry(entry)
	updated.CreatedAt = existing.CreatedAt
	m.budgetLedgerEntries[entry.ID] = updated
	return nil
}

func (m *MemoryRepository) DeleteBudgetLedgerEntry(_ context.Context, budgetID, entryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.budgetLedgerEntries[entryID]
	if !ok || existing.BudgetID != budgetID {
		return ErrNotFound
	}
	delete(m.budgetLedgerEntries, entryID)
	return nil
}
