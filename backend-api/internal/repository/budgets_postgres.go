package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func insertBudgetLinksTx(ctx context.Context, tx *sql.Tx, budget *models.Budget) error {
	for _, accID := range budget.AccountIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO budget_accounts (budget_id, account_id, created_at) VALUES ($1, $2, $3)`,
			budget.ID, accID, budget.CreatedAt,
		); err != nil {
			return err
		}
	}
	for _, catID := range budget.ExcludedCategoryIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO budget_excluded_categories (budget_id, category_id, created_at) VALUES ($1, $2, $3)`,
			budget.ID, catID, budget.CreatedAt,
		); err != nil {
			return err
		}
	}
	return nil
}

func (p *PostgresRepository) CreateBudget(ctx context.Context, budget *models.Budget) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO budgets (id, user_id, name, description, budget_type, daily_spend_limit, start_date, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8, $9)`
	if _, err := tx.ExecContext(ctx, query,
		budget.ID, budget.UserID, budget.Name, budget.Description,
		budget.BudgetType, budget.DailySpendLimit, budget.StartDate, budget.CreatedAt, budget.UpdatedAt,
	); err != nil {
		return err
	}
	if err := insertBudgetLinksTx(ctx, tx, budget); err != nil {
		return err
	}
	return tx.Commit()
}

func (p *PostgresRepository) loadBudgetIDList(ctx context.Context, query, budgetID string) ([]string, error) {
	rows, err := p.db.QueryContext(ctx, query, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (p *PostgresRepository) populateBudgetLinks(ctx context.Context, b *models.Budget) error {
	accIDs, err := p.loadBudgetIDList(ctx,
		`SELECT account_id FROM budget_accounts WHERE budget_id = $1 ORDER BY account_id ASC`, b.ID)
	if err != nil {
		return err
	}
	catIDs, err := p.loadBudgetIDList(ctx,
		`SELECT category_id FROM budget_excluded_categories WHERE budget_id = $1 ORDER BY category_id ASC`, b.ID)
	if err != nil {
		return err
	}
	b.AccountIDs = accIDs
	b.ExcludedCategoryIDs = catIDs
	return nil
}

func scanBudgetRow(scanner interface{ Scan(...interface{}) error }) (*models.Budget, error) {
	var b models.Budget
	var startDate sql.NullString
	if err := scanner.Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.BudgetType, &b.DailySpendLimit, &startDate, &b.CreatedAt, &b.UpdatedAt); err != nil {
		return nil, err
	}
	b.StartDate = nullStringPtr(startDate)
	return &b, nil
}

func (p *PostgresRepository) GetBudgetByID(ctx context.Context, userID, budgetID string) (*models.Budget, error) {
	query := `SELECT id, user_id, name, description, budget_type, daily_spend_limit, TO_CHAR(start_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM budgets WHERE id = $1 AND user_id = $2`
	b, err := scanBudgetRow(p.db.QueryRowContext(ctx, query, budgetID, userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := p.populateBudgetLinks(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (p *PostgresRepository) ListBudgetsByUserID(ctx context.Context, userID string) ([]*models.Budget, error) {
	query := `SELECT id, user_id, name, description, budget_type, daily_spend_limit, TO_CHAR(start_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM budgets WHERE user_id = $1 ORDER BY created_at ASC, id ASC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := []*models.Budget{}
	for rows.Next() {
		b, err := scanBudgetRow(rows)
		if err != nil {
			return nil, err
		}
		budgets = append(budgets, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, b := range budgets {
		if err := p.populateBudgetLinks(ctx, b); err != nil {
			return nil, err
		}
	}
	return budgets, nil
}

func (p *PostgresRepository) UpdateBudget(ctx context.Context, budget *models.Budget) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `UPDATE budgets
	          SET name = $1, description = $2, budget_type = $3, daily_spend_limit = $4, start_date = $5::date, updated_at = $6
	          WHERE id = $7 AND user_id = $8`
	res, err := tx.ExecContext(ctx, query,
		budget.Name, budget.Description, budget.BudgetType, budget.DailySpendLimit, budget.StartDate, budget.UpdatedAt, budget.ID, budget.UserID,
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM budget_accounts WHERE budget_id = $1`, budget.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM budget_excluded_categories WHERE budget_id = $1`, budget.ID); err != nil {
		return err
	}
	if err := insertBudgetLinksTx(ctx, tx, budget); err != nil {
		return err
	}
	return tx.Commit()
}

func (p *PostgresRepository) DeleteBudget(ctx context.Context, userID, budgetID string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM budgets WHERE id = $1 AND user_id = $2`, budgetID, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
