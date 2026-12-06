-- Run with psql -X -f deploy/postgres/trim-retired.sql. Supply -v apply=true to commit.
-- Preview and apply share the same predicates and one serializable snapshot.
\set ON_ERROR_STOP on
\if :{?apply}
\else
  \set apply false
\endif
\if :apply
  BEGIN ISOLATION LEVEL SERIALIZABLE;
  \set action 'DELETE FROM'
  \set disable_groups 'UPDATE xnode_groups SET enabled=0,updated_at=vansail_now()'
\else
  BEGIN ISOLATION LEVEL SERIALIZABLE READ ONLY;
  \set action 'SELECT count(*) AS matched FROM'
  \set disable_groups 'SELECT count(*) AS matched FROM xnode_groups'
\endif
SET LOCAL search_path TO pg_catalog, public;
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '30s';

-- Only final retirement revokes enrollment permanently. Disabled, draining,
-- offline and renamed nodes keep all configuration and replay state.
\set retired 'SELECT id FROM xnode_nodes WHERE retired_at IS NOT NULL AND enabled=0 AND token_hash IS NULL'

\echo groups losing their last permanently retired binding
:disable_groups
WHERE enabled<>0
  AND EXISTS (SELECT 1 FROM xnode_group_bindings b WHERE b.group_id=xnode_groups.id AND b.node_id IN (:retired))
  AND NOT EXISTS (SELECT 1 FROM xnode_group_bindings b WHERE b.group_id=xnode_groups.id AND b.node_id NOT IN (:retired));

\echo xnode_group_bindings
:action xnode_group_bindings WHERE node_id IN (:retired);
\echo xnode_service_bindings
:action xnode_service_bindings WHERE node_id IN (:retired);
\echo xnode_customizations
:action xnode_customizations WHERE node_id IN (:retired);

-- Delete DDNS targets before endpoints to respect composite foreign keys.
\echo xnode_ddns_hosts
:action xnode_ddns_hosts WHERE node_id IN (:retired);
\echo xnode_ddns_jobs
:action xnode_ddns_jobs WHERE node_id IN (:retired);
\echo xnode_endpoints
:action xnode_endpoints WHERE node_id IN (:retired);

\echo xnode_ddns_changes with finalized operations
:action xnode_ddns_changes AS change
WHERE node_id IN (:retired) AND phase IN ('settled','obsolete')
  AND EXISTS (SELECT 1 FROM provider_operations op
              WHERE op.id=change.operation_id AND op.status IN ('succeeded','compensated')
                AND NOT EXISTS (SELECT 1 FROM provider_operation_items item WHERE item.operation_id=op.id
                                AND item.status NOT IN ('succeeded','compensated')));

-- Firewall member ordinals are identities in historical audience bitmaps.
-- Individual sequence counters are disposable only after that member is inactive.
\echo xnode_firewall_cursors
:action xnode_firewall_cursors AS c
WHERE node_id IN (:retired) AND NOT EXISTS
  (SELECT 1 FROM xnode_firewall_members m WHERE m.node_id=c.node_id AND m.active<>0);

-- Outage observation and its policy were retired. Events, recipient history,
-- granted extensions and their independently queued fulfillment stay intact.
\echo node_compensation_node_state
:action node_compensation_node_state;
\echo node_compensation_config
:action node_compensation_config;

COMMIT;
