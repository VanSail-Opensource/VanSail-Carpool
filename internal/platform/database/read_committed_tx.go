package database

import (
	"context"
	"database/sql"
)

// All callbacks are private SQL-only mutations; rollback precedes any retry.
func readCommittedTransaction[T any](ctx context.Context, s *Store, action func(*sql.Tx) (T, error)) (T, error) {
	for retry := 0; ; retry++ {
		value, err := readCommittedAttempt(ctx, s.db, action)
		if !s.retryTransaction(ctx, err, retry) {
			return value, err
		}
	}
}

func readCommittedAttempt[T any](ctx context.Context, db *sql.DB, action func(*sql.Tx) (T, error)) (T, error) {
	var zero T
	// Each statement after explicit row locks must observe earlier committed writes
	// under Read Committed isolation, even if session defaults differ.
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	value, err := action(tx)
	if err != nil {
		return zero, err
	}
	if err = tx.Commit(); err != nil {
		return zero, err
	}
	return value, nil
}
