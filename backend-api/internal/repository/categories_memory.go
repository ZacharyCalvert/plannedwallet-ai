package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

func sameCategoryOwner(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func (m *MemoryRepository) CreateCategory(_ context.Context, category *models.Category) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lowerName := strings.ToLower(category.Name)
	for _, existing := range m.categories {
		if sameCategoryOwner(existing.UserID, category.UserID) && strings.ToLower(existing.Name) == lowerName {
			return ErrConflict
		}
	}
	copied := *category
	m.categories[category.ID] = &copied
	return nil
}

func (m *MemoryRepository) GetCategoryByID(_ context.Context, id string) (*models.Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	c, ok := m.categories[id]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *c
	return &copied, nil
}

func (m *MemoryRepository) usedCategoryIDsForUser(userID string) map[string]bool {
	used := make(map[string]bool)
	for _, rec := range m.checkingRecords {
		if rec.CategoryID == nil {
			continue
		}
		acc, ok := m.accounts[rec.AccountID]
		if !ok {
			continue
		}
		_, hasAccess := m.accountAccess[acc.ID+":"+userID]
		if acc.AdminID == userID || hasAccess {
			used[*rec.CategoryID] = true
		}
	}
	return used
}

func (m *MemoryRepository) ListCategoriesForUser(_ context.Context, userID string) ([]*models.Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	used := m.usedCategoryIDsForUser(userID)
	result := make([]*models.Category, 0)
	for _, c := range m.categories {
		if c.UserID == nil || *c.UserID == userID || used[c.ID] {
			copied := *c
			result = append(result, &copied)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		iUser := result[i].UserID != nil
		jUser := result[j].UserID != nil
		if iUser != jUser {
			return !iUser
		}
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result, nil
}

func (m *MemoryRepository) DeleteCategory(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.categories[id]; !ok {
		return ErrNotFound
	}
	delete(m.categories, id)
	now := time.Now().UTC()
	for _, rec := range m.checkingRecords {
		if rec.CategoryID != nil && *rec.CategoryID == id {
			rec.CategoryID = nil
			rec.UpdatedAt = now
		}
	}
	for _, rt := range m.recurringTransactions {
		if rt.CategoryID != nil && *rt.CategoryID == id {
			rt.CategoryID = nil
			rt.UpdatedAt = now
		}
	}
	m.cascadeUnlinkBudgetCategory(id)
	return nil
}
