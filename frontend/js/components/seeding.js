import { PlayersComponent } from './players.js?v=0.11.3';
import { ApiService } from '../services/api.js?v=0.11.3';

export class SeedingComponent {
    static maps = [
        { name: 'Dak To Airfield', id: 'wdevd_warfare_day', axis: 'X', blue: 'Links', verified: true },
        { name: 'Quang Ngai', id: 'wdevb_warfare_day', axis: 'X', blue: 'Links', verified: true },
        { name: 'Cam Ranh Port', id: 'wdeve_warfare_day', axis: 'X', blue: 'Links', verified: true },
        { name: 'Van Tuong', id: 'wdeva_warfare_day', axis: 'X umgekehrt', blue: 'Rechts', verified: true },
        { name: 'Hue Outskirts', id: 'wdevc_warfare_day', axis: 'Y', blue: 'Unten', verified: true },
        { name: 'Thanh Hoa Bridge', id: 'wdevf_warfare_day', axis: 'Y', blue: 'Unten', verified: true },
        { name: 'Khe Sanh', id: 'wdevg_warfare_day', axis: 'X', blue: 'Links', verified: true }
    ];

    static init() {
        window.showSeedingPage = () => this.render();
    }

    static async refreshLive() {
        const mapElement = document.getElementById('seedCurrentMap');
        const countElement = document.getElementById('seedPlayerCount');
        const modeElement = document.getElementById('seedGameMode');
        const errorElement = document.getElementById('seedLiveError');

        if (!mapElement) return;

        try {
            errorElement.textContent = 'Lade aktuelle Serverdaten...';

            const result = await ApiService.executeCommand({
                name: 'GetSessionData',
                method: 'GET',
                path: '/api/v2/server?type=session'
            });

            if (!result.success) {
                throw new Error(result.error || 'Serveranfrage fehlgeschlagen');
            }

            const data = typeof result.data === 'string'
                ? JSON.parse(result.data)
                : result.data;

            if (!data || typeof data !== 'object') {
                throw new Error('Ungueltige Serverantwort');
            }

            mapElement.textContent = data.mapName || data.mapId || 'Unbekannt';
            countElement.textContent = data.playerCount ?? '--';
            modeElement.textContent = data.gameMode || 'Unbekannt';
            errorElement.textContent = 'Serverdaten erfolgreich abgerufen.';
        } catch (error) {
            errorElement.textContent = 'Fehler: ' + error.message;
        }
    }
    static liveInterval = null;

    static async refreshAutomod() {
        const statusEl = document.getElementById('seedAutomodStatus');
        const warningsEl = document.getElementById('seedAutomodWarnings');
        if (!statusEl || !warningsEl) {
            this.stopLiveRefresh();
            return;
        }

        try {
            const response = await fetch('/api/v2/seeding/status', {
                cache: 'no-store'
            });

            if (!response.ok) {
                throw new Error('Status nicht erreichbar: HTTP ' + response.status);
            }

            const data = await response.json();

            const limit = document.getElementById('seedConfiguredLimit');
            const limitDetail = document.getElementById('seedConfiguredLimitDetail');
            if (limit) limit.textContent = data.playerLimit;
            if (limitDetail) limitDetail.textContent = 'Seeding unter ' + data.playerLimit + ' Spielern (Laufzeitwert)';
            // Live-Serverdaten aktualisieren
            const mapNames = {
                "wdevd_warfare_day": "Dak To Airfield",
                "wdevb_warfare_day": "Quang Ngai",
                "wdeve_warfare_day": "Cam Ranh Port",
                "wdeva_warfare_day": "Van Tuong",
                "wdevc_warfare_day": "Hue Outskirts",
                "wdevf_warfare_day": "Thanh Hoa Bridge",
                "wdevg_warfare_day": "Khe Sanh"
            };

            const currentMap = document.getElementById('seedCurrentMap');
            const playerCount = document.getElementById('seedPlayerCount');
            const gameMode = document.getElementById('seedGameMode');

            if (currentMap) {
                currentMap.textContent = mapNames[data.mapId] || data.mapId || 'Unbekannt';
            }

            if (playerCount) {
                playerCount.textContent = `${data.playerCount} / ${data.playerLimit}`;
            }

            if (gameMode) {
                gameMode.textContent = data.gameMode || 'Unbekannt';
            }

            const automodStatus = document.querySelector(
                '.seeding-stat:has(#seedGameMode) + .seeding-stat strong'
            );

            if (automodStatus) {
                automodStatus.textContent = data.state === 'active'
                    ? (data.punishEnabled ? 'Live Punishment' : 'Warnung / Simulation')
                    : 'Pausiert';
            }

            statusEl.textContent = data.state === 'active'
                ? 'Aktiv'
                : 'Pausiert';

            const warnings = Array.isArray(data.activeWarnings)
                ? data.activeWarnings
                : [];

            warningsEl.replaceChildren();

            if (warnings.length === 0) {
                warningsEl.textContent = 'Keine aktiven Verwarnungen';
                return;
            }

            for (const warning of warnings) {
                const row = document.createElement('div');
                row.className = 'seeding-warning-row';

                const name = document.createElement('strong');
                name.translate = false;
                name.textContent = warning.playerName || 'Unbekannt';

                const detail = document.createElement('span');
                const team = warning.team === 1 ? 'USA'
                    : warning.team === 6 ? 'Vietnam'
                    : 'Team ' + warning.team;

                detail.textContent = warning.punishmentDue
                    ? `${team} | Punishment faellig (Simulation)`
                    : `${team} | Noch ${Number(warning.remainingSeconds || 0).toFixed(1)} Sekunden`;

                row.append(name, detail);
                warningsEl.appendChild(row);
            }
        } catch (error) {
            statusEl.textContent = 'Offline / keine aktuellen Daten';
            warningsEl.textContent = error.message;
        }
    }

