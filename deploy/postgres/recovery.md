# PostgreSQL recovery operations

For the selected [embedded layout](../embedded/README.md), PostgreSQL and
pgBackRest are installed in the application image. Use its recovery overlay and
config (socket `/var/lib/postgresql/socket`, OS user `txcarpool`, UID 10001).
Stop the whole application container before restoring to a new database volume;
start with its offline overlay for verification before enabling `serve`. The
commands below apply to both layouts after selecting the correct container,
configuration and database OS owner. Missing embedded password files are
recreated through local peer authentication; preserve CONFIG_MASTER_KEY separately.

`Dockerfile` adds pgBackRest to the official PostgreSQL 18 image.
`compose.recovery.yml` overlays `compose.yml` with continuous WAL archiving and
a separate repository volume. `pgbackrest.conf.example` configures AES-256-CBC
repository encryption; copy it to the protected `secrets/pgbackrest_config`,
replace the passphrase and grant the container PostgreSQL user read access.
Use the same private-parent/readable-file policy as the database secrets.
Never commit this configuration or print the passphrase in command output.

Start with both Compose files and the `postgres` profile. Run these commands as
the PostgreSQL OS user inside the database container:

```sh
pgbackrest --config=/run/secrets/pgbackrest_config --stanza=vansail stanza-create
pgbackrest --config=/run/secrets/pgbackrest_config --stanza=vansail check
pgbackrest --config=/run/secrets/pgbackrest_config --stanza=vansail --type=full backup
pgbackrest --config=/run/secrets/pgbackrest_config --stanza=vansail info
```

Schedule one full backup weekly and one differential backup daily using the host
scheduler, with an exclusive host lock around backup/check/expire commands.
Retain at least two full backup chains; configure longer retention from the
actual recovery requirement. pgBackRest retains the required WAL with each
chain. Monitor the repository filesystem, PostgreSQL volume and archive errors;
alert below 20% free space, on any archive failure, and if the newest successful
backup exceeds 26 hours. Test restoration after configuration/version changes.
Archive timeout is 60 seconds; an RPO claim also requires measured successful
archive latency and working storage. A local Docker volume alone is not off-site
protection. `pgbackrest-s3.conf.example` adds an independently encrypted S3
repository; validate credentials, retention and restore against the selected
provider before production use. Cloudflare R2 has not been selected or validated.

Keep a separately secured recovery bundle containing the exact application
image digest, schema version, bootstrap configuration, CONFIG_MASTER_KEY and
repository credentials. Access to a database backup without its original
CONFIG_MASTER_KEY does not recover encrypted application secrets. Preserve secured recovery fingerprints and the original failed database independently
until recovery is accepted.

## Offline restore

1. Block authoritative ingress at the load balancer/proxy. Stop the application,
   scheduler, outbox and X-Node master; verify their processes are stopped.
   Preserve running agent processes and their state directories; avoid agent
   restarts, upgrades or re-enrollment before reconciliation. Preserve provider
   callbacks using the reviewed ingress mechanism. Never restore into a database
   used by active workers.
2. Preserve the failed database and its WAL. Select a backup with `info`, secure
   the verification evidence, and create a **new** PostgreSQL volume/deployment.
   Do not use `--delta` against the only surviving production volume.
3. With the new PostgreSQL server stopped and its fresh PGDATA owned by postgres,
   run pgBackRest restore as the PostgreSQL OS user. Use `--type=immediate` for
   the base backup's earliest consistent state, or `--type=time --target=...`
   for a reviewed timestamp. A tested named restore point can use
   `--type=name --target=...`. Set `--target-action=promote` only for the chosen
   recovery target. Mount the encrypted repository and its configuration.
4. Start the isolated database. Check recovery has completed and inspect server
   errors. Run `db-schema verify`, then `db-schema fingerprint` and compare its sha256 against secured evidence with the original CONFIG_MASTER_KEY. For
   PITR, compare evidence captured at the selected point, then reconcile effects
   after it. Verify balances/ledger, sessions, encrypted settings, cursors,
   periods, usage and outbox state before starting application workers.
5. After verifying the recovery evidence, run
   `db-schema invalidate-restored-ai-tokens` against the **restored database**
   using its migration-role connection. A physical backup, earlier WAL target or
   raw disk snapshot can contain grants the member later revoked or renewed.
   The command clears all restored AI assisted control tokens. It requires a
   promoted database and holds the same exclusive ownership lock as the panel.
   Older schemas without the token table pass this step automatically.
   Keep ingress closed until the command succeeds. Members can then issue a new
   one-time code in the Mini App. Ordinary application and database restarts
   preserve active delegations.
6. Reconcile uncertain provider effects with their supported APIs. Reconcile
   surviving unacknowledged traffic under its original agent/boot/report identities
   and the restored cursors, using the existing authenticated commit-before-ACK
   path. Preserve and reconcile legacy durable traffic journals and the separate
   durable command/byte-credit obligations. Re-establish backup archiving on the
   promoted timeline and take a fresh full backup before normal traffic resumes.

Current X-Node traffic reports are **volatile until committed by the master**:
the current boot's bounded memory queue survives a connection loss, not an agent
process restart. Queue overflow can also lose uncommitted samples during an
extended outage. Preserving agent state files does not persist that queue.
Pre-upgrade traffic journals and durable command/byte-credit records have their
own recovery contracts; their durability does not make current raw traffic
restart-safe. See the [pinned traffic protocol](../../reference/Upstream/X-Node/protocol.md#volatile-boot-traffic-streams).

An ACK retires a traffic report on the agent. A database restored to an earlier
point can therefore lack previously acknowledged reports that are no longer
available for replay; preserve the failed database/WAL and reconciliation
evidence. Retain surviving committed accounting and available gap/loss evidence.
Do not invent missing bytes, advance a cursor for an uncommitted report, or rewrite
settled financial facts to hide a gap. The pinned settlement policy uses surviving
committed usage and can accept underbilling or larger refunds after traffic loss.

Logical `.dump` exports are administrative snapshots produced by `pg_dump` and
listed through the existing backup API. They omit AI assisted token rows and
the pg_stat_statements extension, which contains monitoring data and requires
administrator extension ownership. Restore
with PostgreSQL 18 `pg_restore --exit-on-error --no-owner --no-acl` as the migration
role into a separate empty database owned by that role. As recovery administrator,
create pg_stat_statements and restore the application's schema USAGE, table DML,
sequence USAGE/SELECT and migration-role default privileges from `init.sh` in the
new database. Verify both schema ownership and application-role access. The live API
refuses PostgreSQL archive upload and file-swap restore. A completed archive
record proves creation/structural inspection only; successful restore drills are
separate operational evidence.

Hosted CI runs `scripts/ci/postgresql_recovery.sh` with synthetic financial,
session, encrypted configuration and X-Node journal fixtures. It restores an
encrypted physical backup into two fresh isolated volumes and verifies both base
recovery and a named PITR target, verifying the authoritative hashes and clearing
a restored delegation on each target. The same
pipeline restores an administrative logical export. Live recovery readiness
still requires the selected production storage and recovery bundle.

Upstream: [pgBackRest guide](https://pgbackrest.org/user-guide.html),
[PostgreSQL PITR](https://www.postgresql.org/docs/18/continuous-archiving.html).
