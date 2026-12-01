package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func unmarshalRecurringSchedule(raw sql.NullString) (*models.RecurringSchedule, error) {
	if !raw.Valid || raw.String == "" {
		return nil, nil
	}
	var sched models.RecurringSchedule
	if err := json.Unmarshal([]byte(raw.String), &sched); err != nil {
		return nil, err
	}
	return &sched, nil
}

func scanRecurringTransaction(scanner interface{ Scan(...interface{}) error }) (*models.RecurringTransaction, error) {
	var rt models.RecurringTransaction
	var accID, transferAccID, catID, lastApplied, rawSched sql.NullString
	var notifyDays sql.NullInt64
	err := scanner.Scan(
		&rt.ID, &rt.UserID, &accID, &transferAccID, &catID, &rt.Amount, &lastApplied,
		&rt.Frequency, &rt.Interval, &rawSched, &rt.Name, &rt.Entity, &rt.Description, &rt.Reminder,
		&notifyDays, &rt.Earmark, &rt.CreatedAt, &rt.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if notifyDays.Valid {
		days := int(notifyDays.Int64)
		rt.NotifyDays = &days
	}
	rt.AccountID = nullStringPtr(accID)
	rt.TransferAccountID = nullStringPtr(transferAccID)
	rt.CategoryID = nullStringPtr(catID)
	rt.LastDateApplied = nullStringPtr(lastApplied)
	sched, err := unmarshalRecurringSchedule(rawSched)
	if err != nil {
		return nil, err
	}
	rt.Schedule = sched
	return &rt, nil
}

func marshalRecurringSchedule(s *models.RecurringSchedule) (interface{}, error) {
	if s == nil {
		return nil, nil
	}
	bytes, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(bytes), nil
}

// CreateRecurringTransaction persists a new recurring transaction row in PostgreSQL.
func (p *PostgresRepository) CreateRecurringTransaction(ctx context.Context, rt *models.RecurringTransaction) error {
	schedArg, err := marshalRecurringSchedule(rt.Schedule)
	if err != nil {
		return err
	}
	query := `INSERT INTO recurring_transactions (id, user_id, account_id, transfer_account_id, category_id, amount, last_date_applied, frequency, interval, schedule, name, entity, description, reminder, notify_days, earmark, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8, $9, $10::jsonb, $11, $12, $13, $14, $15, $16, $17, $18)`
	_, err = p.db.ExecContext(ctx, query,
		rt.ID, rt.UserID, rt.AccountID, rt.TransferAccountID, rt.CategoryID, rt.Amount,
		rt.LastDateApplied, rt.Frequency, rt.Interval, schedArg, rt.Name, rt.Entity,
		rt.Description, rt.Reminder, rt.NotifyDays, rt.Earmark, rt.CreatedAt, rt.UpdatedAt,
	)
	return err
}

// GetRecurringTransactionByID retrieves a user-owned recurring transaction row or ErrNotFound.
func (p *PostgresRepository) GetRecurringTransactionByID(ctx context.Context, userID, recurringID string) (*models.RecurringTransaction, error) {
	query := `SELECT id, user_id, account_id, transfer_account_id, category_id, amount, TO_CHAR(last_date_applied, 'YYYY-MM-DD'),
	                 frequency, interval, schedule::text, name, entity, description, reminder, notify_days, earmark, created_at, updated_at
	          FROM recurring_transactions WHERE id = $1 AND user_id = $2`
	rt, err := scanRecurringTransaction(p.db.QueryRowContext(ctx, query, recurringID, userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return rt, nil
}

// ListRecurringTransactionsByUserID lists all user-owned recurring transactions ordered newest-first.
func (p *PostgresRepository) ListRecurringTransactionsByUserID(ctx context.Context, userID string) ([]*models.RecurringTransaction, error) {
	query := `SELECT id, user_id, account_id, transfer_account_id, category_id, amount, TO_CHAR(last_date_applied, 'YYYY-MM-DD'),
	                 frequency, interval, schedule::text, name, entity, description, reminder, notify_days, earmark, created_at, updated_at
	          FROM recurring_transactions WHERE user_id = $1 ORDER BY created_at DESC, entity ASC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*models.RecurringTransaction, 0)
	for rows.Next() {
		rt, err := scanRecurringTransaction(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rt)
	}
	return result, rows.Err()
}

// UpdateRecurringTransaction updates an existing user-owned recurring transaction row.
func (p *PostgresRepository) UpdateRecurringTransaction(ctx context.Context, rt *models.RecurringTransaction) error {
	schedArg, err := marshalRecurringSchedule(rt.Schedule)
	if err != nil {
		return err
	}
	query := `UPDATE recurring_transactions
	          SET account_id = $1, transfer_account_id = $2, category_id = $3, amount = $4, last_date_applied = $5::date,
	              frequency = $6, interval = $7, schedule = $8::jsonb, name = $9, entity = $10, description = $11,
	              reminder = $12, notify_days = $13, earmark = $14, updated_at = $15
	          WHERE id = $16 AND user_id = $17`
	res, err := p.db.ExecContext(ctx, query,
		rt.AccountID, rt.TransferAccountID, rt.CategoryID, rt.Amount, rt.LastDateApplied,
		rt.Frequency, rt.Interval, schedArg, rt.Name, rt.Entity, rt.Description,
		rt.Reminder, rt.NotifyDays, rt.Earmark, rt.UpdatedAt, rt.ID, rt.UserID,
	)
	if err != nil {
		return err
	}
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteRecurringTransaction deletes a user-owned recurring transaction row.
func (p *PostgresRepository) DeleteRecurringTransaction(ctx context.Context, userID, recurringID string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM recurring_transactions WHERE id = $1 AND user_id = $2`, recurringID, userID)
	if err != nil {
		return err
	}
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

func insertCheckingRecordTx(ctx context.Context, tx *sql.Tx, rec *models.CheckingRecord) error {
	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO checking_records (id, account_id, category_id, reconcile_report_id, value, date_sent, date_cleared, entity, description, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, $11)`,
		rec.ID, rec.AccountID, rec.CategoryID, rec.ReconcileReportID, rec.Value,
		rec.DateSent, rec.DateCleared, rec.Entity, rec.Description, rec.CreatedAt, rec.UpdatedAt,
	)
	return err
}

func insertSnapshotFlowTx(ctx context.Context, tx *sql.Tx, flow *models.AccountSnapshotFlow) error {
	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO account_snapshot_flows (id, account_id, amount, flow_date, description, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::date, $5, $6, $7)`,
		flow.ID, flow.AccountID, flow.Amount, flow.FlowDate, flow.Description, flow.CreatedAt, flow.UpdatedAt,
	)
	return err
}

func insertRecurringTransferLegTx(
	ctx context.Context,
	tx *sql.Tx,
	transferRecord *models.CheckingRecord,
	transferFlow *models.AccountSnapshotFlow,
) error {
	if transferRecord != nil {
		if err := insertCheckingRecordTx(ctx, tx, transferRecord); err != nil {
			return err
		}
	}
	if transferFlow != nil {
		return insertSnapshotFlowTx(ctx, tx, transferFlow)
	}
	return nil
}

func updateRecurringAppliedTx(ctx context.Context, tx *sql.Tx, rt *models.RecurringTransaction) error {
	res, err := tx.ExecContext(
		ctx,
		`UPDATE recurring_transactions SET last_date_applied = $1::date, updated_at = $2 WHERE id = $3 AND user_id = $4`,
		rt.LastDateApplied, rt.UpdatedAt, rt.ID, rt.UserID,
	)
	if err != nil {
		return err
	}
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

// ApplyRecurringTransactionToAccount inserts the source checking record, any paired destination
// transfer checking record or snapshot cash flow, and updates last_date_applied atomically.
func (p *PostgresRepository) ApplyRecurringTransactionToAccount(
	ctx context.Context,
	rt *models.RecurringTransaction,
	record *models.CheckingRecord,
	transferRecord *models.CheckingRecord,
	transferFlow *models.AccountSnapshotFlow,
) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertCheckingRecordTx(ctx, tx, record); err != nil {
		return err
	}
	if err := insertRecurringTransferLegTx(ctx, tx, transferRecord, transferFlow); err != nil {
		return err
	}
	if err := updateRecurringAppliedTx(ctx, tx, rt); err != nil {
		return err
	}
	return tx.Commit()
}
