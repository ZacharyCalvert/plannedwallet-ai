package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

func sameUser(u1, u2 *string) bool {
	if u1 == nil && u2 == nil {
		return true
	}
	if u1 != nil && u2 != nil {
		return *u1 == *u2
	}
	return false
}

func (m *MemoryRepository) hasAssetConflict(asset *models.Asset) bool {
	for _, a := range m.assets {
		if a.ID == asset.ID {
			continue
		}
		if sameUser(a.UserID, asset.UserID) && strings.EqualFold(a.Label, asset.Label) {
			return true
		}
	}
	return false
}

func (m *MemoryRepository) CreateAsset(_ context.Context, asset *models.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.hasAssetConflict(asset) {
		return ErrConflict
	}
	copied := *asset
	m.assets[asset.ID] = &copied
	return nil
}

func (m *MemoryRepository) GetAssetByID(_ context.Context, id string) (*models.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	asset, ok := m.assets[id]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *asset
	return &copied, nil
}

func matchesAsset(a *models.Asset, userID, label *string) bool {
	if userID != nil && *userID != "" {
		if a.UserID != nil && *a.UserID != *userID {
			return false
		}
	}
	if label != nil && *label != "" && !strings.EqualFold(a.Label, *label) {
		return false
	}
	return true
}

func (m *MemoryRepository) ListAssets(_ context.Context, userID, label *string) ([]*models.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Asset
	for _, a := range m.assets {
		if matchesAsset(a, userID, label) {
			copied := *a
			result = append(result, &copied)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Label) < strings.ToLower(result[j].Label)
	})

	return result, nil
}

func (m *MemoryRepository) UpdateAsset(_ context.Context, asset *models.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.assets[asset.ID]; !ok {
		return ErrNotFound
	}
	if m.hasAssetConflict(asset) {
		return ErrConflict
	}
	copied := *asset
	m.assets[asset.ID] = &copied
	return nil
}

func (m *MemoryRepository) DeleteAsset(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.assets[id]; !ok {
		return ErrNotFound
	}
	delete(m.assets, id)
	for vid, v := range m.assetValues {
		if v.AssetID == id {
			delete(m.assetValues, vid)
		}
	}
	return nil
}

func (m *MemoryRepository) hasAssetValueConflict(av *models.AssetValue) bool {
	for _, v := range m.assetValues {
		if v.ID == av.ID {
			continue
		}
		if v.AssetID == av.AssetID && v.ValueDate == av.ValueDate {
			return true
		}
	}
	return false
}

func (m *MemoryRepository) CreateAssetValue(_ context.Context, av *models.AssetValue) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.assets[av.AssetID]; !ok {
		return ErrNotFound
	}
	if m.hasAssetValueConflict(av) {
		return ErrConflict
	}
	copied := *av
	m.assetValues[av.ID] = &copied
	return nil
}

func (m *MemoryRepository) GetAssetValueByID(_ context.Context, assetID, valueID string) (*models.AssetValue, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	av, ok := m.assetValues[valueID]
	if !ok || av.AssetID != assetID {
		return nil, ErrNotFound
	}
	copied := *av
	return &copied, nil
}

func matchesAssetValue(av *models.AssetValue, assetID string, startDate, endDate *string) bool {
	if av.AssetID != assetID {
		return false
	}
	if startDate != nil && *startDate != "" && av.ValueDate < *startDate {
		return false
	}
	if endDate != nil && *endDate != "" && av.ValueDate > *endDate {
		return false
	}
	return true
}

func (m *MemoryRepository) ListAssetValues(_ context.Context, assetID string, startDate, endDate *string) ([]*models.AssetValue, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.AssetValue
	for _, av := range m.assetValues {
		if matchesAssetValue(av, assetID, startDate, endDate) {
			copied := *av
			result = append(result, &copied)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].ValueDate == result[j].ValueDate {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		}
		return result[i].ValueDate > result[j].ValueDate
	})

	return result, nil
}

func (m *MemoryRepository) UpdateAssetValue(_ context.Context, av *models.AssetValue) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.assetValues[av.ID]
	if !ok || existing.AssetID != av.AssetID {
		return ErrNotFound
	}
	if m.hasAssetValueConflict(av) {
		return ErrConflict
	}
	copied := *av
	m.assetValues[av.ID] = &copied
	return nil
}

func (m *MemoryRepository) DeleteAssetValue(_ context.Context, assetID, valueID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	av, ok := m.assetValues[valueID]
	if !ok || av.AssetID != assetID {
		return ErrNotFound
	}
	delete(m.assetValues, valueID)
	return nil
}

