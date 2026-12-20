# ReisfeldRCON Suite installieren

Das Komplettpaket enthält Weboberfläche, Seeding-, Begrüßungs-, Squad-/Mic- und
Chatmonitor sowie die persistente VIP-Verwaltung. Zielplattform: Linux/amd64.
Automatische Docker-Einrichtung: Ubuntu 22.04 oder 24.04. Andere Linux-Systeme
benötigen Docker Engine, das Compose-Plugin und Python 3 bereits vorab.
Das fertige Image benötigt auf dem VPS weder Go noch Node oder einen Compiler.

## Neuinstallation

Paket und zugehörige Prüfsummen aus demselben Release herunterladen, prüfen und entpacken:

```bash
sha256sum -c SHA256SUMS
tar -xzf reisfeld-suite-0.11.3-linux-amd64.tar.gz
cd reisfeld-suite-0.11.3-linux-amd64
sudo bash install.sh install
```

Falls Docker auf einem frischen Ubuntu noch fehlt:

```bash
sudo bash install.sh --install-docker install
```

Dieser ausdrücklich gewählte Zusatz richtet Docker über dessen
[offizielles Ubuntu-Repository](https://docs.docker.com/engine/install/ubuntu/) ein.
Bereits vorhandene konkurrierende Docker-Pakete werden nicht entfernt.
Vorhandene Docker-Installationen werden nicht neu installiert.

Adresse, Port und Passwort des Gameservers werden abgefragt. Das Passwort wird
verdeckt eingegeben und als geschützter JSON-Wert gespeichert; Sonderzeichen
werden nicht durch eine Shell ausgewertet. Standardziel ist `/opt/reisfeld-suite`.
Eine bestehende Installation wird nicht überschrieben. Ein anderer Zielpfad
ist mit `--root /anderer/pfad` möglich; später dort `manage.py` verwenden.

Die Oberfläche lauscht ausschließlich auf `127.0.0.1:8081`. Für den ersten Zugriff
auf dem eigenen PC einen SSH-Tunnel öffnen:

```bash
ssh -N -L 18081:127.0.0.1:8081 USER@VPS
```

Danach `http://127.0.0.1:18081` öffnen und mit dem Gameserver verbinden.
Die Sprache lässt sich oben auf Deutsch oder Englisch umstellen und wird im
jeweiligen Browser gespeichert. Chatantworten, Spielernamen und RCON-Rohdaten
werden durch den Sprachwechsel nicht verändert.

## Schreibaktionen freigeben

Die Neuinstallation startet im Trockenlauf. Es werden weder Begrüßungs-/Chattexte
gesendet noch Spieler bestraft oder VIPs vergeben/entfernt. Nach Prüfung der
Serververbindung die gewünschten Funktionen bewusst freigeben:

```bash
# Nachrichten und Monitore live, VIP-Verwaltung und Bestrafung weiter aus
sudo python3 /opt/reisfeld-suite/manage.py mode --live

# Zusätzlich automatische VIP-Vergabe und Ablauf nach 24 Stunden
sudo python3 /opt/reisfeld-suite/manage.py mode --live --rewards --expire

# Zusätzlich automatische Bestrafung erlauben
sudo python3 /opt/reisfeld-suite/manage.py mode --live --rewards --expire --punish

# Alle automatischen Schreibaktionen wieder deaktivieren
sudo python3 /opt/reisfeld-suite/manage.py mode
```

Jeder Aufruf setzt den gesamten Modus auf die angegebenen Optionen. Für
Bestrafungen muss auch die Seeding-Konfiguration in `data/seeding.json` passend
freigegeben sein; die sichere Voreinstellung bleibt `observe`/`punishEnabled:false`.
Die mitgelieferte Discord-Antwort ist deaktiviert und muss zuerst durch den
eigenen Einladungslink ersetzt werden. Für Discord-Alarme muss ein eigener
`CHAT_DISCORD_WEBHOOK` in der geschützten Modulkonfiguration eingerichtet werden.

## Betrieb, Update und Datensicherung

```bash
sudo python3 /opt/reisfeld-suite/manage.py status
sudo python3 /opt/reisfeld-suite/manage.py logs
sudo python3 /opt/reisfeld-suite/manage.py stop
sudo python3 /opt/reisfeld-suite/manage.py start
sudo python3 /opt/reisfeld-suite/manage.py backup
```

Backups halten die Suite kurz an, damit SQLite und JSON-Dateien konsistent sind.
Sie enthalten Zugangsdaten und liegen mit eingeschränkten Dateirechten im
Installationsverzeichnis unter `backups`. Diese Dateien privat aufbewahren.

Wiederherstellen erfolgt in ein neues Datenverzeichnis. Die bisherigen Daten
bleiben erhalten; schlägt die Bereitschaftsprüfung fehl, wird zurückgeschaltet:

```bash
sudo python3 /opt/reisfeld-suite/manage.py restore --backup /PFAD/ZUM/BACKUP.tar.gz
```

Für ein Update das neue Komplettpaket entpacken und **aus dem neuen Paket** starten:

```bash
sudo bash install.sh update
```

Das Update prüft die Image-Prüfsumme, erhält Daten und Freigaben und schaltet bei
fehlgeschlagener Bereitschaftsprüfung auf das vorherige Image zurück. Danach
die Webseite neu laden. Ein Update installiert kein neues Betriebssystem.

## Zugriff über eine eigene Domain

Einen bestehenden HTTPS-Proxy mit Anmeldung weiterverwenden. Als Beispiel liegt
`deploy/Caddyfile.example` bei. Domain und Passwort-Hash müssen ersetzt werden.
Der Hash wird mit `caddy hash-password` erzeugt; siehe
[Caddy basic_auth](https://caddyserver.com/docs/caddyfile/directives/basic_auth).
Die Datei wird vom Installer nicht automatisch in einen vorhandenen Proxy geschrieben.
Bei ausschließlichem HTTPS-Zugriff in `compose.json` den Wert
`HLL_SESSION_SECURE_COOKIE` auf `true` setzen und die Suite neu erstellen:

```bash
sudo docker compose -f /opt/reisfeld-suite/compose.json up -d
```

## Vorhandene Vorschauinstallation / alte Einzelcontainer

Hierfür dient separat `deploy/migrate.py`. Der allgemeine Installer überschreibt
die bisherige Installation nicht. Bei der bekannten Vorschauinstallation das
Image auf den VPS übertragen und als bisheriger SSH-Benutzer ausführen:

```bash
sudo python3 deploy/migrate.py update --archive reisfeld-suite-image.tar.gz
```

Der historische Datenpfad wird aus dem aufrufenden sudo-Benutzer abgeleitet;
optional über `REISFELD_MIGRATION_ROOT` setzen. Historische Containernamen werden
zur Kompatibilität erkannt. Neue Installationen heißen `reisfeld-suite`.

## Grenzen dieser Version

Die allgemeinen Monitoreinstellungen in der Oberfläche werden gespeichert,
aber noch nicht automatisch auf alle laufenden Module angewendet. Die Oberfläche
kennzeichnet das. Die Chatkonfiguration wird vom Chatmonitor nachgeladen.
Dauerhafte Clan-VIPs über „VIP hinzufügen“ in dieser Oberfläche eintragen;
historische Hochstufungen und Änderungen über Fremdtools einmal gesondert prüfen.
Unbekannte Offline-Spielernamen erscheinen erst nach einer verfügbaren Abfrage.
Technische RCON-Antworten und Diagnosetexte werden unverändert angezeigt.
