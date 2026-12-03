package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

const paygSelectHead = `SELECT a.proxy_user_id,a.user_id,a.group_id,a.node_id,a.period_id,`
const paygFundingPrice = `CASE WHEN pricing.dynamic_enabled=1 AND pricing.purchase_pricing_mode='DYNAMIC' THEN a.unit_price_minor ELSE COALESCE(NULLIF(o.payg_price_minor,0),a.unit_price_minor) END`
const paygDisabled = `(COALESCE(o.payg_state,'normal')='unavailable' OR COALESCE(prefs.payg_enabled,1)=0 OR EXISTS(SELECT 1 FROM user_disabled_payg_squads disabled WHERE disabled.user_id=a.user_id AND disabled.group_id=a.group_id))`
const paygFundingFields = paygFundingPrice + `,b.txb_minor,a.credit_bytes,a.credit_started_at,` + paygDisabled
const paygMembershipJoins = ` FROM xnode_payg_accounts a JOIN balances b ON b.user_id=a.user_id
 LEFT JOIN user_preferences prefs ON prefs.user_id=a.user_id LEFT JOIN squad_product_overrides o ON o.group_id=a.group_id`
const paygFundingJoins = paygMembershipJoins + ` LEFT JOIN pricing_product_settings pricing ON pricing.product_type='payg' AND pricing.product_id=a.group_id`
const paygSelect = paygSelectHead + `a.purchased_bytes,p.used_bytes,` + paygFundingFields + paygFundingJoins + ` JOIN xnode_periods p ON p.id=a.period_id`

// The renewal path needs neither historical counters nor owner/period IDs.
// Keep the authorization expressions shared with the accounting projection.
const paygFundingSelect = `SELECT a.proxy_user_id,a.group_id,` + paygFundingFields + paygFundingJoins

func scanPAYG(row rowScanner) (xnode.PAYGAccount, error) {
	var a xnode.PAYGAccount
	var started sql.NullString
	err := row.Scan(&a.ProxyUserID, &a.UserID, &a.GroupID, &a.NodeID, &a.PeriodID, &a.PurchasedBytes, &a.UsedBytes, &a.UnitPriceMinor, &a.BalanceMinor, &a.CreditBytes, &started, &a.Disabled)
	if errors.Is(err, sql.ErrNoRows) {
		err = xnode.ErrNotFound
	}
	if err == nil && started.Valid {
		a.CreditStartedAt, err = parseStamp(started.String)
	}
	return a, err
}

func (s *Store) XNodePAYGAccount(ctx context.Context, id int64) (xnode.PAYGAccount, error) {
	return scanPAYG(s.db.QueryRowContext(ctx, paygSelect+` WHERE a.proxy_user_id=$1`, id))
}

func (s *Store) XNodePAYGAccounts(ctx context.Context, user, node string) ([]xnode.PAYGAccount, error) {
	query := paygSelect + ` WHERE 1=1`
	args := []any{}
	if user != "" {
		query += fmt.Sprintf(" AND a.user_id=$%d", len(args)+1)

		args = append(args, user)
	}
	if node != "" {
		query += fmt.Sprintf(" AND a.node_id=$%d", len(args)+1)

		args = append(args, node)
	}
	return s.xnodePAYGAccounts(ctx, query, args)
}

func (s *Store) xnodePAYGAccounts(ctx context.Context, query string, args []any) ([]xnode.PAYGAccount, error) {
	rows, err := s.db.QueryContext(ctx, query+` ORDER BY a.user_id,a.proxy_user_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []xnode.PAYGAccount{}
	for rows.Next() {
		a, e := scanPAYG(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) retryAttempt_SaveXNodePAYGAccount(ctx context.Context, a xnode.PAYGAccount) error {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockNativeMemberIdentityTx(ctx, tx, a.UserID, a.AccountGeneration, true); err != nil {
		return err
	}
	// Registration is admission; delayed traffic ingestion keeps its separate
	// accounting path and can still record evidence after removal starts.
	var admitting bool
	if err = tx.QueryRowContext(ctx, `SELECT removing_at IS NULL AND retired_at IS NULL FROM xnode_nodes WHERE id=$1 FOR KEY SHARE`, a.NodeID).Scan(&admitting); err != nil {
		return err
	}
	if !admitting {
		return xnode.ErrConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO xnode_payg_accounts(proxy_user_id,user_id,group_id,node_id,period_id,unit_price_minor) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(user_id,group_id,node_id) DO NOTHING`, a.ProxyUserID, a.UserID, a.GroupID, a.NodeID, a.PeriodID, a.UnitPriceMinor)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO xnode_period_nodes(period_id,node_id) VALUES($1,$2) ON CONFLICT(period_id,node_id) DO NOTHING`, a.PeriodID, a.NodeID); err != nil {
		return err
	}
	return tx.Commit()
}

// XNodePAYGMemberships reads the node/owner inventory without joining history,
// loading credit timestamps or evaluating prices. Period existence is an FK.
func (s *Store) XNodePAYGMemberships(ctx context.Context, user, node string) ([]xnode.PAYGMembership, error) {
	query := paygSelectHead + paygDisabled + paygMembershipJoins + " WHERE 1=1"
	var args []any
	if user != "" {
		args = append(args, user)
		query += " AND a.user_id=$1"
	}
	if node != "" {
		args = append(args, node)
		query += fmt.Sprintf(" AND a.node_id=$%d", len(args))
	}
	rows, err := s.db.QueryContext(ctx, query+" ORDER BY a.user_id,a.proxy_user_id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []xnode.PAYGMembership
	for rows.Next() {
		var m xnode.PAYGMembership
		if err = rows.Scan(&m.ProxyUserID, &m.UserID, &m.GroupID, &m.NodeID, &m.PeriodID, &m.Disabled); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}
