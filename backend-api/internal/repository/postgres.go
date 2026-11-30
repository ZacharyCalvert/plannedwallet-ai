package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/plannedwallet/internal/models"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (p *PostgresRepository) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

func isForeignKeyViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23503"
	}
	return false
}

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
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateAccount(ctx context.Context, account *models.Account) error {
	query := `INSERT INTO accounts (id, admin_id, name, type, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.db.ExecContext(ctx, query, account.ID, account.AdminID, account.Name, account.Type, account.Description, account.CreatedAt, account.UpdatedAt)
	return err
}

func (p *PostgresRepository) GetAccountByID(ctx context.Context, id string) (*models.Account, error) {
	query := `SELECT id, admin_id, name, type, description, created_at, updated_at
	          FROM accounts
	          WHERE id = $1`
	row := p.db.QueryRowContext(ctx, query, id)
	var a models.Account
	if err := row.Scan(&a.ID, &a.AdminID, &a.Name, &a.Type, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (p *PostgresRepository) ListAccountsByUserID(ctx context.Context, userID string) ([]*models.Account, error) {
	query := `SELECT DISTINCT a.id, a.admin_id, a.name, a.type, a.description, a.created_at, a.updated_at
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
		var a models.Account
		if err := rows.Scan(&a.ID, &a.AdminID, &a.Name, &a.Type, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, &a)
	}
	return accounts, rows.Err()
}

