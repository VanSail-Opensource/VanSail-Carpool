package database

import (
	"context"
	"database/sql"
	"math/big"
)

func usageBreakdownUnallocatedTx(ctx context.Context, tx *sql.Tx, scope usageBreakdownScope) (*big.Int, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `WITH retired AS MATERIALIZED (
 SELECT a.detail::jsonb AS info FROM audit_events a
 WHERE a.action='hourly.retired_extra_purchase' AND a.target_type='user' AND a.target_id=$1
)
SELECT COALESCE((SELECT SUM((r.info->>'unitPriceMinor')::numeric) FROM retired r
 JOIN ledger_entries l ON l.id=(r.info->>'ledgerId')
 WHERE (r.info->>'accountGeneration')::bigint=$2
 AND l.user_id=$1 AND l.kind='hourly_extra_gb' AND `+purchaseTimestampOrderSQL("l.created_at")+`>=$3
 AND `+purchaseTimestampOrderSQL("l.created_at")+`<=$4),0)::text`, scope.owner, scope.generation, purchaseTimestampOrder(scope.from), purchaseTimestampOrder(scope.to)).Scan(&raw)
	if err != nil {
		return nil, err
	}
	return usageUnsigned(raw)
}
