package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/squadprofile"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

// SaveSquadProduct upserts only non-default local merchandising. Restoring all
// defaults removes the row so unedited upstream squads consume no local space.
func (s *Store) retryAttempt_SaveSquadProduct(ctx context.Context, input SquadProductInput) (model.SquadProduct, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.SquadProduct{}, err
	}
	defer tx.Rollback()
	product, err := saveSquadProductTx(ctx, tx, input, time.Now().UTC())
	if err != nil {
		return model.SquadProduct{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.SquadProduct{}, err
	}
	return product, nil
}

func saveSquadProductTx(ctx context.Context, tx *sql.Tx, input SquadProductInput, now time.Time) (model.SquadProduct, error) {
	uuid := strings.TrimSpace(input.GroupID)
	if input.PAYGState == "" {
		input.PAYGState = "normal"
		if existing, err := scanSquad(tx.QueryRowContext(ctx, squadSelect+` WHERE group_id=$1`, uuid)); err == nil {
			input.PAYGState = existing.PAYGState
		} else if !errors.Is(err, ErrNotFound) {
			return model.SquadProduct{}, err
		}
	}
	if input.PAYGState != "normal" && input.PAYGState != "hidden" && input.PAYGState != "unavailable" {
		return model.SquadProduct{}, ErrConflict
	}
	if input.BillingMode == "" {
		input.BillingMode = "combo"
	}
	if (input.BillingMode != "combo" && input.BillingMode != "payg") || input.PAYGPriceTXBMinor < 0 || (input.BillingMode == "payg" && input.PAYGPriceTXBMinor == 0) {
		return model.SquadProduct{}, ErrConflict
	}
	if uuid == "" || !input.UpstreamPresent {
		return model.SquadProduct{}, ErrNotFound
	}
	var featuresJSON any
	if input.Features != nil {
		features, normalizeErr := squadprofile.NormalizeFeatures(input.Features)
		if normalizeErr != nil {
			return model.SquadProduct{}, normalizeErr
		}
		encoded, marshalErr := json.Marshal(features)
		if marshalErr != nil {
			return model.SquadProduct{}, fmt.Errorf("encode squad features: %w", marshalErr)
		}
		featuresJSON = string(encoded)
	}
	if input.BillingMode == "combo" && input.PAYGState == "normal" && input.PAYGPriceTXBMinor == 0 && strings.TrimSpace(input.Description) == "" && input.PriceTXBMinor == 0 && !input.Visible && input.StockLimit == nil && input.Profile == nil && len(input.Features) == 0 && !input.ActivationRequired && strings.TrimSpace(input.ActivationCode) == "" && !input.DedicatedIP {
		result, err := tx.ExecContext(ctx, `DELETE FROM squad_product_overrides WHERE group_id=$1 AND ($2=1 OR features_json IS NULL OR features_json='[]')`, uuid, boolInt(input.Features != nil))
		if err != nil {
			return model.SquadProduct{}, fmt.Errorf("remove default squad override: %w", err)
		}
		deleted, err := result.RowsAffected()
		if err != nil {
			return model.SquadProduct{}, err
		}
		if deleted != 0 {
			return virtualSquad(input, now), nil
		}
		if _, err = scanSquad(tx.QueryRowContext(ctx, squadSelect+` WHERE group_id=$1`, uuid)); errors.Is(err, ErrNotFound) {
			return virtualSquad(input, now), nil
		} else if err != nil {
			return model.SquadProduct{}, err
		}
	}
	var profileJSON any
	if input.Profile != nil {
		normalized, normalizeErr := squadprofile.Normalize(input.Profile)
		if normalizeErr != nil {
			return model.SquadProduct{}, normalizeErr
		}
		encoded, marshalErr := json.Marshal(normalized)
		if marshalErr != nil {
			return model.SquadProduct{}, fmt.Errorf("encode squad profile: %w", marshalErr)
		}
		profileJSON = string(encoded)
	}
	hash, err := activationHashTx(ctx, tx, uuid, input.ActivationRequired, input.ActivationCode)
	if err != nil {
		return model.SquadProduct{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO squad_product_overrides(group_id,description,profile_json,price_txb_minor,visible,stock_limit,activation_required,activation_code_hash,created_at,updated_at,billing_mode,payg_price_minor,payg_state,features_json,dedicated_ip)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) ON CONFLICT(group_id) DO UPDATE SET description=excluded.description,profile_json=excluded.profile_json,price_txb_minor=excluded.price_txb_minor,visible=excluded.visible,stock_limit=excluded.stock_limit,activation_required=excluded.activation_required,activation_code_hash=excluded.activation_code_hash,updated_at=excluded.updated_at,billing_mode=excluded.billing_mode,payg_price_minor=excluded.payg_price_minor,payg_state=excluded.payg_state,features_json=COALESCE(excluded.features_json,squad_product_overrides.features_json),dedicated_ip=excluded.dedicated_ip`,
		uuid, strings.TrimSpace(input.Description), profileJSON, input.PriceTXBMinor, boolInt(input.Visible), input.StockLimit, boolInt(input.ActivationRequired), hash, stamp(now), stamp(now), input.BillingMode, input.PAYGPriceTXBMinor, input.PAYGState, featuresJSON, boolInt(input.DedicatedIP))
	if err != nil {
		return model.SquadProduct{}, fmt.Errorf("save squad override: %w", err)
	}
	product, err := scanSquad(tx.QueryRowContext(ctx, squadSelect+` WHERE group_id=$1`, uuid))
	if err != nil {
		return model.SquadProduct{}, err
	}
	product.Name = input.Name
	return product, nil
}

func virtualSquad(input SquadProductInput, now time.Time) model.SquadProduct {
	return model.SquadProduct{ID: input.GroupID, GroupID: input.GroupID, Name: input.Name, BillingMode: "combo",
		Description: strings.TrimSpace(input.Description), PriceTXBMinor: input.PriceTXBMinor, Price: model.TXBMoney(input.PriceTXBMinor),
		Profile: input.Profile, Visible: input.Visible, UpstreamPresent: true, StockLimit: input.StockLimit, ActivationRequired: input.ActivationRequired,
		DedicatedIP:     input.DedicatedIP,
		AccessibleNodes: []model.CatalogNode{}, CreatedAt: now, UpdatedAt: now}
}

// SquadProductByGroupID resolves a persisted local override.
func (s *Store) SquadProductByGroupID(ctx context.Context, uuid string) (model.SquadProduct, error) {
	return scanSquad(s.db.QueryRowContext(ctx, squadSelect+` WHERE group_id=$1`, uuid))
}

// SquadProductByID treats the public product ID as the upstream UUID.
func (s *Store) SquadProductByID(ctx context.Context, id string) (model.SquadProduct, error) {
	return s.SquadProductByGroupID(ctx, id)
}

// ImportSquad returns the live upstream identity overlaid with local data. It
// deliberately performs no persistence.
func (s *Store) ImportSquad(ctx context.Context, proxySquadUUID, name string) (model.SquadProduct, error) {
	product, err := s.SquadProductByGroupID(ctx, proxySquadUUID)
	if errors.Is(err, ErrNotFound) {
		return virtualSquad(SquadProductInput{GroupID: proxySquadUUID, Name: name, UpstreamPresent: true}, time.Now().UTC()), nil
	}
	if err != nil {
		return model.SquadProduct{}, err
	}
	product.Name = name
	return product, nil
}

// ListSquadProductOverrides loads merchandising without derived stock counts.
// Compilation, inventory and exports must use this bounded-cost read.
func (s *Store) ListSquadProductOverrides(ctx context.Context, visibleOnly bool) ([]model.SquadProduct, error) {
	query := squadSelect
	if visibleOnly {
		query += ` WHERE visible=1`
	}
	query += ` ORDER BY group_id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list squad overrides: %w", err)
	}
	defer func() { _ = rows.Close() }()
	products := make([]model.SquadProduct, 0)
	for rows.Next() {
		product, scanErr := scanSquad(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func activationHashTx(ctx context.Context, tx *sql.Tx, uuid string, required bool, code string) (any, error) {
	if !required {
		return nil, nil
	}
	code = strings.TrimSpace(code)
	if code != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash squad activation code: %w", err)
		}
		return string(hash), nil
	}
	var existing sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT activation_code_hash FROM squad_product_overrides WHERE group_id=$1`, uuid).Scan(&existing); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load squad activation code: %w", err)
	}
	if !existing.Valid || existing.String == "" {
		return nil, ErrActivationCodeRequired
	}
	return existing.String, nil
}
