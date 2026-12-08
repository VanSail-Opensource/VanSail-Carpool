-- +goose Up
-- Preserve full feature access (Around TX and Activity) for every member who
-- has ever consumed TXB through any member feature, and backfill existing
-- spenders whose preferences were previously cleared or gated off.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION "preference_visibility_after_transition_fn"() RETURNS trigger LANGUAGE plpgsql AS $vansail$
BEGIN
UPDATE user_preferences SET show_activity=0
  WHERE user_id=NEW.user_id
    AND NOT EXISTS (SELECT 1 FROM xnode_payg_accounts WHERE user_id=NEW.user_id AND purchased_bytes>0)
    AND NOT EXISTS (
      SELECT 1 FROM ledger_entries
      WHERE user_id=NEW.user_id AND delta_txb_minor<0
        AND kind IN ('purchase_debit','purchase_addon_debit','automatic_renewal','payg_gb','hourly_charge','hourly_extra_gb','traffic_reset_debit','emby_setup_debit','ip_lookup','ip_lookup_refresh','activity_bet_stake','activity_draw_fee','activity_raffle_fee')
    )
    AND NOT EXISTS (
    SELECT 1 FROM purchases WHERE user_id=NEW.user_id AND status='active'
      AND vansail_timestamp(valid_from)<=vansail_timestamp(NEW.updated_at)
      AND vansail_timestamp(valid_until)>vansail_timestamp(NEW.updated_at)
  );
IF TG_OP='DELETE' THEN RETURN OLD; END IF;
RETURN NEW;
END;
$vansail$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION "preference_visibility_before_purchase_fn"() RETURNS trigger LANGUAGE plpgsql AS $vansail$
BEGIN
UPDATE user_preferences SET show_activity=0
  WHERE user_id=NEW.user_id
    AND NOT EXISTS (SELECT 1 FROM xnode_payg_accounts WHERE user_id=NEW.user_id AND purchased_bytes>0)
    AND NOT EXISTS (
      SELECT 1 FROM ledger_entries
      WHERE user_id=NEW.user_id AND delta_txb_minor<0
        AND kind IN ('purchase_debit','purchase_addon_debit','automatic_renewal','payg_gb','hourly_charge','hourly_extra_gb','traffic_reset_debit','emby_setup_debit','ip_lookup','ip_lookup_refresh','activity_bet_stake','activity_draw_fee','activity_raffle_fee')
    )
    AND NOT EXISTS (
    SELECT 1 FROM purchases WHERE user_id=NEW.user_id AND status='active'
      AND vansail_timestamp(valid_from)<=vansail_timestamp(NEW.created_at)
      AND vansail_timestamp(valid_until)>vansail_timestamp(NEW.created_at)
  );
IF TG_OP='DELETE' THEN RETURN OLD; END IF;
RETURN NEW;
END;
$vansail$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION "preference_visibility_before_transition_fn"() RETURNS trigger LANGUAGE plpgsql AS $vansail$
BEGIN
UPDATE user_preferences SET show_activity=0
  WHERE user_id=NEW.user_id
    AND NOT EXISTS (SELECT 1 FROM xnode_payg_accounts WHERE user_id=NEW.user_id AND purchased_bytes>0)
    AND NOT EXISTS (
      SELECT 1 FROM ledger_entries
      WHERE user_id=NEW.user_id AND delta_txb_minor<0
        AND kind IN ('purchase_debit','purchase_addon_debit','automatic_renewal','payg_gb','hourly_charge','hourly_extra_gb','traffic_reset_debit','emby_setup_debit','ip_lookup','ip_lookup_refresh','activity_bet_stake','activity_draw_fee','activity_raffle_fee')
    )
    AND NOT EXISTS (
    SELECT 1 FROM purchases WHERE user_id=NEW.user_id AND status='active'
      AND vansail_timestamp(valid_from)<=vansail_timestamp(NEW.updated_at)
      AND vansail_timestamp(valid_until)>vansail_timestamp(NEW.updated_at)
  );
IF TG_OP='DELETE' THEN RETURN OLD; END IF;
RETURN NEW;
END;
$vansail$;
-- +goose StatementEnd

INSERT INTO user_preferences(user_id, show_around_tx, show_activity)
SELECT u.id, 1, 1
FROM users u
WHERE EXISTS (
  SELECT 1 FROM ledger_entries l
  WHERE l.user_id = u.id
    AND l.delta_txb_minor < 0
    AND l.kind IN ('purchase_debit','purchase_addon_debit','automatic_renewal','payg_gb','hourly_charge','hourly_extra_gb','traffic_reset_debit','emby_setup_debit','ip_lookup','ip_lookup_refresh','activity_bet_stake','activity_draw_fee','activity_raffle_fee')
)
ON CONFLICT(user_id) DO UPDATE
  SET show_around_tx = 1,
      show_activity = CASE WHEN user_preferences.show_around_tx = 0 THEN 1 ELSE user_preferences.show_activity END;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'VanSail migrations are forward-only'; END $$;
-- +goose StatementEnd
