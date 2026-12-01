package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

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
	return checkRowsAffected(res)
}

func (p *PostgresRepository) DeleteAccountSnapshot(ctx context.Context, accountID, snapshotID string) error {
	query := `DELETE FROM account_snapshots WHERE account_id = $1 AND id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, snapshotID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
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
	return checkRowsAffected(res)
}

func (p *PostgresRepository) DeleteAccountSnapshotFlow(ctx context.Context, accountID, flowID string) error {
	query := `DELETE FROM account_snapshot_flows WHERE account_id = $1 AND id = $2`
	res, err := p.db.ExecContext(ctx, query, accountID, flowID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}
