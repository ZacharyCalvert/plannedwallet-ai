package repository

import "database/sql"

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
