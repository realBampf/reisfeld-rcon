# ReisfeldRCON Suite

[Reisfeld Community](https://reisfeld.bampfrcon.de/) · [Changelog](CHANGELOG.md)

[Deutsch](#deutsch) · [English](#english)

## Deutsch

Eine gemeinsame Anwendung für Hell Let Loose Vietnam: RCON-Webverwaltung,
Live-Spielerliste, Seeding, Begrüßung, Squad-/Mic-Hinweise, Chatbefehle und
persistente automatische VIP-Vergabe. Die Oberfläche unterstützt Deutsch und
Englisch sowie Mobilgeräte. Die Module werden einzeln überwacht und bei einem
Abbruch neu gestartet.

### Installation

Das vollständige Releasepaket `reisfeld-suite-0.11.3-linux-amd64.tar.gz` enthält
bereits das Docker-Image. Entpacken und starten:

```bash
sudo bash install.sh install
```

Auf einem frischen Ubuntu 22.04/24.04 ohne Docker:

```bash
sudo bash install.sh --install-docker install
```

[Installationsanleitung auf Deutsch](docs/INSTALL.de.md) ·
[Installation guide in English](docs/INSTALL.en.md)

Neue Installationen starten im Trockenlauf und binden die Oberfläche an
`127.0.0.1:8081`. Zugangsdaten werden beim Einrichten abgefragt. Betrieb, gezielte
Freigabe von Schreibaktionen, Updates, Backup und Wiederherstellung sind über
`manage.py` verfügbar. Bestehende Vorschauinstallationen verwenden den separaten
Migrationsweg; ihre Daten und Freigaben bleiben erhalten.

### Status dieser Version

Allgemeine Monitoreinstellungen werden über die Oberfläche gespeichert, aber
noch nicht auf alle laufenden Module angewendet. Die Oberfläche kennzeichnet
das; Chat-Einstellungen werden nachgeladen. Historische manuelle VIP-Hochstufungen
und Änderungen über andere Werkzeuge müssen gesondert geprüft werden. Neue
manuelle VIP-Vergaben über diese Oberfläche werden dauerhaft geschützt.

## English

One application for Hell Let Loose Vietnam server administration: RCON web UI,
live player list, seeding, welcome messages, squad/microphone reminders, chat
commands and persistent VIP rewards. The interface supports English, German and
mobile devices. Modules are supervised individually and restarted after failure.

The complete Linux/amd64 release package includes a prebuilt Docker image. Extract
it and run `sudo bash install.sh install`. Optional Docker bootstrap is available
for Ubuntu 22.04/24.04 with `--install-docker`. See the
[English installation guide](docs/INSTALL.en.md).

New installations use dry-run mode and bind to `127.0.0.1:8081`. The installer
prompts for game-server credentials. `manage.py` handles operations, explicit
activation modes, updates, consistent backups and restore. Existing preview
installations use the separate migration script, preserving data and activation flags.

General monitor settings are saved but are not yet automatically applied to all
running modules. Chat settings reload automatically. Review historical manual
VIP promotions and changes through other tools separately. New manual VIP grants
through this UI are permanently protected.

## Build and verification

Requires Docker, Node 22+ for UI tests, and Python 3 for packaging.

```bash
# Production suite; a default build never starts the demo server
docker build --target runtime -f Dockerfile.suite -t reisfeld-rcon:0.11.3-suite .

# Tests (Go 1.25+, Linux)
go test -race -timeout 90s ./...
node --test frontend/tests/*.test.mjs
sudo python3 -m unittest discover -s deploy -p 'test_*.py'
bash -n install.sh

# Export clean source and build the complete install package
python3 deploy/package.py --output ../dist
```

The exporter uses an allowlist and excludes operator credentials, runtime data,
private chat configuration, databases, historical deployment notes and legacy PDF
documents. Generic defaults are included. Do not publish a working installation
or its backups as source code.

A read-only GitHub Actions workflow verifies Go, UI translations, installation
logic and the container build on pushes and pull requests. It does not publish
images or deploy servers.

## Architecture

A non-root container runs isolated Go processes under a supervisor. RCON I/O has
deadlines and reconnect handling. The VIP worker persists entitlements in SQLite
before dispatching commands. Uncertain outcomes are held for individual review
instead of blocking other players or blindly repeating a grant. Player identity
uses stable IDs; names are display metadata. Persistent data is mounted at `/data`.
The application container does not receive a Docker socket. Browser dependencies
are bundled locally; rendering does not depend on a public CDN.

## Vote4Map

Vote4Map runs inside the existing web module and suite container. The new
**Vote4Map** menu provides live ballots, rotation history, a weighted preview,
configuration, manual actions and a server-independent simulation. In-game
commands are `!vote N`, `!votes`, `!maps` and `!nextmap`.

History and settings are stored separately from seeding and VIP data at
`/data/vote4map/vote4map.sqlite` (override: `VOTE4MAP_DB`). Keep the existing
`/data` volume across updates. The worker uses the managed `RCON_HOST`,
`RCON_PORT` and `RCON_PASSWORD`, independently of browser sessions.

Sequence writes default to **blocked**. After explicit approval and a controlled
live verification, `VOTE4MAP_ALLOW_SEQUENCE_WRITES=true` permits changing only
the upcoming sequence. Vote4Map never sends an immediate `ChangeMap` command.
Missing or ambiguous match/sequence data prevents an unverified success message.

See [Vote4Map development report and operating notes](docs/VOTE4MAP.md) for
the algorithm, defaults, tests, simulation results and required live checks.

## License and attribution

This is an independent community fork of
[Sledro / Slappy's hllrcon](https://github.com/Sledro/hllrcon), adapted for Hell Let
Loose Vietnam. It is not an official Team17 or game-developer product.

MIT License; original HLL RCON project by Sledro / Slappy. Original copyright and
license are retained. Development attribution is displayed in the application footer.
Go and module dependency license texts are included in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md),
in the installation package and inside the runtime image at `/app/THIRD_PARTY_NOTICES.md`.
Highlight.js 11.9.0 is bundled under its BSD 3-Clause license in
`frontend/assets/vendor/highlight/LICENSE.md`.
