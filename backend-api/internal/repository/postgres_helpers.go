package repository

import (
	"database/sql"

	"github.com/lib/pq"
)

// checkRowsAffectedOr verifies at least one row was affected, returning errIfZero otherwise.
func checkRowsAffectedOr(res sql.Result, errIfZero error) error {
	cnt, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if cnt == 0 {
		return errIfZero
	}
	return nil
}

// checkRowsAffected verifies at least one row was affected, returning ErrNotFound otherwise.
func checkRowsAffected(res sql.Result) error {
	return checkRowsAffectedOr(res, ErrNotFound)
}

// mapPgUniqueError maps PostgreSQL unique constraint violations (SQLSTATE 23505) to ErrConflict.
func mapPgUniqueError(err error) error {
	if err == nil {
		return nil
	}
	if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
		return ErrConflict
	}
	return err
}