func (p *PostgresRepository) UpdateAccount(ctx context.Context, accountID, name, description string, updatedAt time.Time) (*models.Account, error) {
	query := `UPDATE accounts
	          SET name = $1, description = $2, updated_at = $3
	          WHERE id = $4
	          RETURNING id, admin_id, name, type, description, created_at, updated_at`
	row := p.db.QueryRowContext(ctx, query, name, description, updatedAt, accountID)
	var a models.Account
	if err := row.Scan(&a.ID, &a.AdminID, &a.Name, &a.Type, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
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
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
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
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateCheckingRecord(ctx context.Context, record *models.CheckingRecord) error {
	query := `INSERT INTO checking_records (id, account_id, category_id, reconcile_report_id, value, date_sent, date_cleared, entity, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, $11)`
	_, err := p.db.ExecContext(ctx, query,
		record.ID,
		record.AccountID,
		record.CategoryID,
		record.ReconcileReportID,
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

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO checking_records (id, account_id, category_id, reconcile_report_id, value, date_sent, date_cleared, entity, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, $11)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range records {
		if _, err := stmt.ExecContext(ctx, r.ID, r.AccountID, r.CategoryID, r.ReconcileReportID, r.Value, r.DateSent, r.DateCleared, r.Entity, r.Description, r.CreatedAt, r.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanCheckingRecord(scanner interface{ Scan(...interface{}) error }) (*models.CheckingRecord, error) {
	var r models.CheckingRecord
	var categoryID, reconcileReportID, dateCleared sql.NullString
	err := scanner.Scan(&r.ID, &r.AccountID, &categoryID, &reconcileReportID, &r.Value, &r.DateSent, &dateCleared, &r.Entity, &r.Description, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if categoryID.Valid {
		val := categoryID.String
		r.CategoryID = &val
	}
	if reconcileReportID.Valid {
		val := reconcileReportID.String
		r.ReconcileReportID = &val
	}
	if dateCleared.Valid {
		val := dateCleared.String
		r.DateCleared = &val
	}
	return &r, nil
}

func (p *PostgresRepository) GetCheckingRecordByID(ctx context.Context, accountID, recordID string) (*models.CheckingRecord, error) {
	query := `SELECT id, account_id, category_id, reconcile_report_id, value, TO_CHAR(date_sent, 'YYYY-MM-DD'), TO_CHAR(date_cleared, 'YYYY-MM-DD'), entity, description, created_at, updated_at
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
	sb.WriteString(`SELECT id, account_id, category_id, reconcile_report_id, value, TO_CHAR(date_sent, 'YYYY-MM-DD'), TO_CHAR(date_cleared, 'YYYY-MM-DD'), entity, description, created_at, updated_at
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
	          SET category_id = $1, value = $2, date_sent = $3::date, date_cleared = $4::date, entity = $5, description = $6, updated_at = $7
	          WHERE id = $8 AND account_id = $9`
	res, err := p.db.ExecContext(ctx, query,
		record.CategoryID,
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
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteCheckingRecord(ctx context.Context, accountID, recordID string) error {
	query := `DELETE FROM checking_records WHERE id = $1 AND account_id = $2`
	res, err := p.db.ExecContext(ctx, query, recordID, accountID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateAsset(ctx context.Context, asset *models.Asset) error {
	query := `INSERT INTO assets (id, user_id, label, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, asset.ID, asset.UserID, asset.Label, asset.Description, asset.CreatedAt, asset.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAssetByID(ctx context.Context, id string) (*models.Asset, error) {
	query := `SELECT id, user_id, label, description, created_at, updated_at
	          FROM assets
	          WHERE id = $1`
	row := p.db.QueryRowContext(ctx, query, id)
	var a models.Asset
	var userID sql.NullString
	if err := row.Scan(&a.ID, &userID, &a.Label, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if userID.Valid {
		uid := userID.String
		a.UserID = &uid
	}
	return &a, nil
}

func buildAssetsQuery(userID, label *string) (string, []interface{}) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, user_id, label, description, created_at, updated_at FROM assets WHERE 1=1`)
	var args []interface{}
	paramIdx := 1
	if userID != nil && *userID != "" {
		sb.WriteString(fmt.Sprintf(" AND (user_id = $%d OR user_id IS NULL)", paramIdx))
		args = append(args, *userID)
		paramIdx++
	}
	if label != nil && *label != "" {
		sb.WriteString(fmt.Sprintf(" AND LOWER(label) = LOWER($%d)", paramIdx))
		args = append(args, *label)
	}
	sb.WriteString(" ORDER BY LOWER(label) ASC, created_at ASC")
	return sb.String(), args
}

func scanAssetRows(rows *sql.Rows) ([]*models.Asset, error) {
	var records []*models.Asset
	for rows.Next() {
		var a models.Asset
		var uid sql.NullString
		if err := rows.Scan(&a.ID, &uid, &a.Label, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		if uid.Valid {
			u := uid.String
			a.UserID = &u
		}
		records = append(records, &a)
	}
	return records, rows.Err()
}

func (p *PostgresRepository) ListAssets(ctx context.Context, userID, label *string) ([]*models.Asset, error) {
	query, args := buildAssetsQuery(userID, label)
	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAssetRows(rows)
}

func (p *PostgresRepository) UpdateAsset(ctx context.Context, asset *models.Asset) error {
	query := `UPDATE assets
	          SET label = $1, description = $2, updated_at = $3
	          WHERE id = $4`
	res, err := p.db.ExecContext(ctx, query, asset.Label, asset.Description, asset.UpdatedAt, asset.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteAsset(ctx context.Context, id string) error {
	query := `DELETE FROM assets WHERE id = $1`
	res, err := p.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateAssetValue(ctx context.Context, av *models.AssetValue) error {
	query := `INSERT INTO asset_values (id, asset_id, value, value_date, created_at, updated_at)
	          VALUES ($1, $2, $3, $4::date, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, av.ID, av.AssetID, av.Value, av.ValueDate, av.CreatedAt, av.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAssetValueByID(ctx context.Context, assetID, valueID string) (*models.AssetValue, error) {
	query := `SELECT id, asset_id, value, TO_CHAR(value_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM asset_values
	          WHERE id = $1 AND asset_id = $2`
	row := p.db.QueryRowContext(ctx, query, valueID, assetID)
	var av models.AssetValue
	if err := row.Scan(&av.ID, &av.AssetID, &av.Value, &av.ValueDate, &av.CreatedAt, &av.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &av, nil
}

func buildAssetValuesQuery(assetID string, startDate, endDate *string) (string, []interface{}) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, asset_id, value, TO_CHAR(value_date, 'YYYY-MM-DD'), created_at, updated_at FROM asset_values WHERE asset_id = $1`)
	args := []interface{}{assetID}
	paramIdx := 2
	if startDate != nil && *startDate != "" {
		sb.WriteString(fmt.Sprintf(" AND value_date >= $%d::date", paramIdx))
		args = append(args, *startDate)
		paramIdx++
	}
	if endDate != nil && *endDate != "" {
		sb.WriteString(fmt.Sprintf(" AND value_date <= $%d::date", paramIdx))
		args = append(args, *endDate)
	}
	sb.WriteString(" ORDER BY value_date DESC, created_at DESC")
	return sb.String(), args
}

func scanAssetValueRows(rows *sql.Rows) ([]*models.AssetValue, error) {
	var records []*models.AssetValue
	for rows.Next() {
		var av models.AssetValue
		if err := rows.Scan(&av.ID, &av.AssetID, &av.Value, &av.ValueDate, &av.CreatedAt, &av.UpdatedAt); err != nil {
			return nil, err
		}
		records = append(records, &av)
	}
	return records, rows.Err()
}

func (p *PostgresRepository) ListAssetValues(ctx context.Context, assetID string, startDate, endDate *string) ([]*models.AssetValue, error) {
	query, args := buildAssetValuesQuery(assetID, startDate, endDate)
	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAssetValueRows(rows)
}

func (p *PostgresRepository) UpdateAssetValue(ctx context.Context, av *models.AssetValue) error {
	query := `UPDATE asset_values
	          SET value = $1, value_date = $2::date, updated_at = $3
	          WHERE id = $4 AND asset_id = $5`
	res, err := p.db.ExecContext(ctx, query, av.Value, av.ValueDate, av.UpdatedAt, av.ID, av.AssetID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteAssetValue(ctx context.Context, assetID, valueID string) error {
	query := `DELETE FROM asset_values WHERE id = $1 AND asset_id = $2`
	res, err := p.db.ExecContext(ctx, query, valueID, assetID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) AddAccountAsset(ctx context.Context, aa *models.AccountAsset) error {
	query := `INSERT INTO account_assets (id, account_id, asset_id, quantity, asset_date, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.db.ExecContext(ctx, query, aa.ID, aa.AccountID, aa.AssetID, aa.Quantity, aa.AssetDate, aa.CreatedAt, aa.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAccountAsset(ctx context.Context, accountID, identifier string) (*models.AccountAsset, error) {
	query := `SELECT id, account_id, asset_id, quantity, TO_CHAR(asset_date, 'YYYY-MM-DD') AS asset_date, created_at, updated_at
	          FROM account_assets
	          WHERE account_id = $1 AND (asset_id = $2 OR id = $2)
	          ORDER BY asset_date DESC, created_at DESC
	          LIMIT 1`
	row := p.db.QueryRowContext(ctx, query, accountID, identifier)
	var aa models.AccountAsset
	if err := row.Scan(&aa.ID, &aa.AccountID, &aa.AssetID, &aa.Quantity, &aa.AssetDate, &aa.CreatedAt, &aa.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &aa, nil
}

func scanAccountAssetDetailRows(rows *sql.Rows) ([]*models.AccountAssetDetail, error) {
	var details []*models.AccountAssetDetail
	for rows.Next() {
		var d models.AccountAssetDetail
		var valDate sql.NullString
		var assetDate sql.NullString
		err := rows.Scan(
			&d.ID, &d.AccountID, &d.AssetID, &d.Quantity, &assetDate, &d.CreatedAt, &d.UpdatedAt,
			&d.Label, &d.Description, &d.LatestValue, &valDate,
		)
		if err != nil {
			return nil, err
		}
		if assetDate.Valid {
			d.AssetDate = assetDate.String
		}
		if valDate.Valid {
			d.LatestValueDate = valDate.String
		}
		details = append(details, &d)
	}
	return details, rows.Err()
}

func (p *PostgresRepository) ListAccountAssets(ctx context.Context, accountID string) ([]*models.AccountAssetDetail, error) {
	query := `SELECT 
	            aa.id, aa.account_id, aa.asset_id, aa.quantity,
	            TO_CHAR(aa.asset_date, 'YYYY-MM-DD') AS asset_date,
	            aa.created_at, aa.updated_at,
	            a.label, a.description,
	            COALESCE(as_of_val.value, latest_val.value, 0.0) AS latest_value,
	            COALESCE(TO_CHAR(as_of_val.value_date, 'YYYY-MM-DD'), TO_CHAR(latest_val.value_date, 'YYYY-MM-DD'), '') AS latest_value_date
	          FROM account_assets aa
	          JOIN assets a ON aa.asset_id = a.id
	          LEFT JOIN LATERAL (
	            SELECT av.value, av.value_date
	            FROM asset_values av
	            WHERE av.asset_id = aa.asset_id AND av.value_date <= aa.asset_date
	            ORDER BY av.value_date DESC, av.created_at DESC
	            LIMIT 1
	          ) as_of_val ON true
	          LEFT JOIN LATERAL (
	            SELECT av.value, av.value_date
	            FROM asset_values av
	            WHERE av.asset_id = aa.asset_id
	            ORDER BY av.value_date DESC, av.created_at DESC
	            LIMIT 1
	          ) latest_val ON true
	          WHERE aa.account_id = $1
	          ORDER BY aa.asset_date DESC, aa.created_at DESC, LOWER(a.label) ASC`
	rows, err := p.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAccountAssetDetailRows(rows)
}

func (p *PostgresRepository) UpdateAccountAsset(ctx context.Context, aa *models.AccountAsset) error {
	query := `UPDATE account_assets
	          SET quantity = $1, asset_date = $2, updated_at = $3
	          WHERE id = $4 AND account_id = $5`
	res, err := p.db.ExecContext(ctx, query, aa.Quantity, aa.AssetDate, aa.UpdatedAt, aa.ID, aa.AccountID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteAccountAsset(ctx context.Context, accountID, identifier string) error {
	query := `DELETE FROM account_assets WHERE account_id = $1 AND (asset_id = $2 OR id = $2)`
	res, err := p.db.ExecContext(ctx, query, accountID, identifier)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateAccountSnapshot(ctx context.Context, snapshot *models.AccountSnapshot) error {
	query := `INSERT INTO account_snapshots (id, account_id, value, snapshot_date, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, snapshot.ID, snapshot.AccountID, snapshot.Value, snapshot.SnapshotDate, snapshot.CreatedAt, snapshot.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAccountSnapshotByID(ctx context.Context, accountID, snapshotID string) (*models.AccountSnapshot, error) {
	query := `SELECT id, account_id, value, snapshot_date, created_at, updated_at
	          FROM account_snapshots
	          WHERE account_id = $1 AND id = $2`
	var s models.AccountSnapshot
	var snapDate time.Time
	err := p.db.QueryRowContext(ctx, query, accountID, snapshotID).Scan(
		&s.ID, &s.AccountID, &s.Value, &snapDate, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	s.SnapshotDate = snapDate.Format("2006-01-02")
	return &s, nil
}

func (p *PostgresRepository) ListAccountSnapshots(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.AccountSnapshot, error) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, account_id, value, snapshot_date, created_at, updated_at FROM account_snapshots WHERE account_id = $1`)
	args := []interface{}{accountID}
	paramIdx := 2
	if startDate != nil && *startDate != "" {
		sb.WriteString(fmt.Sprintf(" AND snapshot_date >= $%d::date", paramIdx))
		args = append(args, *startDate)
		paramIdx++
	}
	if endDate != nil && *endDate != "" {
		sb.WriteString(fmt.Sprintf(" AND snapshot_date <= $%d::date", paramIdx))
		args = append(args, *endDate)
	}
	sb.WriteString(" ORDER BY snapshot_date ASC, created_at ASC")

	rows, err := p.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.AccountSnapshot
	for rows.Next() {
		var s models.AccountSnapshot
		var snapDate time.Time
		if err := rows.Scan(&s.ID, &s.AccountID, &s.Value, &snapDate, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		s.SnapshotDate = snapDate.Format("2006-01-02")
		result = append(result, &s)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) UpdateAccountSnapshot(ctx context.Context, snapshot *models.AccountSnapshot) error {
	query := `UPDATE account_snapshots
	          SET value = $1, snapshot_date = $2, updated_at = $3
	          WHERE account_id = $4 AND id = $5`
	res, err := p.db.ExecContext(ctx, query, snapshot.Value, snapshot.SnapshotDate, snapshot.UpdatedAt, snapshot.AccountID, snapshot.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteAccountSnapshot(ctx context.Context, accountID, snapshotID string) error {
	query := `DELETE FROM account_snapshots WHERE account_id = $1 AND id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, snapshotID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreateAccountSnapshotFlow(ctx context.Context, flow *models.AccountSnapshotFlow) error {
	query := `INSERT INTO account_snapshot_flows (id, account_id, amount, flow_date, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.db.ExecContext(ctx, query, flow.ID, flow.AccountID, flow.Amount, flow.FlowDate, flow.Description, flow.CreatedAt, flow.UpdatedAt)
	return err
}

func (p *PostgresRepository) GetAccountSnapshotFlowByID(ctx context.Context, accountID, flowID string) (*models.AccountSnapshotFlow, error) {
	query := `SELECT id, account_id, amount, flow_date, description, created_at, updated_at
	          FROM account_snapshot_flows
	          WHERE account_id = $1 AND id = $2`
	var f models.AccountSnapshotFlow
	var flowDate time.Time
	err := p.db.QueryRowContext(ctx, query, accountID, flowID).Scan(
		&f.ID, &f.AccountID, &f.Amount, &flowDate, &f.Description, &f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	f.FlowDate = flowDate.Format("2006-01-02")
	return &f, nil
}

func buildListSnapshotFlowsQuery(accountID string, startDate, endDate *string) (string, []interface{}) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, account_id, amount, flow_date, description, created_at, updated_at FROM account_snapshot_flows WHERE account_id = $1`)
	args := []interface{}{accountID}
	paramIdx := 2
	if startDate != nil && *startDate != "" {
		sb.WriteString(fmt.Sprintf(" AND flow_date >= $%d::date", paramIdx))
		args = append(args, *startDate)
		paramIdx++
	}
	if endDate != nil && *endDate != "" {
		sb.WriteString(fmt.Sprintf(" AND flow_date <= $%d::date", paramIdx))
		args = append(args, *endDate)
	}
	sb.WriteString(" ORDER BY flow_date ASC, created_at ASC")
	return sb.String(), args
}

func (p *PostgresRepository) ListAccountSnapshotFlows(ctx context.Context, accountID string, startDate, endDate *string) ([]*models.AccountSnapshotFlow, error) {
	query, args := buildListSnapshotFlowsQuery(accountID, startDate, endDate)
	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.AccountSnapshotFlow
	for rows.Next() {
		var f models.AccountSnapshotFlow
		var flowDate time.Time
		if err := rows.Scan(&f.ID, &f.AccountID, &f.Amount, &flowDate, &f.Description, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		f.FlowDate = flowDate.Format("2006-01-02")
		result = append(result, &f)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) UpdateAccountSnapshotFlow(ctx context.Context, flow *models.AccountSnapshotFlow) error {
	query := `UPDATE account_snapshot_flows
	          SET amount = $1, flow_date = $2, description = $3, updated_at = $4
	          WHERE account_id = $5 AND id = $6`
	res, err := p.db.ExecContext(ctx, query, flow.Amount, flow.FlowDate, flow.Description, flow.UpdatedAt, flow.AccountID, flow.ID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) DeleteAccountSnapshotFlow(ctx context.Context, accountID, flowID string) error {
	query := `DELETE FROM account_snapshot_flows WHERE account_id = $1 AND id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, flowID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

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

func (p *PostgresRepository) CreateAssetStore(ctx context.Context, store *models.AssetStore) error {
	query := `INSERT INTO asset_stores (id, account_id, asset_id, label, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.db.ExecContext(ctx, query, store.ID, store.AccountID, store.AssetID, store.Label, store.Description, store.CreatedAt, store.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAssetStoreByAccountAndLabel(ctx context.Context, accountID, label string) (*models.AssetStore, error) {
	query := `SELECT id, account_id, asset_id, label, description, created_at, updated_at
	          FROM asset_stores
	          WHERE account_id = $1 AND LOWER(label) = LOWER($2)
	          LIMIT 1`
	row := p.db.QueryRowContext(ctx, query, accountID, strings.TrimSpace(label))
	var s models.AssetStore
	if err := row.Scan(&s.ID, &s.AccountID, &s.AssetID, &s.Label, &s.Description, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func scanAssetStoreDetail(row *sql.Row) (*models.AssetStoreDetail, error) {
	var d models.AssetStoreDetail
	var recDate, valDate sql.NullString
	err := row.Scan(
		&d.ID, &d.AccountID, &d.AssetID, &d.Label, &d.Description,
		&d.AssetLabel, &d.AssetDescription,
		&d.LatestQuantity, &recDate,
		&d.LatestValue, &valDate,
		&d.TotalValue, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if recDate.Valid {
		d.LatestRecordDate = recDate.String
	}
	if valDate.Valid {
		d.LatestValueDate = valDate.String
	}
	return &d, nil
}

func (p *PostgresRepository) GetAssetStoreByID(ctx context.Context, accountID, storeID string) (*models.AssetStoreDetail, error) {
	query := `SELECT
	            s.id, s.account_id, s.asset_id, s.label, s.description,
	            a.label, a.description,
	            COALESCE(r.quantity, 0),
	            TO_CHAR(r.record_date, 'YYYY-MM-DD'),
	            COALESCE(v.value, 0),
	            TO_CHAR(v.value_date, 'YYYY-MM-DD'),
	            COALESCE(r.quantity, 0) * COALESCE(v.value, 0),
	            s.created_at, s.updated_at
	          FROM asset_stores s
	          JOIN assets a ON a.id = s.asset_id
	          LEFT JOIN LATERAL (
	            SELECT quantity, record_date
	            FROM asset_store_records
	            WHERE asset_store_id = s.id
	            ORDER BY record_date DESC, created_at DESC
	            LIMIT 1
	          ) r ON true
	          LEFT JOIN LATERAL (
	            SELECT value, value_date
	            FROM asset_values
	            WHERE asset_id = s.asset_id
	            ORDER BY value_date DESC, created_at DESC
	            LIMIT 1
	          ) v ON true
	          WHERE s.account_id = $1 AND s.id = $2`
	return scanAssetStoreDetail(p.db.QueryRowContext(ctx, query, accountID, storeID))
}

func scanAssetStoreDetailRows(rows *sql.Rows) ([]*models.AssetStoreDetail, error) {
	list := make([]*models.AssetStoreDetail, 0)
	for rows.Next() {
		var d models.AssetStoreDetail
		var recDate, valDate sql.NullString
		err := rows.Scan(
			&d.ID, &d.AccountID, &d.AssetID, &d.Label, &d.Description,
			&d.AssetLabel, &d.AssetDescription,
			&d.LatestQuantity, &recDate,
			&d.LatestValue, &valDate,
			&d.TotalValue, &d.CreatedAt, &d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if recDate.Valid {
			d.LatestRecordDate = recDate.String
		}
		if valDate.Valid {
			d.LatestValueDate = valDate.String
		}
		list = append(list, &d)
	}
	return list, rows.Err()
}

func (p *PostgresRepository) ListAssetStores(ctx context.Context, accountID string) ([]*models.AssetStoreDetail, error) {
	query := `SELECT
	            s.id, s.account_id, s.asset_id, s.label, s.description,
	            a.label, a.description,
	            COALESCE(r.quantity, 0),
	            TO_CHAR(r.record_date, 'YYYY-MM-DD'),
	            COALESCE(v.value, 0),
	            TO_CHAR(v.value_date, 'YYYY-MM-DD'),
	            COALESCE(r.quantity, 0) * COALESCE(v.value, 0),
	            s.created_at, s.updated_at
	          FROM asset_stores s
	          JOIN assets a ON a.id = s.asset_id
	          LEFT JOIN LATERAL (
	            SELECT quantity, record_date
	            FROM asset_store_records
	            WHERE asset_store_id = s.id
	            ORDER BY record_date DESC, created_at DESC
	            LIMIT 1
	          ) r ON true
	          LEFT JOIN LATERAL (
	            SELECT value, value_date
	            FROM asset_values
	            WHERE asset_id = s.asset_id
	            ORDER BY value_date DESC, created_at DESC
	            LIMIT 1
	          ) v ON true
	          WHERE s.account_id = $1
	          ORDER BY s.label ASC, a.label ASC, s.id ASC`
	rows, err := p.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAssetStoreDetailRows(rows)
}

func (p *PostgresRepository) UpdateAssetStore(ctx context.Context, store *models.AssetStore) error {
	query := `UPDATE asset_stores
	          SET label = $1, description = $2, asset_id = $3, updated_at = $4
	          WHERE id = $5 AND account_id = $6`
	res, err := p.db.ExecContext(ctx, query, store.Label, store.Description, store.AssetID, store.UpdatedAt, store.ID, store.AccountID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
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

func (p *PostgresRepository) DeleteAssetStore(ctx context.Context, accountID, storeID string) error {
	query := `DELETE FROM asset_stores WHERE id = $1 AND account_id = $2`
	res, err := p.db.ExecContext(ctx, query, storeID, accountID)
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

func (p *PostgresRepository) CreateAssetStoreRecord(ctx context.Context, rec *models.AssetStoreRecord) error {
	query := `INSERT INTO asset_store_records (id, asset_store_id, quantity, record_date, created_at, updated_at)
	          VALUES ($1, $2, $3, $4::date, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, rec.ID, rec.AssetStoreID, rec.Quantity, rec.RecordDate, rec.CreatedAt, rec.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetAssetStoreRecordByID(ctx context.Context, storeID, recordID string) (*models.AssetStoreRecord, error) {
	query := `SELECT id, asset_store_id, quantity, TO_CHAR(record_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM asset_store_records
	          WHERE asset_store_id = $1 AND id = $2`
	row := p.db.QueryRowContext(ctx, query, storeID, recordID)
	var r models.AssetStoreRecord
	if err := row.Scan(&r.ID, &r.AssetStoreID, &r.Quantity, &r.RecordDate, &r.CreatedAt, &r.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &r, nil
}

func scanAssetStoreRecordRows(rows *sql.Rows) ([]*models.AssetStoreRecord, error) {
	list := make([]*models.AssetStoreRecord, 0)
	for rows.Next() {
		var r models.AssetStoreRecord
		if err := rows.Scan(&r.ID, &r.AssetStoreID, &r.Quantity, &r.RecordDate, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &r)
	}
	return list, rows.Err()
}

func (p *PostgresRepository) ListAssetStoreRecords(ctx context.Context, storeID string) ([]*models.AssetStoreRecord, error) {
	query := `SELECT id, asset_store_id, quantity, TO_CHAR(record_date, 'YYYY-MM-DD'), created_at, updated_at
	          FROM asset_store_records
	          WHERE asset_store_id = $1
	          ORDER BY record_date DESC, created_at DESC`
	rows, err := p.db.QueryContext(ctx, query, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAssetStoreRecordRows(rows)
}

func (p *PostgresRepository) UpdateAssetStoreRecord(ctx context.Context, rec *models.AssetStoreRecord) error {
	query := `UPDATE asset_store_records
	          SET quantity = $1, record_date = $2::date, updated_at = $3
	          WHERE id = $4 AND asset_store_id = $5`
	res, err := p.db.ExecContext(ctx, query, rec.Quantity, rec.RecordDate, rec.UpdatedAt, rec.ID, rec.AssetStoreID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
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

func (p *PostgresRepository) DeleteAssetStoreRecord(ctx context.Context, storeID, recordID string) error {
	query := `DELETE FROM asset_store_records WHERE id = $1 AND asset_store_id = $2`
	res, err := p.db.ExecContext(ctx, query, recordID, storeID)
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

func (p *PostgresRepository) GetAssetStoreTrend(ctx context.Context, storeID string) ([]models.AssetStoreTrendPoint, error) {
	query := `SELECT
	            d.trend_date,
	            COALESCE(r.quantity, 0),
	            COALESCE(v.value, 0),
	            COALESCE(r.quantity, 0) * COALESCE(v.value, 0)
	          FROM (
	            SELECT TO_CHAR(record_date, 'YYYY-MM-DD') AS trend_date FROM asset_store_records WHERE asset_store_id = $1
	            UNION
	            SELECT TO_CHAR(av.value_date, 'YYYY-MM-DD') FROM asset_values av
	            JOIN asset_stores s ON s.asset_id = av.asset_id WHERE s.id = $1
	          ) d
	          LEFT JOIN LATERAL (
	            SELECT quantity FROM asset_store_records
	            WHERE asset_store_id = $1 AND record_date <= d.trend_date::date
	            ORDER BY record_date DESC, created_at DESC LIMIT 1
	          ) r ON true
	          LEFT JOIN LATERAL (
	            SELECT av.value FROM asset_values av
	            JOIN asset_stores s ON s.asset_id = av.asset_id
	            WHERE s.id = $1 AND av.value_date <= d.trend_date::date
	            ORDER BY av.value_date DESC, av.created_at DESC LIMIT 1
	          ) v ON true
	          WHERE r.quantity IS NOT NULL AND r.quantity > 0
	          ORDER BY d.trend_date ASC`
	rows, err := p.db.QueryContext(ctx, query, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	points := make([]models.AssetStoreTrendPoint, 0)
	for rows.Next() {
		var pt models.AssetStoreTrendPoint
		if err := rows.Scan(&pt.Date, &pt.Quantity, &pt.UnitValue, &pt.TotalValue); err != nil {
			return nil, err
		}
		points = append(points, pt)
	}
	return points, rows.Err()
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
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) CreatePerspective(ctx context.Context, perspective *models.Perspective) error {
	query := `INSERT INTO perspectives (id, user_id, name, description, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := p.db.ExecContext(ctx, query, perspective.ID, perspective.UserID, perspective.Name, perspective.Description, perspective.CreatedAt, perspective.UpdatedAt)
	return err
}

func (p *PostgresRepository) GetPerspectiveByID(ctx context.Context, id string) (*models.Perspective, error) {
	query := `SELECT id, user_id, name, description, created_at, updated_at
	          FROM perspectives WHERE id = $1`
	var pers models.Perspective
	err := p.db.QueryRowContext(ctx, query, id).Scan(&pers.ID, &pers.UserID, &pers.Name, &pers.Description, &pers.CreatedAt, &pers.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &pers, nil
}

func (p *PostgresRepository) ListPerspectivesByUserID(ctx context.Context, userID string) ([]*models.Perspective, error) {
	query := `SELECT DISTINCT p.id, p.user_id, p.name, p.description, p.created_at, p.updated_at
	          FROM perspectives p
	          LEFT JOIN perspective_access pa ON p.id = pa.perspective_id
	          WHERE p.user_id = $1 OR pa.user_id = $1
	          ORDER BY p.created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.Perspective
	for rows.Next() {
		var pers models.Perspective
		if err := rows.Scan(&pers.ID, &pers.UserID, &pers.Name, &pers.Description, &pers.CreatedAt, &pers.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &pers)
	}
	if result == nil {
		result = make([]*models.Perspective, 0)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) UpdatePerspective(ctx context.Context, pers *models.Perspective) error {
	query := `UPDATE perspectives
	          SET name = $1, description = $2, updated_at = $3
	          WHERE id = $4`
	res, err := p.db.ExecContext(ctx, query, pers.Name, pers.Description, pers.UpdatedAt, pers.ID)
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

func (p *PostgresRepository) DeletePerspective(ctx context.Context, id string) error {
	query := `DELETE FROM perspectives WHERE id = $1`
	res, err := p.db.ExecContext(ctx, query, id)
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

func (p *PostgresRepository) GetPerspectiveSettings(ctx context.Context, perspectiveID string) (*models.PerspectiveSettings, error) {
	query := `SELECT id, perspective_id, show_financial_trend, show_categories, show_earmarks, calculate_average_daily_spend, track_ruined_date, custom_daily_spend, created_at, updated_at
	          FROM perspective_settings WHERE perspective_id = $1`
	var s models.PerspectiveSettings
	err := p.db.QueryRowContext(ctx, query, perspectiveID).Scan(
		&s.ID, &s.PerspectiveID, &s.ShowFinancialTrend, &s.ShowCategories, &s.ShowEarmarks,
		&s.CalculateAverageDailySpend, &s.TrackRuinedDate, &s.CustomDailySpend, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (p *PostgresRepository) UpsertPerspectiveSettings(ctx context.Context, s *models.PerspectiveSettings) error {
	query := `INSERT INTO perspective_settings (id, perspective_id, show_financial_trend, show_categories, show_earmarks, calculate_average_daily_spend, track_ruined_date, custom_daily_spend, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	          ON CONFLICT (perspective_id)
	          DO UPDATE SET show_financial_trend = EXCLUDED.show_financial_trend,
	                        show_categories = EXCLUDED.show_categories,
	                        show_earmarks = EXCLUDED.show_earmarks,
	                        calculate_average_daily_spend = EXCLUDED.calculate_average_daily_spend,
	                        track_ruined_date = EXCLUDED.track_ruined_date,
	                        custom_daily_spend = EXCLUDED.custom_daily_spend,
	                        updated_at = EXCLUDED.updated_at`
	_, err := p.db.ExecContext(ctx, query, s.ID, s.PerspectiveID, s.ShowFinancialTrend, s.ShowCategories, s.ShowEarmarks, s.CalculateAverageDailySpend, s.TrackRuinedDate, s.CustomDailySpend, s.CreatedAt, s.UpdatedAt)
	return err
}

func (p *PostgresRepository) AddPerspectiveAccount(ctx context.Context, pa *models.PerspectiveAccount) error {
	query := `INSERT INTO perspective_accounts (id, perspective_id, account_id, created_at)
	          VALUES ($1, $2, $3, $4)`
	_, err := p.db.ExecContext(ctx, query, pa.ID, pa.PerspectiveID, pa.AccountID, pa.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) RemovePerspectiveAccount(ctx context.Context, perspectiveID, accountID string) error {
	query := `DELETE FROM perspective_accounts WHERE perspective_id = $1 AND account_id = $2`
	res, err := p.db.ExecContext(ctx, query, perspectiveID, accountID)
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

func (p *PostgresRepository) ListPerspectiveAccountIDs(ctx context.Context, perspectiveID string) ([]string, error) {
	query := `SELECT account_id FROM perspective_accounts WHERE perspective_id = $1 ORDER BY created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, perspectiveID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var accID string
		if err := rows.Scan(&accID); err != nil {
			return nil, err
		}
		result = append(result, accID)
	}
	if result == nil {
		result = make([]string, 0)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) AddPerspectiveRecurringTransaction(ctx context.Context, link *models.PerspectiveRecurringTransaction) error {
	query := `INSERT INTO perspective_recurring_transactions (id, perspective_id, recurring_transaction_id, created_at)
	          VALUES ($1, $2, $3, $4)`
	_, err := p.db.ExecContext(ctx, query, link.ID, link.PerspectiveID, link.RecurringTransactionID, link.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) RemovePerspectiveRecurringTransaction(ctx context.Context, perspectiveID, recurringTransactionID string) error {
	query := `DELETE FROM perspective_recurring_transactions WHERE perspective_id = $1 AND recurring_transaction_id = $2`
	res, err := p.db.ExecContext(ctx, query, perspectiveID, recurringTransactionID)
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

func (p *PostgresRepository) ListPerspectiveRecurringTransactionIDs(ctx context.Context, perspectiveID string) ([]string, error) {
	query := `SELECT recurring_transaction_id FROM perspective_recurring_transactions WHERE perspective_id = $1 ORDER BY created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, perspectiveID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var recID string
		if err := rows.Scan(&recID); err != nil {
			return nil, err
		}
		result = append(result, recID)
	}
	if result == nil {
		result = make([]string, 0)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) GrantPerspectiveAccess(ctx context.Context, access *models.PerspectiveAccess) error {
	query := `INSERT INTO perspective_access (id, perspective_id, user_id, access_level, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          ON CONFLICT (perspective_id, user_id)
	          DO UPDATE SET access_level = EXCLUDED.access_level, updated_at = EXCLUDED.updated_at`
	_, err := p.db.ExecContext(ctx, query, access.ID, access.PerspectiveID, access.UserID, access.AccessLevel, access.CreatedAt, access.UpdatedAt)
	return err
}

func (p *PostgresRepository) GetPerspectiveAccess(ctx context.Context, perspectiveID, userID string) (*models.PerspectiveAccess, error) {
	query := `SELECT id, perspective_id, user_id, access_level, created_at, updated_at
	          FROM perspective_access WHERE perspective_id = $1 AND user_id = $2`
	var a models.PerspectiveAccess
	err := p.db.QueryRowContext(ctx, query, perspectiveID, userID).Scan(&a.ID, &a.PerspectiveID, &a.UserID, &a.AccessLevel, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (p *PostgresRepository) ListPerspectiveAccess(ctx context.Context, perspectiveID string) ([]*models.PerspectiveAccess, error) {
	query := `SELECT id, perspective_id, user_id, access_level, created_at, updated_at
	          FROM perspective_access WHERE perspective_id = $1 ORDER BY created_at ASC`
	rows, err := p.db.QueryContext(ctx, query, perspectiveID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.PerspectiveAccess
	for rows.Next() {
		var a models.PerspectiveAccess
		if err := rows.Scan(&a.ID, &a.PerspectiveID, &a.UserID, &a.AccessLevel, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &a)
	}
	if result == nil {
		result = make([]*models.PerspectiveAccess, 0)
	}
	return result, rows.Err()
}

func (p *PostgresRepository) RevokePerspectiveAccess(ctx context.Context, perspectiveID, userID string) error {
	query := `DELETE FROM perspective_access WHERE perspective_id = $1 AND user_id = $2`
	res, err := p.db.ExecContext(ctx, query, perspectiveID, userID)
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
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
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

func (p *PostgresRepository) UpdateUserPassword(ctx context.Context, userID, newPasswordHash string) error {
	res, err := p.db.ExecContext(ctx, `UPDATE users SET password_hash = $1, token_version = token_version + 1 WHERE id = $2`, newPasswordHash, userID)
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

func (p *PostgresRepository) ConsumeTOTPStep(ctx context.Context, userID string, step int64) error {
	res, err := p.db.ExecContext(ctx, `UPDATE users SET last_totp_step = $1 WHERE id = $2 AND last_totp_step < $1`, step, userID)
	if err != nil {
		return err
	}
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return ErrConflict
	}
	return nil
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

