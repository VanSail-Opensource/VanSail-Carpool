#!/usr/bin/env bash
# The hosted migration and business-contract runners use the shipped Compose configuration.
set -euo pipefail
[[ ${GITHUB_ACTIONS:-} == true ]] || { echo 'Hosted CI only' >&2; exit 1; }
umask 077
mkdir -p deploy/postgres/secrets
for role in postgres application migration monitoring; do
  openssl rand -hex 32 > "deploy/postgres/secrets/${role}_password"
  chmod 0444 "deploy/postgres/secrets/${role}_password"
done
config=deploy/postgres/secrets/pgbackrest_config
pass=$(openssl rand -hex 32)
sed "s/REPLACE_WITH_INDEPENDENT_RECOVERY_SECRET/$pass/" deploy/postgres/pgbackrest.conf.example > "$config"
chmod 0444 "$config"

docker compose config --quiet
docker compose up -d --build --wait
docker compose exec -T postgres sh /opt/vansail/verify.sh
docker compose exec -T --user postgres postgres pgbackrest --config=/run/secrets/pgbackrest_config --stanza=vansail stanza-create
