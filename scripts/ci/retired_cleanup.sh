#!/usr/bin/env bash
# Exercise operator cleanup against a disposable copy of the shipped schema.
set -euo pipefail
[[ ${GITHUB_ACTIONS:-} == true ]] || { echo 'Hosted CI only' >&2; exit 1; }
container=${1:?embedded rehearsal container required}
name=ci_retired_cleanup
pg=(docker exec -i -e PGHOST=/var/lib/postgresql/socket "$container")
sql=("${pg[@]}" psql -X -qAt -U postgres -d "$name" -v ON_ERROR_STOP=1)

"${pg[@]}" createdb -U postgres "$name"
trap '"${pg[@]}" dropdb -U postgres "$name"' EXIT
"${pg[@]}" pg_dump -U postgres --schema-only vansail | "${sql[@]}"
"${sql[@]}" <<'SQL'
INSERT INTO xnode_configs(id,name,document_cipher,created_at,updated_at)
VALUES('config','Config','fixture',vansail_now(),vansail_now());
INSERT INTO xnode_nodes(id,name,enabled,config_id,settings_cipher,created_at,updated_at)
SELECT name,name,0,'config','fixture',vansail_now(),vansail_now()
FROM unnest(ARRAY['active','disabled','removing','retired']) name;
INSERT INTO xnode_groups(id,name,enabled,created_at,updated_at)
SELECT name,name,1,vansail_now(),vansail_now() FROM unnest(ARRAY['single','shared']) name;
INSERT INTO xnode_group_bindings VALUES ('single','retired','proxy'),('shared','retired','proxy'),('shared','active','proxy');
UPDATE xnode_nodes SET enabled=1 WHERE id='active';
UPDATE xnode_nodes SET removing_at=vansail_now() WHERE id='removing';
UPDATE xnode_nodes SET retired_at=vansail_now() WHERE id='retired';
INSERT INTO xnode_firewall_members(node_id,active) VALUES ('retired',0);
INSERT INTO xnode_firewall_cursors SELECT id,'namespace',1 FROM xnode_nodes;
INSERT INTO xnode_report_cursors(agent_id,node_id,updated_at) VALUES ('agent','retired',vansail_now());
INSERT INTO users(id,telegram_id,created_at,updated_at) VALUES ('keeper',1,vansail_now(),vansail_now());
INSERT INTO provider_operations(id,actor_user_id,kind,idempotency_key,request_fingerprint,status,created_at,updated_at)
SELECT status,'keeper','xnode_ddns_update',status,repeat('x',16),status,vansail_now(),vansail_now()
FROM unnest(ARRAY['succeeded','pending_review']) status;
INSERT INTO xnode_ddns_changes(node_id,job_id,agent_id,event_id,generation,sequence,observed_at,operation_id,phase)
SELECT 'retired',id,'agent',id,'1','1',vansail_now(),id,'obsolete' FROM provider_operations;
INSERT INTO audit_events(id,action,target_type,target_id,created_at) VALUES ('fact','xnode.node_removed','xnode_node','retired',vansail_now());
SQL

run_cleanup() { "${sql[@]}" "$@" < deploy/postgres/trim-retired.sql; }
run_cleanup
[[ $("${sql[@]}" -c 'SELECT count(*) FROM xnode_firewall_cursors') == 4 ]]
[[ $("${sql[@]}" -c 'SELECT count(*) FROM xnode_group_bindings') == 3 ]]
for pass in 1 2; do
  run_cleanup -v apply=true
  [[ $("${sql[@]}" -c "SELECT string_agg(node_id,',' ORDER BY node_id) FROM xnode_firewall_cursors") == active,disabled,removing ]]
  [[ $("${sql[@]}" -c "SELECT string_agg(id||'='||enabled,',' ORDER BY id) FROM xnode_groups") == shared=1,single=0 ]]
  [[ $("${sql[@]}" -c 'SELECT node_id FROM xnode_group_bindings') == active ]]
  [[ $("${sql[@]}" -c 'SELECT operation_id FROM xnode_ddns_changes') == pending_review ]]
  [[ $("${sql[@]}" -c 'SELECT count(*) FROM provider_operations') == 2 ]]
  [[ $("${sql[@]}" -c 'SELECT node_id FROM xnode_report_cursors') == retired ]]
  [[ $("${sql[@]}" -c "SELECT count(*) FROM xnode_firewall_members WHERE active=0 AND node_id='retired'") == 1 ]]
  [[ $("${sql[@]}" -c "SELECT count(*) FROM audit_events WHERE id='fact'") == 1 ]]
done
