package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type staleDebit struct {
	referenceID string
	userID      string
	amount      int64
}

func compensateStaleTrafficResetsTx(ctx context.Context, tx *sql.Tx, now time.Time) error {
	rows, err := tx.QueryContext(ctx, `SELECT operation.id,debit.user_id,-debit.delta_txb_minor
		FROM maintenance_operation_candidates candidate
		JOIN provider_operations operation ON operation.id=candidate.id AND operation.kind='purchase_traffic_reset'
		JOIN ledger_entries debit ON debit.kind='traffic_reset_debit' AND debit.reference_id=operation.id
		WHERE debit.delta_txb_minor<0 AND NOT EXISTS (SELECT 1 FROM ledger_entries compensation
			WHERE compensation.kind='traffic_reset_compensation' AND compensation.reference_id=operation.id)`)
	if err != nil {
		return fmt.Errorf("load stale traffic reset debits: %w", err)
	}
	debits, err := collectStaleDebits(rows)
	if err != nil {
		return err
	}
	for _, debit := range debits {
		balance, changeErr := changeBalanceTx(ctx, tx, debit.userID, debit.amount, now)
		if changeErr != nil {
			return fmt.Errorf("refund stale traffic reset: %w", changeErr)
		}
		if _, changeErr = insertLedgerTx(ctx, tx, debit.userID, debit.amount, balance,
			"traffic_reset_compensation", debit.referenceID, "stale traffic reset compensation", now); changeErr != nil {
			return changeErr
		}
	}
	return nil
}

func collectStaleDebits(rows *sql.Rows) ([]staleDebit, error) {
	defer func() { _ = rows.Close() }()
	result := make([]staleDebit, 0)
	for rows.Next() {
		var debit staleDebit
		if err := rows.Scan(&debit.referenceID, &debit.userID, &debit.amount); err != nil {
			return nil, err
		}
		result = append(result, debit)
	}
	return result, rows.Err()
}
