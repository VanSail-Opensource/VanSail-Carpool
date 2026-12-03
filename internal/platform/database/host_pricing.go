package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/pricing"
)

// Host exports show the latest committed prospective rate independently of
// funding or old prepaid block bases. An unavailable rate never erases inventory.
func (s *Store) retryAttempt_HostPAYGRate(ctx context.Context, user, group string, now time.Time) (int64, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var fixed int64
	err = tx.QueryRowContext(ctx, `SELECT payg_price_minor FROM squad_product_overrides
		WHERE group_id=$1 AND billing_mode='payg' AND payg_state<>'unavailable'`, group).Scan(&fixed)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil // A retired offer has no prospective display price.
	}
	if err != nil {
		return 0, err
	}
	p, err := loadPricingPolicy(ctx, tx, "payg", group, fixed)
	if err != nil {
		return 0, err
	}
	public := fixed
	if p.DynamicEnabled && p.PurchaseMode == "DYNAMIC" {
		price, e := approvedPricingTx(ctx, tx, p, fixed, now)
		var policyError pricing.Code
		if e == nil {
			public = price
		} else if !errors.As(e, &policyError) {
			return 0, e
		} else if p.LastApprovedVersion != "" {
			e = tx.QueryRowContext(ctx, `SELECT price_minor FROM pricing_published_prices WHERE id=$1`, p.LastApprovedVersion).Scan(&public)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return 0, e
			}
		}
	}
	return public, nil
}
