package postgres

import (
	"io/fs"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestRetireEmbyPreservesChargedAttemptsAndRemovesCredentials(t *testing.T) {
	ctx, db := multiplierFixture(t)
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithDisableGlobalRegistry(true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, 51); err != nil {
		t.Fatal(err)
	}
	const at = "2026-11-01T00:00:00Z"
	queries := []string{
		`INSERT INTO settings(key,value,updated_at,encrypted) VALUES
		 ('emby.base_url','sealed-url',$1,1),('emby.api_token','sealed-token',$1,1),
		 ('emby.setup_price_txb','10',$1,0),('unrelated.setting','preserved',$1,0)`,
		`INSERT INTO emby_accounts(id,user_id,base_username,setup_price_txb_minor,status,password_ciphertext,create_attempted,created_at,updated_at)
		 VALUES('old-account','retirement-owner','member',100,'pending_review','sealed-password',1,$1,$1)`,
		`INSERT INTO ledger_entries(id,user_id,delta_txb_minor,balance_after,kind,reference_id,created_at)
		 VALUES('old-setup-charge','retirement-owner',-100,1134,'emby_setup_debit','old-account:1',$1)`,
		`UPDATE balances SET txb_minor=1134,updated_at=$1 WHERE user_id='retirement-owner'`,
		`INSERT INTO provider_operations(id,actor_user_id,kind,idempotency_key,request_fingerprint,status,created_at,updated_at)
		 SELECT id,'retirement-owner',kind,id,repeat('a',16),status,$1,$1 FROM (VALUES
		 ('old-setup','emby_setup','pending_review'),('old-password','emby_password','succeeded'),
		 ('old-retry','outbox_retry','queued'),('nested-retry','outbox_retry','queued'),
		 ('recorded-item','emby_preferences','processing'),('other-command','payment_create','queued')) records(id,kind,status)`,
		`INSERT INTO outbox_jobs(id,kind,payload,status,available_at,created_at,updated_at)
		 SELECT 'job-'||id,'provider_operation',json_build_object('operationId',id,'sealedTarget','sealed')::text,
		 CASE WHEN status='succeeded' THEN 'done' ELSE 'pending' END,$1,$1,$1
		 FROM provider_operations WHERE id IN ('old-setup','old-password','old-retry','nested-retry','other-command')`,
		`INSERT INTO outbox_jobs(id,kind,payload,available_at,created_at,updated_at)
		 VALUES('legacy-work','emby_provision_account','{"accountId":"old-account"}',$1,$1,$1)`,
		`INSERT INTO provider_operation_items(operation_id,item_key,target_type,target_id,created_at,updated_at)
		 VALUES('old-retry','retry','outbox_job','legacy-work',$1,$1),
		 ('nested-retry','retry','outbox_job','job-old-retry',$1,$1)`,
		`UPDATE provider_operations SET attempt_started_at=$1,attempts=1 WHERE id='recorded-item'`,
		`INSERT INTO provider_operation_items(operation_id,item_key,target_type,target_id,status,
		  attempt_started_at,completed_at,created_at,updated_at)
		 VALUES('recorded-item','emby','emby_user','retirement-owner','succeeded',$1,$1,$1,$1)`,
		`INSERT INTO outbox_jobs(id,kind,payload,status,last_error,available_at,created_at,updated_at)
		 VALUES('old-purge','account_purge','{"userId":"retirement-owner","generation":7}','failed',
		  'handle outbox kind account_purge: review_required: account purge has an uncertain Emby creation',$1,$1,$1),
		  ('other-purge','account_purge','{"userId":"another","generation":7}','failed',
		  'handle outbox kind account_purge: review_required: unrelated provider evidence',$1,$1,$1)`,
	}
	for i, query := range queries {
		if _, err = db.ExecContext(ctx, query, at); err != nil {
			t.Fatalf("seed media retirement %d: %v", i, err)
		}
	}
	if _, err = provider.UpTo(ctx, 52); err != nil {
		t.Fatal(err)
	}
	checks := []string{
		`SELECT to_regclass('emby_accounts') IS NULL AND to_regclass('emby_account_disabled_folders') IS NULL
		 AND to_regclass('emby_setup_open_operation_idx') IS NULL`,
		`SELECT NOT EXISTS(SELECT 1 FROM settings WHERE key LIKE 'emby.%')
		 AND EXISTS(SELECT 1 FROM settings WHERE key='unrelated.setting' AND value='preserved')`,
		`SELECT NOT EXISTS(SELECT 1 FROM outbox_jobs WHERE id IN
		 ('legacy-work','job-old-setup','job-old-password','job-old-retry','job-nested-retry'))
		 AND EXISTS(SELECT 1 FROM outbox_jobs WHERE id='job-other-command' AND status='pending')`,
		`SELECT count(*)=3 FROM provider_operations WHERE id IN ('old-setup','old-retry','nested-retry')
		 AND status='failed' AND error_code='FEATURE_RETIRED'`,
		`SELECT count(*)=2 FROM provider_operation_items WHERE operation_id IN ('old-retry','nested-retry')
		 AND status='failed' AND error_code='FEATURE_RETIRED'`,
		`SELECT status='succeeded' AND error_code='' FROM provider_operations WHERE id='old-password'`,
		`SELECT detail::jsonb=jsonb_build_object('referenceId','old-account:1','priceMinor',100,'previousStatus',
		 'pending_review','createAttempted',true,'remoteIdRecorded',false)
		 FROM audit_events WHERE id='retired-emby-setup:old-account' AND target_id='retirement-owner'`,
		`SELECT txb_minor=1134 FROM balances WHERE user_id='retirement-owner'`,
		`SELECT count(*)=1 AND min(delta_txb_minor)=-100 AND min(balance_after)=1134
		 FROM ledger_entries WHERE reference_id='old-account:1'`,
		`SELECT status='succeeded' AND completed_at='2026-11-01T00:00:00Z' FROM provider_operations
		 WHERE id='recorded-item'`,
		`SELECT status='failed' AND last_error='account_purge_dependency_retired' FROM outbox_jobs WHERE id='old-purge'`,
		`SELECT status='failed' AND last_error='handle outbox kind account_purge: review_required: unrelated provider evidence'
		 FROM outbox_jobs WHERE id='other-purge'`,
	}
	for i, query := range checks {
		var ok bool
		if err = db.QueryRowContext(ctx, query).Scan(&ok); err != nil || !ok {
			t.Fatalf("media retirement invariant %d: got %t, %v", i, ok, err)
		}
	}
}
