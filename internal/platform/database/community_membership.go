package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

// UpdateCommunityMembership records one observed Telegram space without
// replacing independent evidence for the other space or changing onboarding.
func (s *Store) UpdateCommunityMembership(ctx context.Context, userID, space string, joined bool) (model.User, error) {
	var column string
	switch space {
	case "group":
		column = "group_joined"
	case "channel":
		column = "channel_joined"
	default:
		return model.User{}, ErrConflict
	}
	user, err := scanUser(s.db.QueryRowContext(ctx, `UPDATE users SET `+column+`=$1,updated_at=$2 WHERE id=$3 RETURNING `+userColumns,
		boolInt(joined), stamp(time.Now().UTC()), userID))
	if err != nil {
		return model.User{}, fmt.Errorf("update community membership: %w", err)
	}
	return user, nil
}

// HasActiveCombo retains the public compatibility name for member eligibility:
// a current active combo, any actual PAYG purchase, or any historical member
// TXB consumption debit grants full member feature and community access.
// An account, positive wallet or free unbilled traffic alone does not qualify.
func (s *Store) HasActiveCombo(ctx context.Context, userID string, now time.Time) (bool, error) {
	if strings.TrimSpace(userID) == "" {
		return false, ErrConflict
	}
	eligible, err := memberEligibility(ctx, s.db, userID, now)
	if err != nil {
		return false, fmt.Errorf("check member community access: %w", err)
	}
	return eligible, nil
}

// HasPaidTraffic reports durable paid-access evidence for the member shell.
// It intentionally ignores the current balance and active windows: a member who
// purchased a combo, PAYG traffic, hourly enrollment, or consumed TXB on any
// member feature is not new again after access expires or wallet reaches zero.
func (s *Store) HasPaidTraffic(ctx context.Context, userID string, generation int64) (bool, error) {
	if strings.TrimSpace(userID) == "" {
		return false, ErrConflict
	}
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM purchases WHERE user_id=$1
		UNION ALL
		SELECT 1 FROM xnode_payg_accounts WHERE user_id=$1 AND (purchased_bytes>0 OR credit_bytes>0)
		UNION ALL
		SELECT 1 FROM hourly_enrollments WHERE owner_id=$1 AND account_generation=$2
		UNION ALL
		SELECT 1 FROM ledger_entries WHERE user_id=$1 AND delta_txb_minor<0 AND kind IN(`+memberConsumptionKindsSQL+`))`, userID, generation).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check paid traffic access: %w", err)
	}
	return exists, nil
}

// Preserve exact nanosecond boundaries when retained RFC3339Nano strings use
// different fractional widths. Paid PAYG or any TXB consumption qualifies independently.
func memberEligibility(ctx context.Context, reader purchaseSquadQueryer, userID string, now time.Time) (bool, error) {
	lower, upper := purchaseWindowCandidateBounds(now)
	rows, err := reader.QueryContext(ctx, `SELECT valid_from,valid_until FROM purchases
		WHERE user_id=$1 AND status='active' AND valid_from<$2 AND valid_until>$3
		UNION ALL SELECT NULL::text,NULL::text WHERE EXISTS(
			SELECT 1 FROM xnode_payg_accounts WHERE user_id=$1 AND purchased_bytes>0)
		UNION ALL SELECT NULL::text,NULL::text WHERE EXISTS(
			SELECT 1 FROM ledger_entries WHERE user_id=$1 AND delta_txb_minor<0 AND kind IN(`+memberConsumptionKindsSQL+`))`, userID, upper, lower)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var from, until sql.NullString
		if err := rows.Scan(&from, &until); err != nil {
			return false, err
		}
		if !from.Valid && !until.Valid {
			return true, nil
		}
		start, err := parseStamp(from.String)
		if err != nil {
			return false, err
		}
		end, err := parseStamp(until.String)
		if err != nil {
			return false, err
		}
		if !now.Before(start) && now.Before(end) {
			return true, nil
		}
	}
	return false, rows.Err()
}
