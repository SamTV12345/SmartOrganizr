// Package mysqltx runs several changes as one.
package mysqltx

import (
	"context"
	"database/sql"
	"errors"
)

// Run commits if do returns no error, otherwise nothing has changed.
func Run(ctx context.Context, db *sql.DB, do func(tx *sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		// After a commit this does nothing; after a panic it frees the connection.
		if problem := tx.Rollback(); problem != nil && !errors.Is(problem, sql.ErrTxDone) {
			err = errors.Join(err, problem)
		}
	}()
	if err := do(tx); err != nil {
		return err
	}
	return tx.Commit()
}
