package repository

import (
	"context"
	"sort"

	"github.com/plannedwallet/internal/models"
)

func cloneLoanDetails(d *models.LoanDetails) *models.LoanDetails {
	if d == nil {
		return nil
	}
	copied := *d
	if d.TrackingStartDate != nil {
		v := *d.TrackingStartDate
		copied.TrackingStartDate = &v
	}
	if d.TrackingStartPrincipal != nil {
		v := *d.TrackingStartPrincipal
		copied.TrackingStartPrincipal = &v
	}
	if d.LastPaidDate != nil {
		v := *d.LastPaidDate
		copied.LastPaidDate = &v
	}
	return &copied
}

func (m *MemoryRepository) UpsertLoanDetails(_ context.Context, details *models.LoanDetails) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.loanDetails[details.AccountID] = cloneLoanDetails(details)
	return nil
}

func (m *MemoryRepository) GetLoanDetails(_ context.Context, accountID string) (*models.LoanDetails, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	d, ok := m.loanDetails[accountID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneLoanDetails(d), nil
}

func (m *MemoryRepository) CreateLoanRecord(_ context.Context, record *models.LoanRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	copied := *record
	m.loanRecords[record.ID] = &copied
	return nil
}

func (m *MemoryRepository) GetLoanRecordByID(_ context.Context, accountID, recordID string) (*models.LoanRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r, ok := m.loanRecords[recordID]
	if !ok || r.AccountID != accountID {
		return nil, ErrNotFound
	}
	copied := *r
	return &copied, nil
}

func (m *MemoryRepository) ListLoanRecords(_ context.Context, accountID string, startDate, endDate *string) ([]*models.LoanRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.LoanRecord
	for _, r := range m.loanRecords {
		if r.AccountID != accountID {
			continue
		}
		if startDate != nil && *startDate != "" && r.PaymentDate < *startDate {
			continue
		}
		if endDate != nil && *endDate != "" && r.PaymentDate > *endDate {
			continue
		}
		copied := *r
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].PaymentDate != result[j].PaymentDate {
			return result[i].PaymentDate < result[j].PaymentDate
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result, nil
}

func (m *MemoryRepository) UpdateLoanRecord(_ context.Context, record *models.LoanRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.loanRecords[record.ID]
	if !ok || existing.AccountID != record.AccountID {
		return ErrNotFound
	}
	copied := *record
	m.loanRecords[record.ID] = &copied
	return nil
}

func (m *MemoryRepository) DeleteLoanRecord(_ context.Context, accountID, recordID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.loanRecords[recordID]
	if !ok || existing.AccountID != accountID {
		return ErrNotFound
	}
	delete(m.loanRecords, recordID)
	return nil
}

func (m *MemoryRepository) cascadeDeleteAccountLoans(accountID string) {
	delete(m.loanDetails, accountID)
	for k, r := range m.loanRecords {
		if r.AccountID == accountID {
			delete(m.loanRecords, k)
		}
	}
}
