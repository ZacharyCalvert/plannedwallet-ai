package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/plannedwallet/internal/models"
)

func scanLoanDetailsRow(scanner interface{ Scan(...interface{}) error }) (*models.LoanDetails, error) {
	var d models.LoanDetails
	var trackDate sql.NullString
	var trackPrincipal sql.NullFloat64
	var lastPaid sql.NullString
	if err := scanner.Scan(
		&d.AccountID, &d.StartDate, &d.OriginalPrincipal,
		&trackDate, &trackPrincipal, &lastPaid, &d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		return nil, err
	}
	d.TrackingStartDate = nullStringPtr(trackDate)
	if trackPrincipal.Valid {
		v := trackPrincipal.Float64
		d.TrackingStartPrincipal = &v
	}
	d.LastPaidDate = nullStringPtr(lastPaid)
	return &d, nil
}

func (p *PostgresRepository) UpsertLoanDetails(ctx context.Context, d *models.LoanDetails) error {
	query := `INSERT INTO account_loan_details
	            (account_id, start_date, original_principal, tracking_start_date, tracking_start_principal, last_paid_date, created_at, updated_at)
	          VALUES ($1, $2::date, $3, $4::date, $5, $6::date, $7, $8)
	          ON CONFLICT (account_id) DO UPDATE
	            SET start_date = EXCLUDED.start_date,
	                original_principal = EXCLUDED.original_principal,
	                tracking_start_date = EXCLUDED.tracking_start_date,
	                tracking_start_principal = EXCLUDED.tracking_start_principal,
	                last_paid_date = EXCLUDED.last_paid_date,
	                updated_at = EXCLUDED.updated_at`
	_, err := p.db.ExecContext(
		ctx, query,
		d.AccountID, d.StartDate, d.OriginalPrincipal,
		d.TrackingStartDate, d.TrackingStartPrincipal, d.LastPaidDate,
		d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (p *PostgresRepository) GetLoanDetails(ctx context.Context, accountID string) (*models.LoanDetails, error) {
	query := `SELECT account_id, TO_CHAR(start_date, 'YYYY-MM-DD'), original_principal,
	                 TO_CHAR(tracking_start_date, 'YYYY-MM-DD'), tracking_start_principal,
	                 TO_CHAR(last_paid_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM account_loan_details
	          WHERE account_id = $1`
	d, err := scanLoanDetailsRow(p.db.QueryRowContext(ctx, query, accountID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func scanLoanRecordRow(scanner interface{ Scan(...interface{}) error }) (*models.LoanRecord, error) {
	var r models.LoanRecord
	if err := scanner.Scan(
		&r.ID, &r.AccountID, &r.PaymentDate, &r.PaymentAmount,
		&r.PrincipalRemaining, &r.Description, &r.CreatedAt, &r.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &r, nil
}

func (p *PostgresRepository) CreateLoanRecord(ctx context.Context, r *models.LoanRecord) error {
	query := `INSERT INTO account_loan_records
	            (id, account_id, payment_date, payment_amount, principal_remaining, description, created_at, updated_at)
	          VALUES ($1, $2, $3::date, $4, $5, $6, $7, $8)`
	_, err := p.db.ExecContext(
		ctx, query,
		r.ID, r.AccountID, r.PaymentDate, r.PaymentAmount,
		r.PrincipalRemaining, r.Description, r.CreatedAt, r.UpdatedAt,
	)
	return err
}

func (p *PostgresRepository) GetLoanRecordByID(ctx context.Context, accountID, recordID string) (*models.LoanRecord, error) {
	query := `SELECT id, account_id, TO_CHAR(payment_date, 'YYYY-MM-DD'), payment_amount,
	                 principal_remaining, description, created_at, updated_at
	          FROM account_loan_records
	          WHERE account_id = $1 AND id = $2`
	r, err := scanLoanRecordRow(p.db.QueryRowContext(ctx, query, accountID, recordID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return r, nil
}

func (p *PostgresRepository) ListLoanRecords(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.LoanRecord, error) {
	query := `SELECT id, account_id, TO_CHAR(payment_date, 'YYYY-MM-DD'), payment_amount,
	                 principal_remaining, description, created_at, updated_at
	          FROM account_loan_records
	          WHERE account_id = $1`
	args := []interface{}{accountID}
	argIdx := 2
	if startDate != nil && *startDate != "" {
		query += fmt.Sprintf(" AND payment_date >= $%d::date", argIdx)
		args = append(args, *startDate)
		argIdx++
	}
	if endDate != nil && *endDate != "" {
		query += fmt.Sprintf(" AND payment_date <= $%d::date", argIdx)
		args = append(args, *endDate)
	}
	query += ` ORDER BY payment_date ASC, created_at ASC`

	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.LoanRecord
	for rows.Next() {
		r, err := scanLoanRecordRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) UpdateLoanRecord(ctx context.Context, r *models.LoanRecord) error {
	query := `UPDATE account_loan_records
	          SET payment_date = $1::date, payment_amount = $2, principal_remaining = $3,
	              description = $4, updated_at = $5
	          WHERE account_id = $6 AND id = $7`
	res, err := p.db.ExecContext(
		ctx, query,
		r.PaymentDate, r.PaymentAmount, r.PrincipalRemaining,
		r.Description, r.UpdatedAt, r.AccountID, r.ID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) DeleteLoanRecord(ctx context.Context, accountID, recordID string) error {
	query := `DELETE FROM account_loan_records WHERE account_id = $1 AND id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, recordID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
