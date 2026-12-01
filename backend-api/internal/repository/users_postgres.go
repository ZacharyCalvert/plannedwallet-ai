package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/plannedwallet/internal/models"
)

func (p *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	tv := user.TokenVersion
	if tv <= 0 {
		tv = 1
	}
	query := `INSERT INTO users (id, username, email, password_hash, totp_secret, token_version, last_totp_step, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := p.db.ExecContext(ctx, query, user.ID, user.Username, user.Email, user.PasswordHash, user.TOTPSecret, tv, user.LastTOTPStep, user.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	user.TokenVersion = tv
	return nil
}

func (p *PostgresRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, totp_secret, token_version, last_totp_step, created_at
	          FROM users
	          WHERE LOWER(username) = LOWER($1)`
	row := p.db.QueryRowContext(ctx, query, username)
	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.TOTPSecret, &u.TokenVersion, &u.LastTOTPStep, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (p *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, totp_secret, token_version, last_totp_step, created_at
	          FROM users
	          WHERE LOWER(email) = LOWER($1)`
	row := p.db.QueryRowContext(ctx, query, email)
	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.TOTPSecret, &u.TokenVersion, &u.LastTOTPStep, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (p *PostgresRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, totp_secret, token_version, last_totp_step, created_at
	          FROM users
	          WHERE id = $1`
	row := p.db.QueryRowContext(ctx, query, id)
	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.TOTPSecret, &u.TokenVersion, &u.LastTOTPStep, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (p *PostgresRepository) DeleteUser(ctx context.Context, id string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) UpdateUserPassword(ctx context.Context, userID, newPasswordHash string) error {
	res, err := p.db.ExecContext(ctx, `UPDATE users SET password_hash = $1, token_version = token_version + 1 WHERE id = $2`, newPasswordHash, userID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (p *PostgresRepository) ConsumeTOTPStep(ctx context.Context, userID string, step int64) error {
	res, err := p.db.ExecContext(ctx, `UPDATE users SET last_totp_step = $1 WHERE id = $2 AND last_totp_step < $1`, step, userID)
	if err != nil {
		return err
	}
	return checkRowsAffectedOr(res, ErrConflict)
}

func (p *PostgresRepository) CreateSubscription(ctx context.Context, sub *models.Subscription) error {
	query := `INSERT INTO subscriptions (id, user_id, paid_date, subscriber_ends, created_at, updated_at)
	          VALUES ($1, $2, $3::date, $4::date, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, sub.ID, sub.UserID, sub.PaidDate, sub.SubscriberEnds, sub.CreatedAt, sub.UpdatedAt)
	if err != nil {
		if isForeignKeyViolation(err) {
			return ErrNotFound
		}
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetSubscriptionByID(ctx context.Context, id string) (*models.Subscription, error) {
	query := `SELECT id, user_id, TO_CHAR(paid_date, 'YYYY-MM-DD'), TO_CHAR(subscriber_ends, 'YYYY-MM-DD'), created_at, updated_at
	          FROM subscriptions
	          WHERE id = $1`
	var s models.Subscription
	err := p.db.QueryRowContext(ctx, query, id).Scan(&s.ID, &s.UserID, &s.PaidDate, &s.SubscriberEnds, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (p *PostgresRepository) ListSubscriptionsByUserID(ctx context.Context, userID string) ([]*models.Subscription, error) {
	query := `SELECT id, user_id, TO_CHAR(paid_date, 'YYYY-MM-DD'), TO_CHAR(subscriber_ends, 'YYYY-MM-DD'), created_at, updated_at
	          FROM subscriptions
	          WHERE user_id = $1
	          ORDER BY subscriber_ends DESC, created_at DESC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSubscriptionRows(rows)
}

func scanSubscriptionRows(rows *sql.Rows) ([]*models.Subscription, error) {
	result := make([]*models.Subscription, 0)
	for rows.Next() {
		var s models.Subscription
		if err := rows.Scan(&s.ID, &s.UserID, &s.PaidDate, &s.SubscriberEnds, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &s)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) IsUserSubscriber(ctx context.Context, userID string) (bool, error) {
	query := `SELECT EXISTS (
		SELECT 1 FROM subscriptions
		WHERE user_id = $1 AND subscriber_ends >= CURRENT_DATE
	)`
	var isSub bool
	err := p.db.QueryRowContext(ctx, query, userID).Scan(&isSub)
	if err != nil {
		return false, err
	}
	return isSub, nil
}

func (p *PostgresRepository) DeleteSubscription(ctx context.Context, id string) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
