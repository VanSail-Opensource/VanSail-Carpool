package database

import (
	"context"
	"database/sql"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

// Every effective price is positive by the account/override constraints. Reject
// empty wallets without prepaid bytes before the optional pricing/policy joins;
// the exact current price predicate below remains authoritative.
const paygFundingPredicate = ` WHERE a.node_id=$1 AND b.txb_minor>=0
 AND (b.txb_minor>0 OR a.credit_bytes>0)
 AND (b.txb_minor>=` + paygFundingPrice + ` OR a.credit_bytes>0)`

// XNodePAYGFunding reads current authorization inputs without scanning periods.
// The account's validated period FK preserves existence; no counters are exposed.
func (s *Store) XNodePAYGFunding(ctx context.Context, node string) ([]xnode.PAYGFunding, error) {
	// The master indexes funding by principal and walks compiled users, not these
	// rows. Avoid forcing a sort or a merge join solely for unused row order.
	rows, err := s.db.QueryContext(ctx, paygFundingSelect+paygFundingPredicate, node)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []xnode.PAYGFunding{}
	for rows.Next() {
		item := xnode.PAYGFunding{NodeID: node}
		var started sql.NullString
		if err = rows.Scan(&item.ProxyUserID, &item.GroupID, &item.UnitPriceMinor, &item.BalanceMinor, &item.CreditBytes, &started, &item.Disabled); err != nil {
			return nil, err
		}
		if started.Valid {
			if item.CreditStartedAt, err = parseStamp(started.String); err != nil {
				return nil, err
			}
		}
		out = append(out, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// XNodePAYGFundedAccounts reads current funding candidates, never cached balances.
// Expiry stays in Go to preserve exact nanosecond timestamps on both backends.
func (s *Store) XNodePAYGFundedAccounts(ctx context.Context, node string) ([]xnode.PAYGAccount, error) {
	return s.xnodePAYGAccounts(ctx, paygSelect+paygFundingPredicate, []any{node})
}

// XNodePAYGConnectedAccounts limits observation reads to live positive counts.
// Chunks bound SQL parameters even when a node reports a large connection map.
func (s *Store) XNodePAYGConnectedAccounts(ctx context.Context, node string, ids []int64) ([]xnode.PAYGAccount, error) {
	out := []xnode.PAYGAccount{}
	for start := 0; start < len(ids); start += 128 {
		batch := ids[start:min(start+128, len(ids))]
		args := make([]any, 1, len(batch)+1)
		args[0] = node
		for _, id := range batch {
			args = append(args, id)
		}
		query := paygSelect + ` WHERE a.node_id=$1 AND a.proxy_user_id IN (` + placeholders(len(batch), 2) + `)`
		items, err := s.xnodePAYGAccounts(ctx, query, args)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
	}
	return out, nil
}

// XNodeCadenceIdentities excludes periods which cannot have a scheduled reset.
// Due times and recovery eligibility are still checked by the accounting service.
func (s *Store) XNodeCadenceIdentities(ctx context.Context) ([]xnode.Identity, error) {
	rows, err := s.db.QueryContext(ctx, xnodeIdentitySelect+` WHERE EXISTS (
	 SELECT 1 FROM xnode_periods period WHERE period.id=p.current_period_id
	 AND period.strategy NOT IN ('PAYG','NO_RESET') AND period.status<>'review') ORDER BY p.proxy_user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []xnode.Identity{}
	for rows.Next() {
		item, err := scanXNodeIdentity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// XNodeAvailability returns the same enabled flags as XNodeNodes without
// transporting encrypted node configuration on every reconciliation tick.
func (s *Store) XNodeAvailability(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM xnode_nodes WHERE enabled=1 AND retired_at IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	available := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		available[id] = true
	}
	return available, rows.Err()
}
