# Vote4Map — Entwicklungsbericht und Betrieb

Stand: 9. Dezember 2026. Die Abstimmungen und Rotationsregeln wurden in Simulationen geprüft.

## Statusanzeige 0.11.3

Der Live-Monitor zeigt den aktuellen Betrieb: wartend, aktive Abstimmung,
deaktiviert oder einen aktuellen RCON-/Aktualitätsfehler. Eine abgeschlossene,
abgebrochene oder fehlgeschlagene Wahl bleibt unverändert gespeichert und steht
unter „Letzte Abstimmung“. Ihre Stimmen und Führung werden nicht als aktuelle
Wahl dargestellt. Insbesondere macht ein früher gesperrter Schreibversuch den
Live-Monitor nach Freigabe nicht dauerhaft rot. Laufende Bestätigungsfehler bleiben
sichtbar. Diese Projektion löst keine Wiederholung oder Änderung eines Ergebnisses aus.

## Ingame-Kommunikation 0.11.2

Die zusätzlichen Admin-Nachrichten verwenden `MessageAllPlayers` mit dem einzigen
Parameter `Message`. Der produktive Vietnam-Server hat diesen Befehl am
9. Dezember 2026 über `GetDisplayableCommands` und `GetClientReferenceData`
bestätigt. Es gibt dort keinen Parameter für Bildschirmposition oder Nachrichtentyp.
Die bisherigen `ServerBroadcast`-Meldungen und deren konfigurierbares Intervall
bleiben bestehen. `MessagePlayer` ist ein separater Versandweg an einzelne Spieler.

