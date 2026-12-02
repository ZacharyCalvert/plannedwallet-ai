package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func scanBudget(scanner interface{ Scan(...interface{}) error }) (*models.Budget, error) {
	var b models.Budget
	var customDaily sql.NullFloat64
	err := scanner.Scan(
		&b.ID, &b.UserID, &b.Name, &b.Description, &b.StartDate,
		&customDaily, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if customDaily.Valid {
		v := customDaily.Float64
		b.CustomDailySpend = &v
	}
	return &b, nil
}

func scanBudgetHistory(scanner interface{ Scan(...interface{}) error }) (*models.BudgetHistoryEntry, error) {
	var h models.BudgetHistoryEntry
	var endDate sql.NullString
	err := scanner.Scan(
		&h.ID, &h.BudgetID, &h.StartDate, &endDate,
		&h.DailyIncome, &h.DailyBills, &h.DailySpendLimit, &h.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	h.EndDate = nullStringPtr(endDate)
	return &h, nil
}

func (p *PostgresRepository) CreateBudget(ctx context.Context, budget *models.Budget, initialHistory *models.BudgetHistoryEntry) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO budgets (id, user_id, name, description, start_date, custom_daily_spend, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5::date, $6, $7, $8)`,
		budget.ID, budget.UserID, budget.Name, budget.Description,
		budget.StartDate, budget.CustomDailySpend, budget.CreatedAt, budget.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if initialHistory != nil {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO budget_history (id, budget_id, start_date, end_date, daily_income, daily_bills, daily_spend_limit, created_at)
			 VALUES ($1, $2, $3::date, $4::date, $5, $6, $7, $8)`,
			initialHistory.ID, initialHistory.BudgetID, initialHistory.StartDate, initialHistory.EndDate,
			initialHistory.DailyIncome, initialHistory.DailyBills, initialHistory.DailySpendLimit, initialHistory.CreatedAt,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (p *PostgresRepository) GetBudgetByID(ctx context.Context, budgetID string) (*models.Budget, error) {
	query := `SELECT id, user_id, name, description, TO_CHAR(start_date, 'YYYY-MM-DD'), custom_daily_spend, created_at, updated_at
	          FROM budgets WHERE id = $1`
	b, err := scanBudget(p.db.QueryRowContext(ctx, query, budgetID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return b, nil
}

func (p *PostgresRepository) ListBudgetsByUserID(ctx context.Context, userID string) ([]*models.Budget, error) {
	query := `SELECT id, user_id, name, description, TO_CHAR(start_date, 'YYYY-MM-DD'), custom_daily_spend, created_at, updated_at
	          FROM budgets WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.Budget
	for rows.Next() {
		b, err := scanBudget(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) UpdateBudget(ctx context.Context, budget *models.Budget) error {
	res, err := p.db.ExecContext(ctx,
		`UPDATE budgets SET name = $1, description = $2, custom_daily_spend = $3, updated_at = $4 WHERE id = $5`,
		budget.Name, budget.Description, budget.CustomDailySpend, budget.UpdatedAt, budget.ID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) DeleteBudget(ctx context.Context, budgetID string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM budgets WHERE id = $1`, budgetID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) AddBudgetAccount(ctx context.Context, link *models.BudgetAccount) error {
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO budget_accounts (id, budget_id, account_id, created_at) VALUES ($1, $2, $3, $4)`,
		link.ID, link.BudgetID, link.AccountID, link.CreatedAt,
	)
	return mapPgUniqueError(err)
}

func (p *PostgresRepository) RemoveBudgetAccount(ctx context.Context, budgetID, accountID string) error {
	res, err := p.db.ExecContext(ctx,
		`DELETE FROM budget_accounts WHERE budget_id = $1 AND account_id = $2`,
		budgetID, accountID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) ListBudgetAccountIDs(ctx context.Context, budgetID string) ([]string, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT account_id FROM budget_accounts WHERE budget_id = $1 ORDER BY created_at ASC`,
		budgetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStringColumn(rows)
}

func (p *PostgresRepository) AddBudgetRecurringTransaction(ctx context.Context, link *models.BudgetRecurringTransaction) error {
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO budget_recurring_transactions (id, budget_id, recurring_transaction_id, created_at) VALUES ($1, $2, $3, $4)`,
		link.ID, link.BudgetID, link.RecurringTransactionID, link.CreatedAt,
	)
	return mapPgUniqueError(err)
}

func (p *PostgresRepository) RemoveBudgetRecurringTransaction(ctx context.Context, budgetID, recurringID string) error {
	res, err := p.db.ExecContext(ctx,
		`DELETE FROM budget_recurring_transactions WHERE budget_id = $1 AND recurring_transaction_id = $2`,
		budgetID, recurringID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) ListBudgetRecurringTransactionIDs(ctx context.Context, budgetID string) ([]string, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT recurring_transaction_id FROM budget_recurring_transactions WHERE budget_id = $1 ORDER BY created_at ASC`,
		budgetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStringColumn(rows)
}

func (p *PostgresRepository) ListBudgetIDsByRecurringTransactionID(ctx context.Context, recurringID string) ([]string, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT budget_id FROM budget_recurring_transactions WHERE recurring_transaction_id = $1 ORDER BY created_at ASC`,
		recurringID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStringColumn(rows)
}

func (p *PostgresRepository) ListBudgetHistory(ctx context.Context, budgetID string) ([]*models.BudgetHistoryEntry, error) {
	query := `SELECT id, budget_id, TO_CHAR(start_date, 'YYYY-MM-DD'), TO_CHAR(end_date, 'YYYY-MM-DD'),
	                 daily_income, daily_bills, daily_spend_limit, created_at
	          FROM budget_history WHERE budget_id = $1 ORDER BY start_date ASC, created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.BudgetHistoryEntry
	for rows.Next() {
		entry, err := scanBudgetHistory(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, entry)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) CreateBudgetHistoryEntry(ctx context.Context, entry *models.BudgetHistoryEntry) error {
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO budget_history (id, budget_id, start_date, end_date, daily_income, daily_bills, daily_spend_limit, created_at)
		 VALUES ($1, $2, $3::date, $4::date, $5, $6, $7, $8)`,
		entry.ID, entry.BudgetID, entry.StartDate, entry.EndDate,
		entry.DailyIncome, entry.DailyBills, entry.DailySpendLimit, entry.CreatedAt,
	)
	return err
}

func (p *PostgresRepository) UpdateBudgetHistoryEntry(ctx context.Context, entry *models.BudgetHistoryEntry) error {
	res, err := p.db.ExecContext(ctx,
		`UPDATE budget_history
		 SET end_date = $1::date, daily_income = $2, daily_bills = $3, daily_spend_limit = $4
		 WHERE id = $5 AND budget_id = $6`,
		entry.EndDate, entry.DailyIncome, entry.DailyBills, entry.DailySpendLimit, entry.ID, entry.BudgetID,
	)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func scanStringColumn(rows *sql.Rows) ([]string, error) {
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
