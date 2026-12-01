package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/plannedwallet/internal/models"
)

func (p *PostgresRepository) SetCaptcha(ctx context.Context, id string, digits []byte) error {
	query := `INSERT INTO captchas (id, digits, created_at)
	          VALUES ($1, $2, NOW())
	          ON CONFLICT (id) DO UPDATE SET digits = $2, created_at = NOW()`
	_, err := p.db.ExecContext(ctx, query, id, digits)
	return err
}

func (p *PostgresRepository) GetCaptcha(ctx context.Context, id string, clear bool) ([]byte, error) {
	if clear {
		query := `DELETE FROM captchas WHERE id = $1 AND created_at >= NOW() - INTERVAL '5 minutes' RETURNING digits`
		var digits []byte
		err := p.db.QueryRowContext(ctx, query, id).Scan(&digits)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}
		return digits, nil
	}
	query := `SELECT digits FROM captchas WHERE id = $1 AND created_at >= NOW() - INTERVAL '5 minutes'`
	var digits []byte
	err := p.db.QueryRowContext(ctx, query, id).Scan(&digits)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return digits, nil
}

func (p *PostgresRepository) DeleteExpiredCaptchas(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-olderThan)
	query := `DELETE FROM captchas WHERE created_at < $1`
	res, err := p.db.ExecContext(ctx, query, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (p *PostgresRepository) GetUserSettings(ctx context.Context, userID string) (*models.UserSettings, error) {
	query := `SELECT id, user_id, settings, created_at, updated_at FROM user_settings WHERE user_id = $1`
	var s models.UserSettings
	var raw []byte
	err := p.db.QueryRowContext(ctx, query, userID).Scan(&s.ID, &s.UserID, &raw, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &s.Settings); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

func (p *PostgresRepository) UpsertUserSettings(ctx context.Context, settings *models.UserSettings) error {
	raw, err := json.Marshal(settings.Settings)
	if err != nil {
		return err
	}
	query := `INSERT INTO user_settings (id, user_id, settings, created_at, updated_at)
	          VALUES ($1, $2, $3::jsonb, $4, $5)
	          ON CONFLICT (user_id) DO UPDATE
	          SET settings = EXCLUDED.settings, updated_at = EXCLUDED.updated_at
	          RETURNING id, created_at, updated_at`
	return p.db.QueryRowContext(ctx, query, settings.ID, settings.UserID, string(raw), settings.CreatedAt, settings.UpdatedAt).
		Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
}

func (p *PostgresRepository) CreateMobileToken(ctx context.Context, token *models.MobileToken) error {
	query := `INSERT INTO mobile_tokens (id, user_id, device_hash, expires_at, revoked_at, created_at, last_used_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.db.ExecContext(ctx, query, token.ID, token.UserID, token.DeviceHash, token.ExpiresAt, token.RevokedAt, token.CreatedAt, token.LastUsedAt)
	if isUniqueViolation(err) {
		return ErrConflict
	}
	return err
}

func (p *PostgresRepository) GetMobileTokenByID(ctx context.Context, tokenID string) (*models.MobileToken, error) {
	query := `SELECT id, user_id, device_hash, expires_at, revoked_at, created_at, last_used_at
	          FROM mobile_tokens WHERE id = $1`
	var mt models.MobileToken
	err := p.db.QueryRowContext(ctx, query, tokenID).Scan(
		&mt.ID, &mt.UserID, &mt.DeviceHash, &mt.ExpiresAt, &mt.RevokedAt, &mt.CreatedAt, &mt.LastUsedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &mt, nil
}

func (p *PostgresRepository) RevokeMobileTokensByUserID(ctx context.Context, userID string, revokedAt time.Time) error {
	_, err := p.db.ExecContext(ctx, `UPDATE mobile_tokens SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL`, revokedAt, userID)
	return err
}

func (p *PostgresRepository) DeleteExpiredMobileTokens(ctx context.Context, now time.Time) (int64, error) {
	res, err := p.db.ExecContext(ctx, `DELETE FROM mobile_tokens WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