    static stopLiveRefresh() {
        if (this.liveInterval !== null) {
            clearInterval(this.liveInterval);
            this.liveInterval = null;
        }
    }

    static startLiveRefresh() {
        this.stopLiveRefresh();
        this.refreshAutomod();
        this.liveInterval = setInterval(() => this.refreshAutomod(), 2000);
    }
    static render() {
        PlayersComponent.stopRefresh();

        document.querySelectorAll('.menu-button').forEach(button => {
            button.classList.remove('active');
        });

        document.getElementById('seedingMenuBtn')?.classList.add('active');

        const container = document.getElementById('interfaceCard');
        if (!container) return;

        container.innerHTML = `
            <div class="card seeding-page">
                <div class="seeding-header">
                    <div>
                        <h2>Seeding Manager</h2>
                        <p>Hell Let Loose Vietnam - Automod</p>
                    </div>

                </div>

                <div class="seeding-stats">
                    <div class="seeding-stat">
                        <span>Spielergrenze</span>
                        <strong id="seedConfiguredLimit">–</strong>
                        <small id="seedConfiguredLimitDetail">Laufzeitwerte werden geladen</small>
                    </div>
                    <div class="seeding-stat">
                        <span>Countdown</span>
                        <strong>10s</strong>
                        <small>Zeit zur Rueckkehr</small>
                    </div>
                    <div class="seeding-stat">
                        <span>Grenztoleranz</span>
                        <strong>250</strong>
                        <small>Weltkoordinaten</small>
                    </div>
                    <div class="seeding-stat">
                        <span>Kartenprofile</span>
                        <strong>6</strong>
                        <small>4 X / 2 Y</small>
                    </div>
                </div>

                <h3>Live-Serverdaten</h3>

                <div class="seeding-stats">
                    <div class="seeding-stat">
                        <span>Aktuelle Karte</span>
                        <strong id="seedCurrentMap" style="font-size:18px">Wird geladen</strong>
                    </div>
                    <div class="seeding-stat">
                        <span>Spieler online</span>
                        <strong id="seedPlayerCount">--</strong>
                    </div>
                    <div class="seeding-stat">
                        <span>Spielmodus</span>
                        <strong id="seedGameMode" style="font-size:18px">--</strong>
                    </div>
                    <div class="seeding-stat">
                        <span>Automod-Status</span>
                        <strong style="font-size:18px">Nicht angebunden</strong>
                    </div>
                </div>

                <button class="menu-button" id="seedRefreshButton"
                        onclick="refreshSeedingLive()">
                    Serverdaten aktualisieren
                </button>

                <p id="seedLiveError" style="margin:12px 0 25px;color:var(--text-muted)"></p>

                <h3>Live Automod Control</h3>
                <div class="seeding-stats">
                    <div class="seeding-stat">
                        <span>Monitorstatus</span>
                        <strong id="seedAutomodStatus" style="font-size:18px">Verbinde...</strong>
                    </div>
                    <div class="seeding-stat" style="grid-column:span 2">
                        <span>Aktive Seeding-Verwarnungen</span>
                        <div id="seedAutomodWarnings">Wird geladen...</div>
                    </div>
                </div>
                <h3>Warfare-Kartenprofile</h3>

                <div class="seeding-table-wrap">
                    <table class="seeding-table">
                        <thead>
                            <tr>
                                <th>Karte</th>
                                <th>Achse</th>
                                <th>Blau startet</th>
                                <th>Live-Freigabe</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.maps.map(map => `
                                <tr>
                                    <td>
                                        <strong translate="no">${map.name}</strong>
                                        <small>${map.id}</small>
                                    </td>
                                    <td>${map.axis}</td>
                                    <td>${map.blue}</td>
                                    <td>
                                        <span class="seeding-pill ${map.verified ? 'verified' : ''}">
                                            ${map.verified ? 'Live freigegeben' : 'Nur Simulation'}
                                        </span>
                                    </td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>
                <div class="version-footer">
    <div class="footer-left">
        <div>
            <strong>ReisfeldRCON Suite</strong> · Technik: BAMPF
        </div>
        <div>Based on Slappy's HLL RCON. Evolved for Vietnam.</div>
        <div>Because community tools shouldn't come with a subscription.</div>
    </div>
    <div class="footer-right">
        Original by
        <a href="https://discord.com/users/392644735355060225"
           target="_blank" rel="noopener noreferrer"
           class="footer-link">SLAPPY</a>
        <span class="footer-separator">•</span>
        <a href="https://hllrcon.com"
           target="_blank" rel="noopener noreferrer"
           class="footer-link">hllrcon.com</a>
        <span class="footer-separator">•</span>
        <a href="https://github.com/Sledro/hllrcon"
           target="_blank" rel="noopener noreferrer"
           class="footer-link">GitHub</a>
    </div>
</div>
            </div>
        `;
        this.startLiveRefresh();
    }
}
window.showSeedingPage = () => SeedingComponent.render();

window.refreshSeedingLive = () => SeedingComponent.refreshLive();



