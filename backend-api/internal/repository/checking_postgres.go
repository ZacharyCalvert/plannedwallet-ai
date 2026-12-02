package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/plannedwallet/internal/models"
)

func (p *PostgresRepository) CreateCheckingRecord(ctx context.Context, record *models.CheckingRecord) error {
	query := `INSERT INTO checking_records (id, account_id, category_id, reconcile_report_id, recurring_transaction_id, exclude_from_budget, value, date_sent, date_cleared, entity, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9::date, $10, $11, $12, $13)`
	_, err := p.db.ExecContext(ctx, query,
		record.ID,
		record.AccountID,
		record.CategoryID,
		record.ReconcileReportID,
		record.RecurringTransactionID,
		record.ExcludeFromBudget,
		record.Value,
		record.DateSent,
		record.DateCleared,
		record.Entity,
		record.Description,
		record.CreatedAt,
		record.UpdatedAt,
	)
	return err
}

func (p *PostgresRepository) CreateCheckingRecordsBulk(ctx context.Context, records []*models.CheckingRecord) error {
	if len(records) == 0 {
		return nil
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO checking_records (id, account_id, category_id, reconcile_report_id, recurring_transaction_id, exclude_from_budget, value, date_sent, date_cleared, entity, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9::date, $10, $11, $12, $13)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range records {
		if _, err := stmt.ExecContext(ctx, r.ID, r.AccountID, r.CategoryID, r.ReconcileReportID, r.RecurringTransactionID, r.ExcludeFromBudget, r.Value, r.DateSent, r.DateCleared, r.Entity, r.Description, r.CreatedAt, r.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanCheckingRecord(scanner interface{ Scan(...interface{}) error }) (*models.CheckingRecord, error) {
	var r models.CheckingRecord
	var categoryID, reconcileReportID, recurringTxID, dateCleared sql.NullString
	err := scanner.Scan(&r.ID, &r.AccountID, &categoryID, &reconcileReportID, &recurringTxID, &r.ExcludeFromBudget, &r.Value, &r.DateSent, &dateCleared, &r.Entity, &r.Description, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	r.CategoryID = nullStringPtr(categoryID)
	r.ReconcileReportID = nullStringPtr(reconcileReportID)
	r.RecurringTransactionID = nullStringPtr(recurringTxID)
	r.DateCleared = nullStringPtr(dateCleared)
	return &r, nil
}

func (p *PostgresRepository) GetCheckingRecordByID(ctx context.Context, accountID, recordID string) (*models.CheckingRecord, error) {
	query := `SELECT id, account_id, category_id, reconcile_report_id, recurring_transaction_id, exclude_from_budget, value, TO_CHAR(date_sent, 'YYYY-MM-DD'), TO_CHAR(date_cleared, 'YYYY-MM-DD'), entity, description, created_at, updated_at
	          FROM checking_records
	          WHERE id = $1 AND account_id = $2`
	r, err := scanCheckingRecord(p.db.QueryRowContext(ctx, query, recordID, accountID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return r, nil
}

func (p *PostgresRepository) ListCheckingRecords(ctx context.Context, accountID string, cleared *bool, startDate, endDate *string) ([]*models.CheckingRecord, error) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, account_id, category_id, reconcile_report_id, recurring_transaction_id, exclude_from_budget, value, TO_CHAR(date_sent, 'YYYY-MM-DD'), TO_CHAR(date_cleared, 'YYYY-MM-DD'), entity, description, created_at, updated_at
	                FROM checking_records
	                WHERE account_id = $1`)

	args := []interface{}{accountID}
	paramIdx := 2
	if cleared != nil {
		if *cleared {
			sb.WriteString(" AND date_cleared IS NOT NULL")
		} else {
			sb.WriteString(" AND date_cleared IS NULL")
		}
	}
	if startDate != nil && *startDate != "" {
		sb.WriteString(fmt.Sprintf(" AND date_sent >= $%d::date", paramIdx))
		args = append(args, *startDate)
		paramIdx++
	}
	if endDate != nil && *endDate != "" {
		sb.WriteString(fmt.Sprintf(" AND date_sent <= $%d::date", paramIdx))
		args = append(args, *endDate)
		paramIdx++
	}
	sb.WriteString(" ORDER BY date_sent DESC, created_at DESC")

	rows, err := p.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*models.CheckingRecord
	for rows.Next() {
		r, err := scanCheckingRecord(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (p *PostgresRepository) UpdateCheckingRecord(ctx context.Context, record *models.CheckingRecord) error {
	query := `UPDATE checking_records
	          SET category_id = $1, recurring_transaction_id = $2, exclude_from_budget = $3, value = $4, date_sent = $5::date, date_cleared = $6::date, entity = $7, description = $8, updated_at = $9
	          WHERE id = $10 AND account_id = $11`
	res, err := p.db.ExecContext(ctx, query,
		record.CategoryID,
		record.RecurringTransactionID,
		record.ExcludeFromBudget,
		record.Value,
		record.DateSent,
		record.DateCleared,
		record.Entity,
		record.Description,
		record.UpdatedAt,
		record.ID,
		record.AccountID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) DeleteCheckingRecord(ctx context.Context, accountID, recordID string) error {
	query := `DELETE FROM checking_records WHERE id = $1 AND account_id = $2`
	res, err := p.db.ExecContext(ctx, query, recordID, accountID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