Ein Live-Test bestätigte das Admin-Fenster oben rechts für `MessageAllPlayers`. Die [öffentliche RCON-Befehlsreferenz](https://github-wiki-see.page/m/MarechJ/hll_rcon_tool/wiki/Developer%E2%80%90Guides-%E2%80%90-HLL-RCONv2-Commands)
beschreibt sowohl `MessageAllPlayers` als auch `MessagePlayer` als Meldung oben
rechts und `ServerBroadcast` als Anzeige oben links. Eine erfolgreiche RCON-Antwort
belegt deshalb keinen zentralen Dialog. Es wurden weder Begrüßungstext noch
Spieler- oder Servereinstellungen für diesen Test geändert.

Neue Abstimmungen senden zusätzlich zur vorhandenen Anzeige eine Admin-Nachricht
beim Start, nach 120 Sekunden und 60 Sekunden vor dem tatsächlichen Wahlende.
Der automatische Start bleibt bei 900 Sekunden Restspielzeit. Die Nachrichten
enthalten die tatsächlich gewählten Kandidaten mit denselben Nummern wie die
Chatabstimmung, `!vote 1-4` beim üblichen Vierer-Stimmzettel, `!votes` und die
verbleibende Wahlzeit. Eine bestehende abweichende Kandidatenzahl wird korrekt
abgebildet. Texte folgen der vorhandenen Spracheinstellung, ohne Konfigurations-
oder Vorlagenwerte umzuschreiben.

Nach dem Abschluss folgen Wahlsieger, Stimmen und Anteile aller Kandidaten sowie
die Gesamtstimmenzahl. Bei nicht erreichter Mindeststimmenzahl gibt es keinen
Wahlsieger. Bei gesperrtem Mapsequence-Schreibzugriff wird ausdrücklich nur das
Wahlergebnis gemeldet; die normale Rotation bleibt unverändert. Eine nächste
Karte wird nur nach der bestehenden erfolgreichen Schreib-/Rückleseprüfung als
bestätigt bezeichnet.

Versandversuche werden vor dem RCON-Aufruf pro Abstimmung dauerhaft vermerkt.
Neustarts führen dadurch nicht zur Wiederholung; bei verlorener Antwort oder
Versandfehler kann eine einzelne Nachricht ausfallen. Fehler werden protokolliert,
ohne Abstimmung oder Stimmen zu ändern. Zusammenfallende/verpasste Hinweiszeitpunkte
werden zu einer aktuellen Nachricht zusammengefasst. Nach Ablauf oder Abbruch
werden keine veralteten Wahlaufrufe versendet. Bereits vor dieser Änderung
gespeicherte Abstimmungen erhalten keine nachträglichen Admin-Pop-ups.

## UI-Hotfix 0.11.1

Die Desktop-Hülle begrenzte den Body auf `100vh`, den Container auf `100%`
und schnitt `#interfaceCard` mit `overflow: hidden` ab. In Version 0.11.0 lag
das Ende der Vote4Map-Seite im reproduzierten Fall bei 2.882 Pixeln, während
das Dokument nur 900 Pixel hoch war.

Der Hotfix hebt diese Grenzen ausschließlich bei vorhandener Vote4Map-Seite
auf. Das Dokument übernimmt das vertikale Scrollen, Tabellen bekommen nur
horizontalen Überlauf. Detailansichten haben keine innere Höhenbegrenzung.
Kartenabstände wurden reduziert und lange Beschriftungen umbrechen auch bei
hohem Zoom. Englische API-Statusmeldungen und Prioritätsbegründungen werden
in der Darstellung übersetzt; Quelldaten, Berechnungen und Konfigurationen
bleiben unverändert. Prioritäten haben höchstens zwei Nachkommastellen;
fehlende Austragungshistorie heißt „Noch nicht erfasst“.

Geprüft mit Chromium und tatsächlichem Browserzoom über `chrome.tabs.setZoom`:
1440×900, 1280×720, 1024×768, 768×1024, 390×844 und 320×568, jeweils bei
80 %, 100 %, 125 %, 150 % und 200 %. Alle 30 Kombinationen erlauben das
Erreichen der administrativen Schaltflächen und des Speichern-Buttons, ohne
verschachtelte vertikale Seiten-Scrollbereiche oder horizontale Dokumentüberbreite.
Zusätzlich wurden horizontales Tabellenscrollen, aufgeklappte Details,
Sprachwechsel mit ungespeicherten Formularwerten sowie Wechsel zu Commands,
Live View und Monitoren geprüft. Abstimmung, RCON und Seeding wurden nicht geändert.

## Integration und Architektur

Das Modul läuft als Hintergrunddienst im vorhandenen `hllrcon`-Webprozess.
Es benötigt weder einen weiteren Suite-Container noch CRCON oder neue externe
Abhängigkeiten. `cmd/hllrcon/vote4map.go` verbindet die vorhandene RCON-Implementierung
mit `internal/vote4map`. Der Dienst verwendet eine eigene Verbindung zum fest
konfigurierten Suite-Server. Er läuft auch ohne geöffnete Browserseite.

`internal/chatlog` enthält den aus dem bestehenden Chat-Monitor ausgegliederten
Parser. Beide Module benutzen denselben Parser für alle vom Adminlog gelieferten
Chatkanäle. Der Seeding-Monitor wird nicht verändert. Vote4Map liest ausschließlich
seine vorhandene Statusdatei. Da deren Zustand `active` auch oberhalb des
Seeding-Limits vorkommt, wird die tatsächliche Phase über `playerCount < playerLimit`
ermittelt. Fehlende, mehr als 15 Sekunden alte oder zu einer anderen Karte gehörende
Statusdaten sperren Abstimmungen, sofern Seeding nicht ausdrücklich erlaubt ist.

Die neuen API-Routen sind `GET /api/v2/vote4map` und
`POST /api/v2/vote4map/actions`. Beide verlangen eine gültige RCON-Sitzung zum
fest konfigurierten Server. Unterstützte Aktionen: `config`, `start`, `cancel`,
`finish`, `reset`, `simulate`. Die öffentliche Projektion enthält keine Spieler-IDs.

## Persistenz, Wiederanlauf und Sicherung

Die bereits vorhandene SQLite-Abhängigkeit wird für eine eigene Datenbank verwendet:

- Standard: `/data/vote4map/vote4map.sqlite` unter dem vorhandenen `/data`-Volume.
- Abweichender Datenordner: `REISFELD_DATA_DIR`; expliziter Dateipfad: `VOTE4MAP_DB`.
- Zustände sind nach der Identität aus RCON-Host und Port getrennt.
- WAL und `synchronous=FULL`; Zustand und Auditereignis werden zusammen commitet.
- Gespeichert werden Konfiguration, Katalog, Kartenhistorie, aktuelle Runde,
  Stimmzettel, private Stimmen, Ergebnis, Wiederholungsversuche und Eingriffe.
- Auditdaten enthalten Kandidaten mit Berechnungsgrundlagen und aggregierte
  Stimmenstände, keine Chattexte oder Spieler-IDs. Die letzten 100 Ereignisse
  werden im Frontend angezeigt; die vollständige Historie bleibt in SQLite.
- Ergebnisse werden vor RCON-Schreibzugriffen gespeichert. Nach einem verlorenen
  Schreibresultat wird zuerst erneut gelesen. Eine bereits bestätigte Anwendung
  wird nach einem Neustart nicht erneut ausgeführt.
- Ein Persistenzfehler sperrt weitere Aktionen bis zum Neustart; Stimmen werden
  erst nach erfolgreichem Commit bestätigt.

Das bestehende Installationsbackup sichert den gesamten Datenordner bei gestoppter
Suite und umfasst daher auch Vote4Map. Bei eigenen Backups Suite stoppen oder die
SQLite-Backup-API verwenden; eine einzelne laufende WAL-Datenbankdatei zu kopieren
ist keine vollständige Sicherung. Updates dürfen das vorhandene `/data` nicht ersetzen.

Der vorbestehende Entwicklungsstand ist als eigener lokaler Sicherungs-Commit
`83628e4` und zusätzlich im ignorierten Verzeichnis `backup-before-vote4map` gesichert.
Der Feature-Commit enthält die anschließenden Vote4Map-Änderungen. Bereits vorhandene
Diagnose- und Restdateien außerhalb des Quellstands werden nicht gelöscht.

## Karten und Auswahlalgorithmus

IDs stammen aus `maps/maps.go`, die bestehenden Namen aus
`frontend/js/utils/formatting.js`. Aus der tatsächlich gelesenen Mapsequence werden
weitere IDs, Namen und Spielmodi übernommen. Ohne bestätigten Namen erscheint die
technische ID; es werden keine neuen Namen erfunden.

| ID | Vorhandener Anzeigename |
| --- | --- |
| `wdeva_warfare_day` | Van Tuong |
| `wdevb_warfare_day` | Quang Ngai |
| `wdevc_warfare_day` | Hue Outskirts |
| `wdevd_warfare_day` | Dak To Airfield |
| `wdeve_warfare_day` | Cam Ranh Port |
| `wdevf_warfare_day` | Thanh Hòa Bridge |
| `wdevg_warfare_day` | Khe Sanh |

`pool: null` übernimmt Warfare-Karten automatisch. Eine explizite Liste ist ein
individueller Kartenpool; eine leere Liste schließt alle Karten aus. Die aktuelle
Karte und administrative Ausschlüsse bleiben immer ausgeschlossen. Die letzten
X Karten werden zunächst ausgeschlossen. Reichen die Kandidaten nicht aus,
werden ausschließlich die ältesten dieser letzten Karten wieder zugelassen.

Mit A = beobachtete Runden seit dem letzten tatsächlichen Start, H = Stunden
Abwesenheit, M = erfolglose Nominierungen seit tatsächlichem Start gilt:

```text
Zeitbonus = 0,2 × (1 − exp(−H / 24)) × Zeitgewicht / (1 + Zeitgewicht)
Nominierungsbonus = 0,7 × (1 − exp(−M / 3)) × Nominierungsgewicht / (1 + Nominierungsgewicht)
Priorität = Rundengewicht × (1 + A + Zeitbonus + Nominierungsbonus)
Noch nie gespielt: zusätzlich Rundengewicht × (beobachtete Gesamtrunden + 100)
```

Zeit- und Nominierungsbonus bleiben zusammen unter einer Runde. Damit kann eine
lange Downtime keine zusätzlich absolvierte Runde überwiegen. Gesamtspielzahl,
Wahlsiege und Stimmenanteile sind reine Statistik und geben keinen Popularitätsbonus.
Ein Wahlsieg setzt weder Austragungszeit noch Rundenalter oder den vorhandenen
Nominierungsbonus zurück. Zurückgesetzt wird erst bei tatsächlicher Austragung.

Der höchstpriorisierte verfügbare Kandidat erhält standardmäßig einen garantierten
Platz. Die weiteren Plätze werden proportional zur Priorität ohne Zurücklegen
ausgelost. Die Dashboard-Vorschau verwendet einen reproduzierbaren Zufallsstartwert;
der garantierte Platz ist verbindlich, die übrigen Vorschauplätze sind eine Vorschau.
Jede Entscheidung enthält eine lesbare Begründung und wird bei Wahlbeginn geloggt.

## Ablauf, Chat und Administration

Die Standardwerte entsprechen der Anforderung: aktiviert, 40 Spieler, Beginn
900 Sekunden vor Ende, 300 Sekunden Dauer, vier Kandidaten, zwei kürzlich
gespielte Karten ausgeschlossen, mindestens eine Stimme, Änderungen erlaubt,
Seeding gesperrt, Englisch. Erinnerungen erfolgen standardmäßig alle 120 Sekunden
und sind über Intervall 0 deaktivierbar. Alle Werte, drei Gewichtungen, Pool und
beide Nachrichtensprachen sind im Frontend bearbeitbar.

Automatische Wahlen starten pro beobachteter Runde höchstens einmal. Ein manueller
Neustart ist eine ausdrückliche administrative Aktion und bleibt möglich. Eine
Wahl beginnt nur, wenn mindestens Wahlzeit plus 30 Sekunden Sicherheitsabstand
bis zum regulären Ende verfügbar sind. Der laufende Stimmzettel behält seine
Kandidaten, Mindeststimmen und Regel zur Stimmenänderung bei Konfigurationsänderungen.
Deaktivierung, aktive Seedingphase oder Unterschreiten der Mindestspielerzahl
brechen eine laufende Wahl ab.

Pro stabiler Spieler-ID gibt es genau eine Stimme. Erneute identische Stimmen
werden nicht zusätzlich gezählt; erlaubte Änderungen ersetzen die bisherige Stimme.
Antworten erfolgen individuell über `MessagePlayer`. Befehle sind case-insensitive,
Optionsnummern werden dynamisch geprüft. `!maps`, `!votes` und `!nextmap` liefern
die tatsächlichen Daten. Wiederholte Logeinträge werden dedupliziert und Antworten
pro Spieler auf höchstens eine Aktion in zwei Sekunden begrenzt. Historische Logs
werden beim Verbindungsstart nur vorgemerkt. Chronologische Verarbeitung verhindert,
dass ein rückwärts geliefertes Adminlog eine neuere Stimme überschreibt. Stimmen
aus dem letzten Pollintervall vor der Deadline werden vor der Auswertung verarbeitet.

Bei Gleichstand entscheidet die historische Priorität, bei identischen Prioritäten
der Zufall. Ohne Mindeststimmen bleibt die normale Rotation bestehen. Das Frontend
enthält Live-Balken, Prozentanteile, Spielerzahl/Beteiligung, führende Karte,
Zeitstempel und Countdowns. Historientabelle, Pool, temporäre Ausschlüsse,
Nachrichtenvorlagen und administrative Aktionen sind mit dem Backend verbunden.

Die Simulation akzeptiert Optionsnummern als fiktive Stimmen. Sie verwendet einen
separaten Zufallsstartwert und schreibt weder Datenbank noch Nominierungszähler,
Rundenmarkierung oder Gameserver. Ein Historienreset verlangt den exakten Text
`RESET VOTE4MAP HISTORY` und ist während aktiver/ausstehender Wahlen gesperrt.

## RCON-Verifikation und Schutz der laufenden Runde

Der vorhandene Client, `GetServerInformation`, `GetAdminLog`, `MessagePlayer` und
`ServerBroadcast` werden wiederverwendet. Das vorhandene Frontend liest bereits
`remainingMatchTime`. Dieses Feld und die verwendeten Sequence-Kommandos sind in
der [RCON-V2-Dokumentation](https://hllrcon.com/assets/docs/Hell%20Let%20Loose%20-%20Rcon%20V2-1.pdf)
beschrieben. Die Form mit `currentIndex`, `mAPS`, `iD` und `position` ist zusätzlich
in der [RCON-V2-Kommandoreferenz](https://github-wiki-see.page/m/MarechJ/hll_rcon_tool/wiki/Developer%E2%80%90Guides-%E2%80%90-HLL-RCONv2-Commands)
dokumentiert. Es besteht keine Laufzeitabhängigkeit zu dieser Referenz oder CRCON.

Vote4Map sendet niemals `ChangeMap`, `SetSectorLayout`, Änderungen von Matchtimern,
`SetMapShuffleEnabled` oder Schreibzugriffe auf `maprotation`.

Nach einer ausdrücklich freigegebenen Anwendung wird die Sitzung erneut gelesen.
Die Sequence muss einen eindeutigen aktuellen Index haben, zusammenhängende
Positionen liefern und mit der aktuellen Karte übereinstimmen. Ein bereits
vorgesehener Gewinner wird lediglich bestätigt. Ein späterer Sequence-Eintrag wird
mit `MoveMapInSequence` direkt hinter die aktuelle Karte verschoben. Fehlt der
Gewinner in der noch kommenden Sequence, wird dort mit `AddMapToSequence` ein
transienter Eintrag eingefügt, auch am Ende der Sequence. Die statische Rotation
wird nicht verändert; es wird kein vollständiges Sequence-Backup blind zurückgeschrieben.

Danach werden Sequence und Sitzung erneut gelesen. Erst bei bestätigtem nächsten
Eintrag und fortbestehender Runde wird Erfolg kommuniziert. Fehler werden
persistiert und maximal dreimal mit 15 Sekunden Abstand versucht. Ist das
Schreibgate gesperrt, endet die Anwendung unmittelbar mit einer klaren Fehlermeldung.
Der Fehlerbroadcast nennt den Wahlsieger ausdrücklich als unbestätigt.

**Produktive Freigabe wurde nicht erteilt und nicht aktiviert.** Standardmäßig
gilt `VOTE4MAP_ALLOW_SEQUENCE_WRITES=false` durch den fehlenden positiven Schalter.
Das UI kann dieses Gate nicht freischalten. Eine spätere Freigabe muss bewusst
im Environment des Webmoduls erfolgen.

## Neustarts und Grenzen der verfügbaren Matchdaten

Ein tatsächlicher Wechsel der beobachteten Map-ID erfasst die neue Austragung
und beendet einen offenen Stimmzettel der alten Runde. Ein deutlich steigender
Timer derselben Karte kann ein Serverrestart, eine neue Runde auf derselben Karte
oder eine administrative Zeitverlängerung sein. Das Modul verwirft in diesem
Fall die offene Wahl, erfindet aber aus dieser mehrdeutigen Information keine
abgeschlossene Runde und setzt die Kartenhistorie nicht zurück.
Eine bereits verbrauchte automatische Wahl wird dadurch ebenfalls nicht erneut
freigeschaltet. Für eine echte Wiederholung derselben Karte ohne eindeutiges
Matchereignis bleibt bei Bedarf der manuelle Start verfügbar.

Bei Beobachtungslücken über 30 Sekunden wird eine offene Wahl nur bei zur
verstrichenen Zeit passender Restzeit fortgeführt. Ansonsten wird sie abgebrochen.
Während RCON-Ausfällen werden keine Ergebnisse anhand veralteter Daten angewendet.

Ohne `remainingMatchTime` wartet die Automatik. Ein administrativer manueller Start
ist möglich, eine nächste Karte wird jedoch auch dann nur mit überprüfbaren
Matchdaten angewendet. Es gibt keinen geratenen 90-Minuten-Timer. Ein zuverlässiger
Ersatz aus einer festen Matchdauer wäre mit den derzeit belegten Daten nicht möglich.
Vor Installationsbeginn oder vollständig während eines Ausfalls absolvierte Runden
können nicht rekonstruiert werden. Die Rundenstatistik zählt beobachtete Mapwechsel;
die Unterscheidung vollständiger Runden und administrativ verkürzter Runden sowie
der sichere Nachweis einer Wiederholung derselben Karte erfordern zusätzliche,
auf dem konkreten Vietnam-Server bestätigte Match-Identifikatoren/Ereignisse.

## Qualitätssicherung und Vorbefunde

Vor Implementierungsbeginn wurden `go test -timeout 90s ./...` und die vorhandenen
Frontendtests ausgeführt. Alte, ignorierte `backup-*`-Verzeichnisse im Arbeitsordner
sind keine vollständigen Go-Pakete und lassen das breite lokale `./...` bereits
vorher scheitern. Außerdem verhinderten Sandbox-Socketrechte lokale Testserver.
Außerhalb der Sandbox bestanden diese Tests; die vorhandene Rewards-Persistenz
meldet unter Windows weiterhin SQLite-Fehler und unterstützt ihren Workerlock
ausdrücklich nur unter Linux. Diese bestehenden Module wurden dafür nicht geändert.

Die produktiven Pakete werden deshalb wie im vorhandenen Dockerfile getestet:

```sh
go test -timeout 90s ./api ./internal/... ./rcon ./seeding ./cmd/...
node --test frontend/tests/*.test.mjs
docker build --target runtime -f Dockerfile.suite -t reisfeld-rcon:vote4map-local .
```

Die Linux-Suite-Tests, die Race-Prüfung aller produktiven Go-Pakete und der
Runtime-Image-Build bestehen. Frontendtests sowie Python-Tests
für Installation, Migration und Paketerstellung bestehen; `bash -n install.sh`
ist ebenfalls erfolgreich. Die neuen Tests prüfen Priorisierung, Ausschlüsse/Lockerung, nie gespielte
Karten, Garantieplatz, Nominierungsbonus, Downtime/Popularität, gültige und ungültige
Stimmen, Änderungen/Duplikate/Spam, Gleichstände, fehlende Stimmen, Seeding und
veraltete Statusdaten, frühes Rundenende, Verbindungsfehler, verlorene Schreibantwort,
abweichendes Readback, begrenzte Wiederholungen, Wiederanlauf, Persistenz,
Servertrennung, Sequence-Einfügung inklusive Umlauf, Rundenwechsel während
Anwendung, späte gültige Stimmen, genau eine automatische Wahl, API-Zugriff,
Simulation ohne Seiteneffekte und Schutz des Historienresets.

Die Frontendtests prüfen vorhandene Monitorfunktionen sowie reale Stimmenanteile,
HTML-Escaping, Fehleranzeige, Schreibgate und verspätete Antworten nach Seitenwechsel.

## Simulationen: jeweils 1.000 Runden

Beide Läufe sind reproduzierbar: Seed `20261209`, sieben Warfare-Karten, vier
Kandidaten, letzte zwei Karten ausgeschlossen, 40 individuelle Stimmen je Runde.
Spieler wählen mit unterschiedlichen Kartenwahrscheinlichkeiten. Bei tatsächlichem
Start wird die Historie wie im Laufzeitmodell fortgeschrieben. Van Tuong ist die
Ausgangskarte und zählt in der Tabelle nur mit ihren anschließenden Austragungen.

Moderate Beliebtheit, Gewichte 8, 9, 10, 11, 12, 13, 14:

| Karte | Gewonnene/gespielte Runden | Nominierungen | Längste Abwesenheit in Runden |
| --- | ---: | ---: | ---: |
| Van Tuong | 45 | 862 | 78 |
| Quang Ngai | 102 | 695 | 31 |
| Hue Outskirts | 119 | 642 | 37 |
| Dak To Airfield | 154 | 540 | 21 |
| Cam Ranh Port | 172 | 483 | 19 |
| Thanh Hòa Bridge | 200 | 399 | 13 |
| Khe Sanh | 208 | 379 | 9 |

Alle Karten werden wiederholt gespielt; keine verschwindet aus dem Stimmzettel.

Starke Beliebtheitsunterschiede, Gewichte 1, 2, 4, 8, 12, 18, 24:

| Karte | Gewonnene/gespielte Runden | Nominierungen | Längste Abwesenheit in Runden |
| --- | ---: | ---: | ---: |
| Van Tuong | 0 | 997 | 1.000 |
| Quang Ngai | 0 | 1.000 | 1.000 |
| Hue Outskirts | 7 | 978 | 228 |
| Dak To Airfield | 243 | 274 | 12 |
| Cam Ranh Port | 250 | 250 | 4 |
| Thanh Hòa Bridge | 250 | 251 | 4 |
| Khe Sanh | 250 | 250 | 4 |

Dieser zweite Lauf ist ein ausdrücklich geprüfter Gegenbeleg: Garantierte
Nominierung garantiert keine Austragung. Zwei Karten verlieren trotz ständiger
Nominierung alle Wahlen. Der Auftraggeber hat am 9. Dezember 2026 ausdrücklich
entschieden, die Mehrheitswahl beizubehalten und mögliche Verdrängung zu dokumentieren.
Deshalb gibt es keinen versteckten Fairness-Override gegen das Abstimmungsergebnis.

## Noch erforderliche Live-Prüfungen

Eine vollständige Live-Abstimmung mit Kartenwechsel wurde nicht verifiziert. Vor einer
produktiven Freigabe sind auf einem kontrollierten Testserver zu prüfen:

1. `session.remainingMatchTime` zählt verlässlich in Sekunden ab; Map-ID und
   Spielmodus entsprechen den Projektdefinitionen. Tatsächliche Anzeigenamen
   werden mit den vorhandenen Namen verglichen.
2. `mapsequence` liefert eindeutige Indizes/Positionen für die aktuelle und nächste
   Karte; Move/Insert wirken nur auf die gewünschte kommende Sequence. Die
   statische Rotation und das Verhalten beim nächsten Sequence-Umlauf bleiben
   erhalten. Unbekannte Formate führen zu Fehler statt geratenen Schreibzugriffen.
3. Global-, Team- und Squadchat werden vom Server im bekannten Adminlogformat
   mit stabiler Spieler-ID und Zeitstempel geliefert. Das Modul kann nur Kanäle
   verarbeiten, die RCON tatsächlich bereitstellt.
4. Echter Rundenabschluss, vorzeitiger Adminwechsel, Wiederholung derselben Karte,
   Verbindungsabbruch und Serverrestart werden unter dieser Serverversion beobachtet.
5. Seedingphase, Nachrichtenlängen und Broadcastdarstellung werden im Spiel geprüft.

Ohne diese Prüfungen ist die Integration lokal getestet, aber die konkrete
Vietnam-Serverimplementierung noch nicht als produktiv verifiziert ausgewiesen.