func (m *MemoryRepository) hasAccountAssetConflict(aa *models.AccountAsset) bool {
	for _, item := range m.accountAssets {
		if item.ID == aa.ID {
			continue
		}
		if item.AccountID == aa.AccountID && item.AssetID == aa.AssetID && item.AssetDate == aa.AssetDate {
			return true
		}
	}
	return false
}

func (m *MemoryRepository) AddAccountAsset(_ context.Context, aa *models.AccountAsset) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.accounts[aa.AccountID]; !ok {
		return ErrNotFound
	}
	if _, ok := m.assets[aa.AssetID]; !ok {
		return ErrNotFound
	}
	if aa.AssetDate == "" {
		aa.AssetDate = time.Now().UTC().Format("2006-01-02")
	}
	if m.hasAccountAssetConflict(aa) {
		return ErrConflict
	}
	copied := *aa
	m.accountAssets[aa.ID] = &copied
	return nil
}

func (m *MemoryRepository) findAccountAsset(accountID, identifier string) *models.AccountAsset {
	var latest *models.AccountAsset
	for _, item := range m.accountAssets {
		if item.AccountID != accountID {
			continue
		}
		if item.ID == identifier {
			return item
		}
		if item.AssetID == identifier {
			if latest == nil || item.AssetDate > latest.AssetDate || (item.AssetDate == latest.AssetDate && item.CreatedAt.After(latest.CreatedAt)) {
				latest = item
			}
		}
	}
	return latest
}

func (m *MemoryRepository) GetAccountAsset(_ context.Context, accountID, identifier string) (*models.AccountAsset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item := m.findAccountAsset(accountID, identifier)
	if item == nil {
		return nil, ErrNotFound
	}
	copied := *item
	return &copied, nil
}

func (m *MemoryRepository) getLatestAssetValue(assetID, asOfDate string) (float64, string) {
	var latestVal float64
	var latestDate string
	var latestCreated time.Time

	var asOfVal float64
	var asOfDateStr string
	var asOfCreated time.Time

	for _, v := range m.assetValues {
		if v.AssetID != assetID {
			continue
		}
		if v.ValueDate > latestDate || (v.ValueDate == latestDate && v.CreatedAt.After(latestCreated)) {
			latestDate = v.ValueDate
			latestVal = v.Value
			latestCreated = v.CreatedAt
		}
		if asOfDate != "" && v.ValueDate <= asOfDate {
			if v.ValueDate > asOfDateStr || (v.ValueDate == asOfDateStr && v.CreatedAt.After(asOfCreated)) {
				asOfDateStr = v.ValueDate
				asOfVal = v.Value
				asOfCreated = v.CreatedAt
			}
		}
	}
	if asOfDateStr != "" {
		return asOfVal, asOfDateStr
	}
	return latestVal, latestDate
}

func (m *MemoryRepository) ListAccountAssets(_ context.Context, accountID string) ([]*models.AccountAssetDetail, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var details []*models.AccountAssetDetail
	for _, item := range m.accountAssets {
		if item.AccountID != accountID {
			continue
		}
		asset, ok := m.assets[item.AssetID]
		if !ok {
			continue
		}
		val, date := m.getLatestAssetValue(item.AssetID, item.AssetDate)
		details = append(details, &models.AccountAssetDetail{
			ID:              item.ID,
			AccountID:       item.AccountID,
			AssetID:         item.AssetID,
			Label:           asset.Label,
			Description:     asset.Description,
			Quantity:        item.Quantity,
			AssetDate:       item.AssetDate,
			LatestValue:     val,
			LatestValueDate: date,
			CreatedAt:       item.CreatedAt,
			UpdatedAt:       item.UpdatedAt,
		})
	}
	sort.Slice(details, func(i, j int) bool {
		if details[i].AssetDate != details[j].AssetDate {
			return details[i].AssetDate > details[j].AssetDate
		}
		if !details[i].CreatedAt.Equal(details[j].CreatedAt) {
			return details[i].CreatedAt.After(details[j].CreatedAt)
		}
		return strings.ToLower(details[i].Label) < strings.ToLower(details[j].Label)
	})
	return details, nil
}

func (m *MemoryRepository) UpdateAccountAsset(_ context.Context, aa *models.AccountAsset) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.accountAssets[aa.ID]
	if !ok || existing.AccountID != aa.AccountID {
		return ErrNotFound
	}
	if m.hasAccountAssetConflict(aa) {
		return ErrConflict
	}
	copied := *aa
	m.accountAssets[aa.ID] = &copied
	return nil
}

func (m *MemoryRepository) DeleteAccountAsset(_ context.Context, accountID, identifier string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	deleted := false
	for id, item := range m.accountAssets {
		if item.AccountID == accountID && (item.ID == identifier || item.AssetID == identifier) {
			delete(m.accountAssets, id)
			deleted = true
		}
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}
