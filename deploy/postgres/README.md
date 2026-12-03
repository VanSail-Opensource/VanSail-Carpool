# PostgreSQL infrastructure

The selected application deployment now runs PostgreSQL inside the
[1 GiB application container](../embedded/README.md). This separate-service
profile remains available for isolated CI, recovery drills and external database
deployments. Never run both server layouts against the same data volume.

See [recovery operations](recovery.md) for the pgBackRest image, encrypted local
and S3 repository examples, offline restore, retention and hosted recovery drills.

This opt-in Compose project starts PostgreSQL independently. It does not switch
the application database. PostgreSQL 18 stores its versioned PGDATA below the
volume mounted at `/var/lib/postgresql`, per the official image contract.

1. Create `secrets/` with mode 0700. Generate three different passwords into
   `postgres_password`, `application_password`, and `migration_password`, mode
   0444 inside that private directory. Compose file secrets are bind mounts;
   PostgreSQL's container OS user must be able to read them. The 0700 parent
   protects them on the host. These files are ignored by Git. Use managed Docker
   secrets or a secret manager in production.
2. Run `docker compose -f deploy/postgres/compose.yml --profile postgres up -d`.
3. Check health and authenticate using the application role from a container
   joined to `vansail-postgres_database`. No database port is published.

`init.sh` runs only for an empty volume. The application role has DML rights and
sequence use; the migration role owns schema changes. Neither is a superuser.
Physical backup/WAL operations run as the database OS owner in the recovery
integration rather than handing superuser credentials to the application.

Use a protected `DATABASE_URL_FILE` for application credentials. Explicitly set
`DB_DRIVER=postgres`; keep startup migration disabled for the restricted app role.
Run migrations separately with the migration role. Keep `/data` and the app
container's existing read-only root, capability drop and resource restrictions.
Attach the app to the private database network with a healthy-service dependency
only after database compatibility and migration verification gates pass.

Configuration validates pool bounds and positive duration deadlines. Defaults:
8 open / 4 idle connections, 30m lifetime, 10s connect, 30s statement, 5s lock.
`DB_MIGRATE_ON_START` defaults to false. `DB_DRIVER` defaults to postgres.
Database failures must stop startup; they must never select the other backend.

References: [official image](https://hub.docker.com/_/postgres),
[PostgreSQL authentication](https://www.postgresql.org/docs/18/auth-password.html).

The explicit application overlay is `compose.application.yml`; follow
[startup and schema policy](../../docs/postgresql-migration.md) before starting it. The private exporter
overlay, aggregate queries, Prometheus rules and physical-backup metrics are
documented in [monitoring](monitoring.md). Preserve the existing `/data` volume.

## Retired operational rows

Run `psql -X -f deploy/postgres/trim-retired.sql` against the panel database to
count candidates in a read-only snapshot. After verifying the current backup
and counts, use `psql -X -v apply=true -f deploy/postgres/trim-retired.sql`.
Rerun the preview to verify the result. For the bundled database, pipe the file
to `docker exec -i -e PGHOST=/var/lib/postgresql/socket CONTAINER psql -X -U postgres -d vansail`,
adding `-v apply=true` for the write.

The transaction uses the final node retirement marker to remove stale access,
routing, DDNS and inactive firewall cursors. It keeps replay state for uncertain
DDNS operations and the permanent firewall member ordinals. Legacy outage
observations and their configuration are disposable site-wide. Purchase,
financial, audit and traffic evidence retains its original identity. A lock
timeout or serialization conflict rolls back the entire operation. After retry,
ordinary PostgreSQL autovacuum reclaims storage for reuse.
