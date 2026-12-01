package repository

import (
	"context"
	"time"

	"github.com/plannedwallet/internal/models"
)

func (m *MemoryRepository) SetCaptcha(_ context.Context, id string, digits []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	copied := make([]byte, len(digits))
	copy(copied, digits)
	m.captchas[id] = &memoryCaptcha{
		digits:    copied,
		createdAt: time.Now().UTC(),
	}
	return nil
}

func (m *MemoryRepository) GetCaptcha(_ context.Context, id string, clear bool) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, exists := m.captchas[id]
	if !exists || time.Since(entry.createdAt) > 5*time.Minute {
		if exists {
			delete(m.captchas, id)
		}
		return nil, nil
	}
	copied := make([]byte, len(entry.digits))
	copy(copied, entry.digits)
	if clear {
		delete(m.captchas, id)
	}
	return copied, nil
}

func (m *MemoryRepository) DeleteExpiredCaptchas(_ context.Context, olderThan time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var count int64
	cutoff := time.Now().UTC().Add(-olderThan)
	for id, entry := range m.captchas {
		if entry.createdAt.Before(cutoff) {
			delete(m.captchas, id)
			count++
		}
	}
	return count, nil
}

func cloneUserSettings(src *models.UserSettings) *models.UserSettings {
	copied := *src
	copied.Settings.AccountOrder = append([]string{}, src.Settings.AccountOrder...)
	copied.Settings.DailyUpdateOrder = append([]string{}, src.Settings.DailyUpdateOrder...)
	copied.Settings.PinnedBalances = append([]models.PinnedBalanceRef{}, src.Settings.PinnedBalances...)
	return &copied
}

func (m *MemoryRepository) GetUserSettings(_ context.Context, userID string) (*models.UserSettings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.userSettings[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneUserSettings(s), nil
}

func (m *MemoryRepository) UpsertUserSettings(_ context.Context, settings *models.UserSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.userSettings[settings.UserID]; ok {
		settings.ID = existing.ID
		settings.CreatedAt = existing.CreatedAt
	}
	m.userSettings[settings.UserID] = cloneUserSettings(settings)
	return nil
}

func cloneMobileToken(mt *models.MobileToken) *models.MobileToken {
	cp := *mt
	if mt.RevokedAt != nil {
		t := *mt.RevokedAt
		cp.RevokedAt = &t
	}
	if mt.LastUsedAt != nil {
		t := *mt.LastUsedAt
		cp.LastUsedAt = &t
	}
	return &cp
}

func (m *MemoryRepository) CreateMobileToken(_ context.Context, token *models.MobileToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.mobileTokens[token.ID]; exists {
		return ErrConflict
	}
	m.mobileTokens[token.ID] = cloneMobileToken(token)
	return nil
}

func (m *MemoryRepository) GetMobileTokenByID(_ context.Context, tokenID string) (*models.MobileToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	mt, ok := m.mobileTokens[tokenID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneMobileToken(mt), nil
}

func (m *MemoryRepository) RevokeMobileTokensByUserID(_ context.Context, userID string, revokedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, mt := range m.mobileTokens {
		if mt.UserID == userID && mt.RevokedAt == nil {
			t := revokedAt
			mt.RevokedAt = &t
		}
	}
	return nil
}

func (m *MemoryRepository) DeleteExpiredMobileTokens(_ context.Context, now time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var deleted int64
	for id, mt := range m.mobileTokens {
		if !mt.ExpiresAt.After(now) {
			delete(m.mobileTokens, id)
			deleted++
		}
	}
	return deleted, nil
}
