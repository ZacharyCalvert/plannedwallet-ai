package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/plannedwallet/internal/models"
)

func scanAccountRow(scanner interface{ Scan(...interface{}) error }) (*models.Account, error) {
	var a models.Account
	var alertOn sql.NullString
	var alertDay sql.NullInt64
	if err := scanner.Scan(&a.ID, &a.AdminID, &a.Name, &a.Type, &a.Description, &alertOn, &alertDay, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	a.AlertOn = nullStringPtr(alertOn)
	if alertDay.Valid {
		v := int(alertDay.Int64)
		a.AlertDay = &v
	}
	return &a, nil
}

func (p *PostgresRepository) attachLoanDetails(ctx context.Context, acc *models.Account) error {
	if acc == nil || acc.Type != "loan" {
		return nil
	}
	d, err := p.GetLoanDetails(ctx, acc.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	acc.LoanDetails = d
	return nil
}

func (p *PostgresRepository) CreateAccount(ctx context.Context, account *models.Account) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	query := `INSERT INTO accounts (id, admin_id, name, type, description, alert_on, alert_day, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8, $9)`
	if _, err := tx.ExecContext(ctx, query, account.ID, account.AdminID, account.Name, account.Type, account.Description, account.AlertOn, account.AlertDay, account.CreatedAt, account.UpdatedAt); err != nil {
		return err
	}
	if account.LoanDetails != nil {
		d := account.LoanDetails
		loanQ := `INSERT INTO account_loan_details
		            (account_id, start_date, original_principal, tracking_start_date, tracking_start_principal, last_paid_date, created_at, updated_at)
		          VALUES ($1, $2::date, $3, $4::date, $5, $6::date, $7, $8)`
		if _, err := tx.ExecContext(ctx, loanQ, account.ID, d.StartDate, d.OriginalPrincipal, d.TrackingStartDate, d.TrackingStartPrincipal, d.LastPaidDate, d.CreatedAt, d.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (p *PostgresRepository) GetAccountByID(ctx context.Context, id string) (*models.Account, error) {
	query := `SELECT id, admin_id, name, type, description, TO_CHAR(alert_on, 'YYYY-MM-DD'), alert_day, created_at, updated_at
	          FROM accounts
	          WHERE id = $1`
	a, err := scanAccountRow(p.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := p.attachLoanDetails(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (p *PostgresRepository) ListAccountsByUserID(ctx context.Context, userID string) ([]*models.Account, error) {
	query := `SELECT DISTINCT a.id, a.admin_id, a.name, a.type, a.description, TO_CHAR(a.alert_on, 'YYYY-MM-DD'), a.alert_day, a.created_at, a.updated_at
	          FROM accounts a
	          LEFT JOIN account_access aa ON a.id = aa.account_id
	          WHERE a.admin_id = $1 OR aa.user_id = $1
	          ORDER BY a.created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		a, err := scanAccountRow(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, a := range accounts {
		if err := p.attachLoanDetails(ctx, a); err != nil {
			return nil, err
		}
	}
	return accounts, nil
}

func (p *PostgresRepository) UpdateAccount(ctx context.Context, accountID, name, description string, updatedAt time.Time) (*models.Account, error) {
	query := `UPDATE accounts
	          SET name = $1, description = $2, updated_at = $3
	          WHERE id = $4
	          RETURNING id, admin_id, name, type, description, TO_CHAR(alert_on, 'YYYY-MM-DD'), alert_day, created_at, updated_at`
	a, err := scanAccountRow(p.db.QueryRowContext(ctx, query, name, description, updatedAt, accountID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := p.attachLoanDetails(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (p *PostgresRepository) UpdateAccountAlert(ctx context.Context, accountID string, alertOn *string, alertDay *int, updatedAt time.Time) (*models.Account, error) {
	query := `UPDATE accounts
	          SET alert_on = $1::date, alert_day = $2, updated_at = $3
	          WHERE id = $4
	          RETURNING id, admin_id, name, type, description, TO_CHAR(alert_on, 'YYYY-MM-DD'), alert_day, created_at, updated_at`
	a, err := scanAccountRow(p.db.QueryRowContext(ctx, query, alertOn, alertDay, updatedAt, accountID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := p.attachLoanDetails(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (p *PostgresRepository) DeleteAccount(ctx context.Context, accountID, adminID string) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE recurring_transactions SET account_id = NULL, category_id = NULL, updated_at = NOW() WHERE account_id = $1`,
		accountID,
	); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = $1 AND admin_id = $2`, accountID, adminID)
	if err != nil {
		return err
	}
	if err := checkRowsAffected(res); err != nil {
		return err
	}
	return tx.Commit()
}

func (p *PostgresRepository) GrantAccountAccess(ctx context.Context, access *models.AccountAccess) error {
	query := `INSERT INTO account_access (id, account_id, user_id, access_level, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          ON CONFLICT (account_id, user_id)
	          DO UPDATE SET access_level = EXCLUDED.access_level, updated_at = EXCLUDED.updated_at`
	_, err := p.db.ExecContext(ctx, query, access.ID, access.AccountID, access.UserID, access.AccessLevel, access.CreatedAt, access.UpdatedAt)
	return err
}

func (p *PostgresRepository) GetAccountAccess(ctx context.Context, accountID, userID string) (*models.AccountAccess, error) {
	query := `SELECT id, account_id, user_id, access_level, created_at, updated_at
	          FROM account_access
	          WHERE account_id = $1 AND user_id = $2`
	row := p.db.QueryRowContext(ctx, query, accountID, userID)
	var a models.AccountAccess
	var lvl string
	if err := row.Scan(&a.ID, &a.AccountID, &a.UserID, &lvl, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.AccessLevel = models.AccessLevel(lvl)
	return &a, nil
}

func (p *PostgresRepository) ListAccountAccess(ctx context.Context, accountID string) ([]*models.AccountAccess, error) {
	query := `SELECT id, account_id, user_id, access_level, created_at, updated_at
	          FROM account_access
	          WHERE account_id = $1`
	rows, err := p.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.AccountAccess
	for rows.Next() {
		var a models.AccountAccess
		var lvl string
		if err := rows.Scan(&a.ID, &a.AccountID, &a.UserID, &lvl, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.AccessLevel = models.AccessLevel(lvl)
		result = append(result, &a)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) RevokeAccountAccess(ctx context.Context, accountID, userID string) error {
	query := `DELETE FROM account_access WHERE account_id = $1 AND user_id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, userID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
