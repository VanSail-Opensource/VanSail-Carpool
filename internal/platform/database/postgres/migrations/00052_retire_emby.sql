-- +goose Up
-- Keep a financial review record for charged, unfinished setups. The ledger
-- already identifies each attempt. Credentials, usernames and library choices
-- have no place in the retirement record.
LOCK TABLE emby_accounts IN ACCESS EXCLUSIVE MODE;
INSERT INTO audit_events(id,actor_user_id,action,target_type,target_id,detail,created_at)
SELECT 'retired-emby-setup:'||id,NULL,'commerce.retired_setup','user',user_id,
 json_build_object('referenceId',id||':'||setup_attempt,'priceMinor',setup_price_txb_minor,
  'previousStatus',status,'createAttempted',create_attempted=1,
  'remoteIdRecorded',COALESCE(remote_user_id,'')<>'')::text,vansail_now()
FROM emby_accounts WHERE setup_price_txb_minor>0 AND refunded_at IS NULL
 AND status IN ('queued','provisioning','pending_review');

-- Both the original provisioner and generic retries can own queued work.
-- Follow retries of retired jobs, including retries of an earlier retry.
CREATE TEMP TABLE retired_emby_operations(id TEXT COLLATE "C" PRIMARY KEY) ON COMMIT DROP;
INSERT INTO retired_emby_operations(id)
WITH RECURSIVE retired(id) AS (
 SELECT op.id FROM provider_operations op
 WHERE op.kind IN ('emby_setup','emby_preferences','emby_password','emby_provision_retry')
 OR (op.kind='outbox_retry' AND EXISTS (
  SELECT 1 FROM provider_operation_items item JOIN outbox_jobs job ON job.id=item.target_id
  WHERE item.operation_id=op.id AND item.target_type='outbox_job' AND job.kind='emby_provision_account'))
 UNION
 SELECT retry.id FROM retired r
 JOIN outbox_jobs job ON job.kind='provider_operation' AND job.payload::jsonb->>'operationId'=r.id
 JOIN provider_operation_items item ON item.target_type='outbox_job' AND item.target_id=job.id
 JOIN provider_operations retry ON retry.id=item.operation_id AND retry.kind='outbox_retry'
) SELECT id FROM retired;

-- The previous worker committed the individual result before its parent.
-- Recover an already proven single-item outcome without reopening the job.
UPDATE provider_operations op
 SET status=item.status,provider_reference=item.provider_reference,error_code=item.error_code,
     result_json=item.result_json,completed_at=item.completed_at,updated_at=vansail_now()
 FROM provider_operation_items item
 WHERE op.id IN (SELECT id FROM retired_emby_operations)
 AND op.kind IN ('emby_setup','emby_preferences','emby_password','emby_provision_retry')
 AND op.status='processing' AND op.attempt_started_at IS NOT NULL
 AND item.operation_id=op.id AND item.item_key='emby'
 AND item.target_type=CASE WHEN op.kind='emby_provision_retry' THEN 'emby_account' ELSE 'emby_user' END
 AND item.status IN ('succeeded','compensated','failed') AND item.completed_at IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM provider_operation_items other
                WHERE other.operation_id=op.id AND other.item_key<>item.item_key);

UPDATE provider_operation_items
 SET status='failed',error_code='FEATURE_RETIRED',completed_at=vansail_now(),updated_at=vansail_now()
 WHERE operation_id IN (SELECT id FROM retired_emby_operations)
 AND status IN ('queued','processing','pending_review');
UPDATE provider_operations
 SET status='failed',error_code='FEATURE_RETIRED',completed_at=vansail_now(),updated_at=vansail_now()
 WHERE id IN (SELECT id FROM retired_emby_operations)
 AND status IN ('queued','processing','pending_review','partial');

-- Jobs may contain sealed passwords even after completion.
DELETE FROM outbox_jobs WHERE kind='emby_provision_account'
 OR (kind='provider_operation' AND payload::jsonb->>'operationId' IN (SELECT id FROM retired_emby_operations));
-- A purge held solely for the retired integration can return to normal
-- admission. Leave failed jobs failed: fresh evidence and the current owner
-- generation must still authorize the ordinary scheduler to requeue one.
UPDATE outbox_jobs SET last_error='account_purge_dependency_retired',updated_at=vansail_now()
WHERE kind='account_purge' AND (
 last_error IN ('review_required: account purge has an uncertain Emby creation',
                'handle outbox kind account_purge: review_required: account purge has an uncertain Emby creation',
                'account_purge_emby_creation_pending',
                'handle outbox kind account_purge: account_purge_emby_creation_pending')
 OR starts_with(last_error,'account_purge_emby_delete_pending')
 OR starts_with(last_error,'handle outbox kind account_purge: account_purge_emby_delete_pending'));
DELETE FROM settings WHERE key LIKE 'emby.%';
DROP INDEX emby_setup_open_operation_idx;
DROP TABLE emby_account_disabled_folders;
DROP TABLE emby_accounts;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
