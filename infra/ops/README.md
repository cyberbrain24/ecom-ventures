# Phase 1 Production Ops Runbook (VPS + Poshplex Coexistence Safe)

These steps must be executed directly on the VPS (`185.227.134.236`) during a coordinated maintenance window because PostgreSQL 16 and Redis 7 are shared with live **Poshplex**.

## 1. Rotate Exposed Credentials & Harden SSH
1. Rotate the `ecom` SSH user password and disable password auth in `/etc/ssh/sshd_config` (`PasswordAuthentication no`, `PermitRootLogin no`) **after** verifying SSH key login works in a second terminal.
2. Rotate `ecom_user` PostgreSQL password and update `.env.production` (and `REDIS_PASSWORD` if changed).
3. Restrict firewall rules (never expose `5432`, `6379`, `5000`, `5100`, `5200`):
   ```bash
   sudo ufw default deny incoming
   sudo ufw default allow outgoing
   sudo ufw allow 22/tcp
   sudo ufw allow 80/tcp
   sudo ufw allow 443/tcp
   sudo ufw enable
   ```
4. Verify Docker only binds Ecom ports to loopback (`docker-compose.ecom.yml` updated to `127.0.0.1:5100:3000` and `127.0.0.1:5200:80`).

## 2. Optional Cloudflare Tunnel (Zero Open HTTP Ports)
Only switch to `cloudflared` **after** coordinating with Poshplex and handling dynamic custom domains (`miorbd.com`, `innerposh.com`, etc.):
- Route Cloudflare for SaaS Custom Hostnames to a tunnel fallback origin pointing to `http://127.0.0.1:80` (Nginx), so `default_server` multi-tenant routing keeps working.
- Keep an out-of-band provider console login tested before closing port 22.

## 3. pgBackRest Backups to Cloudflare R2 + Restore Drill
1. Install `pgbackrest` inside `poshplex_postgres` (or host-mounted matching PG16 binaries) and copy `infra/ops/pgbackrest/pgbackrest.conf.example` to `/etc/pgbackrest/pgbackrest.conf`.
2. Enable WAL archiving in `postgresql.conf` (requires one coordinated Postgres restart):
   ```ini
   wal_level = replica
   archive_mode = on
   archive_command = 'pgbackrest --stanza=ecom-shared-pg16 archive-push %p'
   archive_timeout = 300
   ```
3. Initialize stanza and take the first full backup:
   ```bash
   pgbackrest --stanza=ecom-shared-pg16 stanza-create
   pgbackrest --stanza=ecom-shared-pg16 check
   pgbackrest --stanza=ecom-shared-pg16 backup --type=full
   ```
4. Schedule daily full backup via cron (`0 3 * * * pgbackrest --stanza=ecom-shared-pg16 backup --type=full`).
5. **Restore Drill (mandatory):** Restore into a temporary directory/container (`--delta` or isolated `--pg1-path=/tmp/pg_restore_test`), boot PG on port `5439`, verify row counts in `ecom_platform_main` and a sample store DB, then delete the test dir.

## 4. Observability & Uptime Alerts
- Liveness: `GET https://api.dropiobd.com/healthz` (200 OK).
- Readiness (DB + Redis): `GET https://api.dropiobd.com/readyz` (200 OK or 503 degraded).
- Metrics (internal or bearer-protected): set `METRICS_TOKEN` in `.env.production` and scrape `GET http://127.0.0.1:5000/metrics` with `Authorization: Bearer <METRICS_TOKEN>`. Deny `/metrics` publicly in Nginx unless authenticated.
- Configure external uptime alerts (Better Stack / Uptime Kuma) against `/readyz`, `https://master.dropiobd.com`, `https://admin.dropiobd.com`, and one live storefront domain every 60s.
