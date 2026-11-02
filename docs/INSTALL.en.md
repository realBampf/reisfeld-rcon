# Install ReisfeldRCON Suite

The package contains the web UI, seeding, welcome, squad/microphone and chat
monitors, plus persistent VIP reward management. Target: Linux/amd64.
Automatic Docker setup supports Ubuntu 22.04 and 24.04. Other Linux systems need
Docker Engine, the Compose plugin and Python 3 installed first. The VPS does not
need Go, Node or a compiler when using the prebuilt package.

## New installation

Download the package and matching checksums from the same release, verify and extract:

```bash
sha256sum -c SHA256SUMS
tar -xzf reisfeld-suite-0.10.0-linux-amd64.tar.gz
cd reisfeld-suite-0.10.0-linux-amd64
sudo bash install.sh install
```

On a fresh supported Ubuntu server without Docker:

```bash
sudo bash install.sh --install-docker install
```

This explicitly selected option installs Docker from its
[official Ubuntu repository](https://docs.docker.com/engine/install/ubuntu/).
Conflicting existing Docker packages are not removed. Existing Docker installations
are not reinstalled.

Enter the game server address, port and password when prompted. Password input is
hidden. Credentials are stored as private JSON values, without shell expansion.
The default installation directory is `/opt/reisfeld-suite`. Existing data is
never overwritten by a new installation. Use `--root /other/path` for a custom
directory and then use the `manage.py` saved there.

The UI binds only to `127.0.0.1:8081`. Open an SSH tunnel on your own computer:

```bash
ssh -N -L 18081:127.0.0.1:8081 USER@VPS
```

Open `http://127.0.0.1:18081` and connect to your game server.
The language selector switches between English and German and saves your choice
in the browser. Player names, chat replies and raw RCON output remain unchanged.

## Enable game writes

New installations start in dry-run mode: no automated messages, punishment, VIP
grants or expiry. Once the server connection is verified, select the desired mode:

```bash
# Live messages and monitors, no automatic VIP management or punishment
sudo python3 /opt/reisfeld-suite/manage.py mode --live

# Also enable VIP grants and 24-hour expiry
sudo python3 /opt/reisfeld-suite/manage.py mode --live --rewards --expire

# Also allow automatic punishment
sudo python3 /opt/reisfeld-suite/manage.py mode --live --rewards --expire --punish

# Disable all automatic game writes again
sudo python3 /opt/reisfeld-suite/manage.py mode
```

Each invocation sets the complete mode to the given options. Seeding punishment
also requires matching settings in `data/seeding.json`; the shipped configuration
uses `observe` and `punishEnabled:false`. The default Discord reply is disabled;
replace its placeholder with your own invite first. Discord alerts require your
own `CHAT_DISCORD_WEBHOOK` in the private module configuration.

## Operations, updates and backups

```bash
sudo python3 /opt/reisfeld-suite/manage.py status
sudo python3 /opt/reisfeld-suite/manage.py logs
sudo python3 /opt/reisfeld-suite/manage.py stop
sudo python3 /opt/reisfeld-suite/manage.py start
sudo python3 /opt/reisfeld-suite/manage.py backup
```

Backups briefly stop the suite for consistent SQLite and JSON data. They contain
credentials and are stored with private permissions under `backups`. Keep them private.

Restore writes to a new data directory and retains previous data. If readiness
fails, the previous data directory is reactivated:

```bash
sudo python3 /opt/reisfeld-suite/manage.py restore --backup /PATH/TO/BACKUP.tar.gz
```

To update, extract the new complete package and run **from the new package**:

```bash
sudo bash install.sh update
```

Updates verify the image checksum, preserve credentials/data/activation flags,
and restore the previous image if readiness fails. Reload the website afterwards.
The updater does not upgrade your operating system.

## Domain access

Use an authenticated HTTPS reverse proxy. `deploy/Caddyfile.example` is provided
as a starting point; replace the domain and password hash. Generate the hash with
`caddy hash-password`; see [Caddy basic_auth](https://caddyserver.com/docs/caddyfile/directives/basic_auth).
The installer does not modify an existing reverse proxy. For HTTPS-only access,
set `HLL_SESSION_SECURE_COOKIE` to `true` in `compose.json`, then recreate the suite:

```bash
sudo docker compose -f /opt/reisfeld-suite/compose.json up -d
```

## Existing preview installation / legacy separate containers

Use `deploy/migrate.py` for the existing preview deployment. The general installer
does not overwrite it. Transfer the image and run as the original SSH user:

```bash
sudo python3 deploy/migrate.py update --archive reisfeld-suite-image.tar.gz
```

The historical data directory is derived from the invoking sudo user; override it
with `REISFELD_MIGRATION_ROOT` when necessary. Historical container names are
recognized for compatibility. New installations use `reisfeld-suite`.

## Current limitations

General monitor settings in the UI are saved but not yet applied automatically to
every running module. The interface states this. Chat settings are reloaded by the
chat monitor. Add permanent clan VIPs using “Add VIP” in this UI; review historical
promotions and changes made through other tools separately. Previously unknown
offline names appear when a matching server query becomes available. Technical
RCON responses and diagnostic messages are displayed unchanged.
