package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func scanBudgetLedgerRow(scanner interface{ Scan(...interface{}) error }) (*models.BudgetLedgerEntry, error) {
	var e models.BudgetLedgerEntry
	var srcAccID, catID sql.NullString
	if err := scanner.Scan(
		&e.ID, &e.BudgetID, &srcAccID, &catID, &e.Amount, &e.EntryDate,
		&e.Entity, &e.Description, &e.CreatedAt, &e.UpdatedAt,
	); err != nil {
		return nil, err
	}
	e.SourceAccountID = nullStringPtr(srcAccID)
	e.CategoryID = nullStringPtr(catID)
	return &e, nil
}

func (p *PostgresRepository) CreateBudgetLedgerEntry(ctx context.Context, entry *models.BudgetLedgerEntry) error {
	query := `INSERT INTO budget_ledger_entries
	          (id, budget_id, source_account_id, category_id, amount, entry_date, entity, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8, $9, $10)`
	_, err := p.db.ExecContext(ctx, query,
		entry.ID, entry.BudgetID, entry.SourceAccountID, entry.CategoryID,
		entry.Amount, entry.EntryDate, entry.Entity, entry.Description, entry.CreatedAt, entry.UpdatedAt,
	)
	return err
}

func (p *PostgresRepository) GetBudgetLedgerEntryByID(ctx context.Context, budgetID, entryID string) (*models.BudgetLedgerEntry, error) {
	query := `SELECT id, budget_id, source_account_id, category_id, amount, TO_CHAR(entry_date, 'YYYY-MM-DD'),
	                 entity, description, created_at, updated_at
	          FROM budget_ledger_entries
	          WHERE id = $1 AND budget_id = $2`
	e, err := scanBudgetLedgerRow(p.db.QueryRowContext(ctx, query, entryID, budgetID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return e, nil
}

func (p *PostgresRepository) ListBudgetLedgerEntries(ctx context.Context, budgetID string) ([]*models.BudgetLedgerEntry, error) {
	query := `SELECT id, budget_id, source_account_id, category_id, amount, TO_CHAR(entry_date, 'YYYY-MM-DD'),
	                 entity, description, created_at, updated_at
	          FROM budget_ledger_entries
	          WHERE budget_id = $1
	          ORDER BY entry_date DESC, created_at DESC, id ASC`
	rows, err := p.db.QueryContext(ctx, query, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []*models.BudgetLedgerEntry{}
	for rows.Next() {
		e, err := scanBudgetLedgerRow(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (p *PostgresRepository) UpdateBudgetLedgerEntry(ctx context.Context, entry *models.BudgetLedgerEntry) error {
	query := `UPDATE budget_ledger_entries
	          SET source_account_id = $1, category_id = $2, amount = $3, entry_date = $4::date,
	              entity = $5, description = $6, updated_at = $7
	          WHERE id = $8 AND budget_id = $9`
	res, err := p.db.ExecContext(ctx, query,
		entry.SourceAccountID, entry.CategoryID, entry.Amount, entry.EntryDate,
		entry.Entity, entry.Description, entry.UpdatedAt, entry.ID, entry.BudgetID,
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
	return nil
}

func (p *PostgresRepository) DeleteBudgetLedgerEntry(ctx context.Context, budgetID, entryID string) error {
	res, err := p.db.ExecContext(ctx,
		`DELETE FROM budget_ledger_entries WHERE id = $1 AND budget_id = $2`, entryID, budgetID)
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
