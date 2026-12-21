package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func (s *Store) UserAdvancedFeatures(ctx context.Context, userID string) (xnode.AdvancedFeatureState, error) {
	st := xnode.AdvancedFeatureState{
		UserID:             userID,
		FingerprintProfile: "off",
		Revision:           1,
	}
	var enabledAt, disabledAt, cooldownUntil sql.NullTime
	var updatedAt time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT enabled, enabled_at, disabled_at, cooldown_until, warning_ack_version,
		       fingerprint_profile, eim_nat_enabled, revision, updated_at
		FROM user_advanced_features
		WHERE user_id = $1
	`, userID).Scan(
		&st.Enabled, &enabledAt, &disabledAt, &cooldownUntil, &st.WarningAckVersion,
		&st.FingerprintProfile, &st.EIMNATEnabled, &st.Revision, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if enabledAt.Valid {
		t := enabledAt.Time.UTC()
		st.EnabledAt = &t
	}
	if disabledAt.Valid {
		t := disabledAt.Time.UTC()
		st.DisabledAt = &t
	}
	if cooldownUntil.Valid {
		t := cooldownUntil.Time.UTC()
		st.CooldownUntil = &t
	}
	st.UpdatedAt = updatedAt.UTC()
	return st, nil
}

func (s *Store) EnableAdvancedFeatures(ctx context.Context, userID string, ackVersion int, now time.Time) (xnode.AdvancedFeatureState, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	defer tx.Rollback()
	var cooldown sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT cooldown_until FROM user_advanced_features WHERE user_id = $1 FOR UPDATE`, userID).Scan(&cooldown)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return xnode.AdvancedFeatureState{}, err
	}
	if cooldown.Valid && now.Before(cooldown.Time) {
		return xnode.AdvancedFeatureState{}, &xnode.AdvancedCooldownError{Until: cooldown.Time.UTC()}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_advanced_features (user_id, enabled, enabled_at, cooldown_until, warning_ack_version, revision, updated_at)
		VALUES ($1, TRUE, $2, NULL, $3, 1, $2)
		ON CONFLICT (user_id) DO UPDATE SET
			enabled = TRUE,
			enabled_at = $2,
			cooldown_until = NULL,
			warning_ack_version = $3,
			revision = user_advanced_features.revision + 1,
			updated_at = $2
	`, userID, now.UTC(), ackVersion)
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	if err := tx.Commit(); err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	return s.UserAdvancedFeatures(ctx, userID)
}

// DisableAndResetAdvancedFeatures atomically disables advanced features, sets a
// 24-hour cooldown (when applyCooldown is true), resets fingerprint & EIM-NAT,
// and wipes xnode_member_diy and xnode_routing_plans for the user.
func (s *Store) DisableAndResetAdvancedFeatures(ctx context.Context, userID string, applyCooldown bool, now time.Time) (xnode.AdvancedFeatureState, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	defer tx.Rollback()
	var cooldownUntil *time.Time
	if applyCooldown {
		t := now.UTC().Add(24 * time.Hour)
		cooldownUntil = &t
	}
	// Lock row if present.
	var exists string
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM user_advanced_features WHERE user_id = $1 FOR UPDATE`, userID).Scan(&exists)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return xnode.AdvancedFeatureState{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_advanced_features (user_id, enabled, disabled_at, cooldown_until, fingerprint_profile, eim_nat_enabled, revision, updated_at)
		VALUES ($1, FALSE, $2, $3, 'off', FALSE, 1, $2)
		ON CONFLICT (user_id) DO UPDATE SET
			enabled = FALSE,
			disabled_at = $2,
			cooldown_until = $3,
			fingerprint_profile = 'off',
			eim_nat_enabled = FALSE,
			revision = user_advanced_features.revision + 1,
			updated_at = $2
	`, userID, now.UTC(), cooldownUntil)
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM xnode_member_diy WHERE user_id = $1`, userID); err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM xnode_routing_plans WHERE proxy_user_id IN (SELECT proxy_user_id FROM xnode_identities WHERE user_id = $1)`, userID); err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	if err := tx.Commit(); err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	return s.UserAdvancedFeatures(ctx, userID)
}

func (s *Store) ClearAdvancedCooldown(ctx context.Context, userID string, now time.Time) (xnode.AdvancedFeatureState, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_advanced_features (user_id, cooldown_until, revision, updated_at)
		VALUES ($1, NULL, 1, $2)
		ON CONFLICT (user_id) DO UPDATE SET
			cooldown_until = NULL,
			revision = user_advanced_features.revision + 1,
			updated_at = $2
	`, userID, now.UTC())
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	return s.UserAdvancedFeatures(ctx, userID)
}

func (s *Store) UpdateAdvancedNetworkSettings(ctx context.Context, userID, fingerprint string, eimNAT bool, now time.Time) (xnode.AdvancedFeatureState, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	defer tx.Rollback()
	var enabled bool
	err = tx.QueryRowContext(ctx, `SELECT enabled FROM user_advanced_features WHERE user_id = $1 FOR UPDATE`, userID).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) || !enabled {
		return xnode.AdvancedFeatureState{}, xnode.ErrAdvancedRequired
	}
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE user_advanced_features
		SET fingerprint_profile = $2, eim_nat_enabled = $3, revision = revision + 1, updated_at = $4
		WHERE user_id = $1
	`, userID, fingerprint, eimNAT, now.UTC())
	if err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	if err := tx.Commit(); err != nil {
		return xnode.AdvancedFeatureState{}, err
	}
	return s.UserAdvancedFeatures(ctx, userID)
}

func (s *Store) AllAdvancedFeatureSettings(ctx context.Context) (map[string]xnode.AdvancedFeatureState, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT user_id, enabled, fingerprint_profile, eim_nat_enabled
		FROM user_advanced_features
		WHERE enabled = TRUE
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]xnode.AdvancedFeatureState{}
	for rows.Next() {
		var st xnode.AdvancedFeatureState
		if err := rows.Scan(&st.UserID, &st.Enabled, &st.FingerprintProfile, &st.EIMNATEnabled); err != nil {
			return nil, err
		}
		out[st.UserID] = st
	}
	return out, rows.Err()
}

func (s *Store) UserCreatedAt(ctx context.Context, userID string) (time.Time, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM users WHERE id = $1`, userID).Scan(&raw); err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, raw)
}

func (s *Store) HasExistingDIY(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM xnode_member_diy WHERE user_id = $1)
		    OR EXISTS(SELECT 1 FROM xnode_routing_plans rp JOIN xnode_identities xi ON xi.proxy_user_id = rp.proxy_user_id WHERE xi.user_id = $1)
	`, userID).Scan(&exists)
	return exists, err
}
