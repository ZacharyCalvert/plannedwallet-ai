package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func scanCategory(scanner interface{ Scan(...interface{}) error }) (*models.Category, error) {
	var c models.Category
	var userID sql.NullString
	if err := scanner.Scan(&c.ID, &userID, &c.Name, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	if userID.Valid {
		uid := userID.String
		c.UserID = &uid
	}
	return &c, nil
}

func (p *PostgresRepository) CreateCategory(ctx context.Context, category *models.Category) error {
	query := `INSERT INTO categories (id, user_id, name, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := p.db.ExecContext(ctx, query,
		category.ID, category.UserID, category.Name, category.CreatedAt, category.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetCategoryByID(ctx context.Context, id string) (*models.Category, error) {
	query := `SELECT id, user_id, name, created_at, updated_at FROM categories WHERE id = $1`
	c, err := scanCategory(p.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (p *PostgresRepository) ListCategoriesForUser(ctx context.Context, userID string) ([]*models.Category, error) {
	query := `SELECT c.id, c.user_id, c.name, c.created_at, c.updated_at
	          FROM categories c
	          WHERE c.user_id IS NULL
	             OR c.user_id = $1
	             OR c.id IN (
	                 SELECT cr.category_id
	                 FROM checking_records cr
	                 JOIN accounts a ON a.id = cr.account_id
	                 LEFT JOIN account_access aa ON aa.account_id = a.id AND aa.user_id = $1
	                 WHERE cr.category_id IS NOT NULL
	                   AND (a.admin_id = $1 OR aa.user_id = $1)
	             )
	          ORDER BY (c.user_id IS NOT NULL) ASC, LOWER(c.name) ASC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*models.Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) DeleteCategory(ctx context.Context, id string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
