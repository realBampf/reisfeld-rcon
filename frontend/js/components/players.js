import { I18n } from '../core/i18n.js?v=0.11.3';
// Players management component
// Displays and manages connected players

import { ApiService } from '../services/api.js?v=0.11.3';
import { ResponseComponent } from './response.js?v=0.11.3';
import { FormattingUtils } from '../utils/formatting.js?v=0.11.3';

export class PlayersComponent {
    static currentPlayers = [];
    static refreshInterval = null;
    static timerInterval = null;
    static lastRemainingTime = null;

    // Render the players page
    static renderPlayersPage() {
        const interfaceCard = document.getElementById('interfaceCard');
        if (!interfaceCard) return;

        // Update menu button states
        this.setActiveMenuButton('liveViewMenuBtn');
        this.startRefresh();

        // Use full width layout for players view (same width as menu bar)
        interfaceCard.innerHTML = `
            <div class="players-width">
                <div class="card players-card">
                    <div class="players-header">
                        <h2>Live View</h2>
                        <div class="header-actions">
                            <button class="copy-button small" onclick="refreshLiveView()">
                                <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                                    <path d="M17.65 6.35C16.2 4.9 14.21 4 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08c-.82 2.33-3.04 4-5.65 4-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z"/>
                                </svg>
                                Refresh
                            </button>
                        </div>
                    </div>
                    
                    <!-- Live Match Data Section -->
                    <div class="live-match-data" id="liveMatchData">
                        <div class="loading-message">Loading match data...</div>
                    </div>
                    
                    <!-- Players Section -->
                    <div class="players-section">
                        <div class="players-section-header">
                            <h3>Connected Players</h3>
                            <div class="players-count" id="playersCount">0 players</div>
                        </div>
                        <div class="players-content" id="playersContent">
                            <div class="loading-message">Loading players...</div>
                        </div>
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
            </div>
        `;

        // Load both match data and players
        this.loadMatchData();
        this.loadPlayers();

        // Update version in players footer
        this.updateVersionFooter('appVersionPlayers');
    }

    // Load and display players
    static async loadPlayers() {
        const content = document.getElementById('playersContent');
        if (!content) return;

        try {
            // Only show loading on first render
            if (!content.querySelector('#reisfeldTeamGrid')) {
                content.innerHTML = '<div class="loading-message">Loading players...</div>';
            }

            // Get players data
            const result = await ApiService.executeCommand({
                name: 'GetPlayers',
                method: 'GET',
                path: '/api/v2/server?type=players'
            });

            if (result.success && result.data) {
                let playersData = result.data;

                // Handle different response formats
                if (playersData.players) {
                    playersData = playersData.players;
                } else if (Array.isArray(playersData)) {
                    // Already an array
                } else if (typeof playersData === 'string') {
                    try {
                        playersData = JSON.parse(playersData);
                        if (playersData.players) {
                            playersData = playersData.players;
                        }
                    } catch (e) {
                        throw new Error('Invalid player data format');
                    }
                }

                this.currentPlayers = playersData;
                this.renderPlayersList(playersData);
            } else {
                if (!content.querySelector('#reisfeldTeamGrid')) content.textContent = 'Failed to load players: ' + (result.error || 'Unknown error');
            }
        } catch (error) {
            if (!content.querySelector('#reisfeldTeamGrid')) content.textContent = 'Error loading players: ' + error.message;
        }
    }

    // Stable two-team live roster. Existing rows survive the 5-second refresh.
    static renderPlayersList(players) {
        const content = document.getElementById('playersContent');
        if (!content || !Array.isArray(players)) return;

        this.currentPlayers = players;

        // Live-Spielersuche: Auch nach jedem Refresh erhalten
        const searchInput = document.querySelector('#reisfeldPlayerSearch');
        const query = (searchInput?.value || '').trim().toLowerCase();

        const applyPlayerSearch = () => {
            const value = (searchInput?.value || '').trim().toLowerCase();
            document.querySelectorAll('.reisfeld-player-row').forEach(row => {
                const player = this.currentPlayers.find(
                    p => String(p.iD) === row.dataset.playerId
                );
                const searchable = [
                    player?.name,
                    player?.iD,
                    player?.steamId,
                    player?.eosId
                ].filter(Boolean).join(' ').toLowerCase();

                row.hidden = Boolean(value) && !searchable.includes(value);
                row.style.display = row.hidden ? 'none' : '';
            });
        };

        if (searchInput && !searchInput.dataset.searchInitialized) {
            searchInput.addEventListener('input', applyPlayerSearch);
            searchInput.dataset.searchInitialized = 'true';
        }

        requestAnimationFrame(applyPlayerSearch);
        const count = document.getElementById('playersCount');
        if (count) count.textContent = `${players.length} players`;

        if (!content.querySelector('#reisfeldTeamGrid')) {
            content.innerHTML = `
                <div class="reisfeld-roster-bar">
                    <input id="reisfeldPlayerSearch" type="search" placeholder="Spielername oder ID suchen ..." aria-label="Spieler suchen" autocomplete="off">
                    <span id="reisfeldVisibleCount"></span>
                </div>
                <div id="reisfeldTeamGrid" class="reisfeld-team-grid">
                    <section class="reisfeld-team" data-team="0">
                        <header><strong>TEAM 1</strong><span class="reisfeld-team-count" id="reisfeldCount0">0 Spieler</span></header>
                        <div class="reisfeld-team-scroll" id="reisfeldRows0"></div>
                    </section>
                    <section class="reisfeld-team" data-team="1">
                        <header><strong>TEAM 2</strong><span class="reisfeld-team-count" id="reisfeldCount1">0 Spieler</span></header>
                        <div class="reisfeld-team-scroll" id="reisfeldRows1"></div>
                    </section>
                </div>
                <div id="reisfeldSpectators" class="reisfeld-spectators" hidden></div>
                <div id="reisfeldPlayerMenu" class="reisfeld-player-menu" hidden role="menu"></div>`;
            const search = content.querySelector('#reisfeldPlayerSearch');
            search.addEventListener('input', () => this.filterTeamRows());
            content.addEventListener('contextmenu', (event) => {
                const row = event.target.closest('.reisfeld-player-row');
                if (!row || !content.contains(row)) return;
                event.preventDefault();
                this.showPlayerContextMenu(row.dataset.playerId, event.clientX, event.clientY);
            });
            content.addEventListener('click', (event) => {
                const button = event.target.closest('[data-reisfeld-actions]');
                if (button) {
                    const row = button.closest('.reisfeld-player-row');
                    if (row) this.showPlayerContextMenu(row.dataset.playerId, button.getBoundingClientRect().left, button.getBoundingClientRect().bottom);
                }
            });
            if (!this.reisfeldCloseMenuHandler) {
                this.reisfeldCloseMenuHandler = (event) => {
                    const menu = document.getElementById('reisfeldPlayerMenu');
                    if (menu && !menu.contains(event.target) && !event.target.closest('[data-reisfeld-actions]')) menu.hidden = true;
                };
                document.addEventListener('click', this.reisfeldCloseMenuHandler);
                document.addEventListener('keydown', (event) => {
                    if (event.key === 'Escape') {
                        const menu = document.getElementById('reisfeldPlayerMenu');
                        if (menu) menu.hidden = true;
                    }
                });
            }
        }

        const byId = new Map(players.filter(p => p.iD != null).map(p => [String(p.iD), p]));
        const allRows = [...content.querySelectorAll('.reisfeld-player-row')];
        for (const row of allRows) {
            if (!byId.has(row.dataset.playerId)) row.remove();
        }

        const sorted = [...byId.values()].sort((a,b) =>
            String(a.name || '').localeCompare(String(b.name || ''), I18n.locale, {sensitivity:'base'}));
        for (const player of sorted) {
            const id = String(player.iD);
            const team = Number(player.team);
            const target = content.querySelector(team === 1 ? '#reisfeldRows0' : team === 6 ? '#reisfeldRows1' : '#reisfeldSpectators');
            let row = [...content.querySelectorAll('.reisfeld-player-row')].find(r => r.dataset.playerId === id);
            if (!row) {
                row = document.createElement('div');
                row.className = 'reisfeld-player-row';
                row.dataset.playerId = id;
                row.innerHTML = `<span class="reisfeld-player-name"></span><span class="reisfeld-player-meta"></span><button type="button" class="reisfeld-row-more" data-reisfeld-actions aria-label="Spieleraktionen" title="Spieleraktionen">...</button>`;
                target.appendChild(row);
            } else if (row.parentElement !== target) {
                target.appendChild(row); // Only move rows when players switch teams.
            }
            const name = row.querySelector('.reisfeld-player-name');
            name.textContent = player.name || 'Unbekannt';
            name.title = `${player.name || ''} | ID: ${id}`;
            const meta = row.querySelector('.reisfeld-player-meta');
            meta.textContent = `LVL ${player.level ?? 0} | ${player.stats?.infantryKills ?? 0}/${player.stats?.deaths ?? 0} K/D | ${this.getTotalScore(player.scoreData)} P | ${this.getRoleName(player.role)}`;
        }

        content.querySelector('#reisfeldCount0').textContent = `${players.filter(p => Number(p.team) === 1).length} Spieler`;
        content.querySelector('#reisfeldCount1').textContent = `${players.filter(p => Number(p.team) === 6).length} Spieler`;
        const spectators = content.querySelector('#reisfeldSpectators');
        spectators.hidden = spectators.children.length === 0;
        this.filterTeamRows();
    }

    static filterTeamRows() {
        const content = document.getElementById('playersContent');
        if (!content) return;
        const term = (content.querySelector('#reisfeldPlayerSearch')?.value || '').trim().toLocaleLowerCase();
        let visible = 0;
        for (const row of content.querySelectorAll('.reisfeld-player-row')) {
            const id = row.dataset.playerId;
            const player = this.currentPlayers.find(p => String(p.iD) === id);
            const hit = !!player && (`${player.name || ''} ${id}`.toLocaleLowerCase().includes(term));
            row.hidden = !hit;
            if (hit) visible++;
        }
        const indicator = content.querySelector('#reisfeldVisibleCount');
        if (indicator) indicator.textContent = `${visible} sichtbar`;
    }

    static showPlayerContextMenu(playerId, x, y) {
        const content = document.getElementById('playersContent');
        const menu = content?.querySelector('#reisfeldPlayerMenu');
        const player = this.currentPlayers.find(p => String(p.iD) === playerId);
        if (!menu || !player) return;
        menu.replaceChildren();
        const heading = document.createElement('div');
        heading.className = 'reisfeld-menu-heading';
        heading.translate = false;
        heading.textContent = player.name || playerId;
        menu.appendChild(heading);
        const actions = [
            ['Nachricht senden', 'messagePlayer'],
            ['Punish', 'punishPlayer'],
            ['Team wechseln', 'switchPlayerTeam'],
            ['Kick', 'kickPlayer'],
            ['Ban', 'banPlayer']
        ];
        for (const [label, method] of actions) {
            const button = document.createElement('button');
            button.type = 'button';
            button.textContent = label;
            button.addEventListener('click', () => {
                menu.hidden = true;
                this[method](playerId, player.name || playerId);
            });
            menu.appendChild(button);
        }
        menu.hidden = false;
        menu.style.left = `${Math.max(8, Math.min(x, window.innerWidth - menu.offsetWidth - 8))}px`;
        menu.style.top = `${Math.max(8, Math.min(y, window.innerHeight - menu.offsetHeight - 8))}px`;
    }

    // Get role name from role number
    static getRoleName(roleId) {
        const roles = {
            0: 'No Role',
            1: 'Rifleman',
            2: 'Assault',
            3: 'Automatic Rifleman',
            4: 'Medic',
            5: 'Support',
            6: 'Heavy MG',
            7: 'Anti-Tank',
            8: 'Engineer',
            9: 'Officer',
            10: 'Tank Commander',
            11: 'Crewman',
            12: 'Spotter',
            13: 'Sniper',
            14: 'Commander'
        };
        return I18n.t(roles[roleId] || `Role ${roleId}`);
    }

    // Categorize K/D ratio for color coding
    static getKDRCategory(kdr) {
        const ratio = parseFloat(kdr);
        if (ratio >= 2.0) return 'high';
        if (ratio >= 1.0) return 'medium';
        return 'low';
    }

    // Categorize score for color coding
    static getScoreCategory(score) {
        if (score >= 1000) return 'high';
        if (score >= 500) return 'medium';
        return 'low';
    }

    // Categorize level for color coding
    static getLevelCategory(level) {
        if (level >= 100) return 'veteran';
        if (level >= 50) return 'experienced';
        if (level >= 25) return 'intermediate';
        return 'novice';
    }

    // Toggle player details row
    static togglePlayerDetails(rowId) {
        const detailsRow = document.getElementById(rowId);
        if (detailsRow) {
            const isVisible = detailsRow.style.display !== 'none';

            // Close all other detail rows
            const allDetailRows = document.querySelectorAll('.player-details-row');
            allDetailRows.forEach(row => {
                if (row.id !== rowId) {
                    row.style.display = 'none';
                }
            });

            // Toggle the clicked row
            detailsRow.style.display = isVisible ? 'none' : 'table-row';
        }
    }

    // Show player details in right panel
    static showPlayerDetails(playerId, playerName, playerIndex) {
        const player = this.currentPlayers[playerIndex];
        if (!player) return;

        const detailsPanel = document.getElementById('playerDetails');
        if (!detailsPanel) return;

        const kills = player.stats?.infantryKills ?? 0;
        const deaths = player.stats?.deaths ?? 0;
        const level = player.level || 0;
        const roleName = this.getRoleName(player.role);
        const team = player.team === 6 ? 'Axis' : player.team === 1 ? 'Allies' : 'Spectator';
        const teamClass = player.team === 6 ? 'axis' : player.team === 1 ? 'allies' : 'spectator';
        const detailKdr = deaths > 0 ? (kills / deaths).toFixed(2) : kills.toString();

        detailsPanel.innerHTML = `
            <div class="selected-player-details">
                <div class="player-header-section">
                    <h3 class="player-detail-name">
                        ${this.escapeHTML(player.name)}
                        ${player.clanTag ? `<span class="clan-tag">[${this.escapeHTML(player.clanTag)}]</span>` : ''}
                    </h3>
                    <div class="player-badges">
                        <span class="team-badge ${teamClass}">${team}</span>
                        <span class="level-display" data-level="${this.getLevelCategory(level)}">Level ${level}</span>
                        <span class="role-display" data-role="${player.role}">${roleName}</span>
                    </div>
                </div>

                <div class="detail-stats-grid">
                    <div class="stat-group">
                        <h4>Performance</h4>
                        <div class="stat-row">
                            <span class="stat-name">Kills:</span>
                            <span class="stat-value">${kills}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Deaths:</span>
                            <span class="stat-value">${deaths}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">K/D Ratio:</span>
                            <span class="kdr-display" data-kdr="${this.getKDRCategory(detailKdr)}">${detailKdr}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Total Score:</span>
                            <span class="score-display" data-score="${this.getScoreCategory(this.getTotalScore(player.scoreData))}">${this.getTotalScore(player.scoreData)}</span>
                        </div>
                    </div>

                    <div class="stat-group">
                        <h4>Score Breakdown</h4>
                        <div class="stat-row">
                            <span class="stat-name">Combat:</span>
                            <span class="stat-value">${player.scoreData?.cOMBAT || 0}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Defense:</span>
                            <span class="stat-value">${player.scoreData?.defense || 0}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Offense:</span>
                            <span class="stat-value">${player.scoreData?.offense || 0}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Support:</span>
                            <span class="stat-value">${player.scoreData?.support || 0}</span>
                        </div>
                    </div>

                    <div class="stat-group">
                        <h4>Player Info</h4>
                        <div class="stat-row">
                            <span class="stat-name">Platform:</span>
                            <span class="platform-badge" data-platform="${(player.platform || 'unk').toLowerCase()}">${(player.platform || 'UNK').toUpperCase()}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Squad:</span>
                            <span class="stat-value">${player.platoon ? `<span class="squad-display">${player.platoon}</span>` : 'No Squad'}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Loadout:</span>
                            <span class="stat-value">${player.loadout || 'Standard Issue'}</span>
                        </div>
                        <div class="stat-row">
                            <span class="stat-name">Position:</span>
                            <span class="stat-value">X:${player.worldPosition?.x || 0} Y:${player.worldPosition?.y || 0} Z:${player.worldPosition?.z || 0}</span>
                        </div>
                    </div>
                </div>

                <div class="player-actions-section">
                    <h4>Admin Actions</h4>
                    <div class="detail-actions-grid">
                        <button class="detail-action-btn message-action" onclick="messagePlayer('${player.iD}', '${this.escapeHTML(player.name)}')">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M20 2H4c-1.1 0-1.99.9-1.99 2L2 22l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zm-2 12H6v-2h12v2zm0-3H6V9h12v2zm0-3H6V6h12v2z"/>
                            </svg>
                            Message Player
                        </button>
                        <button class="detail-action-btn kick-action" onclick="kickPlayer('${player.iD}', '${this.escapeHTML(player.name)}')">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/>
                            </svg>
                            Kick Player
                        </button>
                    </div>
                    
                    <div class="player-ids">
                        <div class="id-section">
                            <span class="id-label">Player ID:</span>
                            <span class="player-id selectable">${player.iD}</span>
                        </div>
                        <div class="id-section">
                            <span class="id-label">EOS ID:</span>
                            <span class="player-id selectable">${player.eosId || 'N/A'}</span>
                        </div>
                    </div>
                </div>
            </div>
        `;
    }

    // Render detailed player information (compact for table)
    static renderPlayerDetails(player) {
        return `
            <div class="player-details-section">
                <div class="details-grid">
                    <div class="detail-group">
                        <h4>Basic Info</h4>
                        <div class="detail-item">
                            <span class="detail-label">Loadout:</span>
                            <span class="detail-value">${player.loadout || 'Standard Issue'}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">EOS ID:</span>
                            <span class="detail-value player-id">${player.eosId || 'N/A'}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Player ID:</span>
                            <span class="detail-value player-id">${player.iD}</span>
                        </div>
                    </div>
                    <div class="detail-group">
                        <h4>Score Breakdown</h4>
                        <div class="score-breakdown">
                            <div class="score-item">
                                <span class="score-type">Combat:</span>
                                <span class="score-num">${player.scoreData?.cOMBAT || 0}</span>
                            </div>
                            <div class="score-item">
                                <span class="score-type">Defense:</span>
                                <span class="score-num">${player.scoreData?.defense || 0}</span>
                            </div>
                            <div class="score-item">
                                <span class="score-type">Offense:</span>
                                <span class="score-num">${player.scoreData?.offense || 0}</span>
                            </div>
                            <div class="score-item">
                                <span class="score-type">Support:</span>
                                <span class="score-num">${player.scoreData?.support || 0}</span>
                            </div>
                        </div>
                    </div>
                    <div class="detail-group">
                        <h4>Position</h4>
                        <div class="detail-item">
                            <span class="detail-label">Coordinates:</span>
                            <span class="detail-value">X: ${player.worldPosition?.x || 0}, Y: ${player.worldPosition?.y || 0}, Z: ${player.worldPosition?.z || 0}</span>
                        </div>
                    </div>
                </div>
            </div>
        `;
    }

    // Calculate total score
    static getTotalScore(scoreData) {
        if (!scoreData) return 0;
        return (scoreData.cOMBAT || 0) +
            (scoreData.defense || 0) +
            (scoreData.offense || 0) +
            (scoreData.support || 0);
    }

    // Escape HTML to prevent XSS
    static escapeHTML(text) {
        const div = document.createElement('div');
        div.textContent = text || '';
        return div.innerHTML;
    }

    // Set active menu button state
    static setActiveMenuButton(activeButtonId) {
        // Stop auto-refresh when leaving live view
        if (activeButtonId !== 'liveViewMenuBtn') {
            this.stopRefresh();
        }

        // Remove active class from all menu buttons
        const menuButtons = document.querySelectorAll('.menu-button');
        menuButtons.forEach(btn => btn.classList.remove('active'));

        // Add active class to the specified button
        const activeButton = document.getElementById(activeButtonId);
        if (activeButton) {
            activeButton.classList.add('active');
        }
    }


    // Player action handlers
    static async messagePlayer(playerId, playerName) {
        const message = I18n.prompt(`Send message to ${playerName}:`);
        if (!message) return;

        try {
            const result = await ApiService.executeCommand({
                name: 'MessagePlayer',
                method: 'POST',
                path: '/api/v2/players/:id/message'
            }, {
                player_id: playerId,
                message: message
            });

            if (result.success) {
                ResponseComponent.showSuccess(`Message sent to ${playerName}`);
            } else {
                ResponseComponent.showError(`Failed to message player: ${result.error}`);
            }
        } catch (error) {
            ResponseComponent.showError(`Error messaging player: ${error.message}`);
        }
    }

    static async banPlayer(playerId, playerName) {
        const choice = I18n.prompt(
            `Ban fuer ${playerName}:` + "\n" +
            "1 = Temporaer (Stunden)\n" +
            "2 = Permanent\n\n" +
            "Bitte 1 oder 2 eingeben:"
        );

        if (choice === null) return;
        if (choice !== '1' && choice !== '2') {
            I18n.alert('Ungueltige Auswahl.');
            return;
        }

        let duration = null;

        if (choice === '1') {
            const input = I18n.prompt('Ban-Dauer in Stunden:', '24');
            if (input === null) return;

            duration = Number(input.trim());

            if (!Number.isSafeInteger(duration) || duration <= 0) {
                I18n.alert('Bitte eine gueltige Anzahl Stunden eingeben.');
                return;
            }
        }

        const reason = I18n.prompt(`Ban-Grund fuer ${playerName}:`);
        if (reason === null) return;
        if (!reason.trim()) {
            I18n.alert('Ein Ban-Grund ist erforderlich.');
            return;
        }

        const adminName = I18n.prompt('Adminname:', '');
        if (adminName === null) return;
        if (!adminName.trim()) {
            I18n.alert('Ein Adminname ist erforderlich.');
            return;
        }

        const permanent = choice === '2';
        const description = permanent
            ? 'PERMANENT'
            : `${duration} Stunde(n)`;

        if (!I18n.confirm(
            `Spieler: ${playerName}\n` +
            `Ban: ${description}\n` +
            `Grund: ${reason}\n` +
            `Admin: ${adminName}\n\n` +
            'BAN WIRKLICH AUSFUEHREN?'
        )) return;

        const command = {
            name: permanent ? 'PermanentBanPlayer' : 'TemporaryBanPlayer',
            method: 'POST',
            path: permanent ? '/api/v2/perma-ban' : '/api/v2/temp-ban'
        };

        const body = {
            player_id: playerId,
            reason: reason.trim(),
            admin_name: adminName.trim()
        };

        if (!permanent) body.duration = duration;

        try {
            const result = await ApiService.executeCommand(command, body);

            if (result.success) {
                ResponseComponent.showSuccess(
                    `${playerName} wurde gebannt (${description})`
                );
                setTimeout(() => this.loadPlayers(), 1000);
            } else {
                ResponseComponent.showError(
                    `Ban fehlgeschlagen: ${result.error}`
                );
            }
        } catch (error) {
            ResponseComponent.showError(
                `Ban fehlgeschlagen: ${error.message}`
            );
        }
    }
    static async kickPlayer(playerId, playerName) {
        const reason = I18n.prompt(`Reason for kicking ${playerName}:`) || 'Admin action';
        if (!I18n.confirm(`Kick ${playerName}? Reason: ${reason}`)) return;

        try {
            const result = await ApiService.executeCommand({
                name: 'KickPlayer',
                method: 'POST',
                path: '/api/v2/kick'
            }, {
                player_id: playerId,
                reason: reason
            });

            if (result.success) {
                ResponseComponent.showSuccess(`${playerName} has been kicked`);
                // Refresh players list
                setTimeout(() => this.loadPlayers(), 1000);
            } else {
                ResponseComponent.showError(`Failed to kick player: ${result.error}`);
            }
        } catch (error) {
            ResponseComponent.showError(`Error kicking player: ${error.message}`);
        }
    }

    static async punishPlayer(playerId, playerName) {
        const reason = I18n.prompt(`Reason for punishing ${playerName}:`) || 'Admin action';
        if (!I18n.confirm(`Punish ${playerName}? (This will kill their character) Reason: ${reason}`)) return;

        try {
            const result = await ApiService.executeCommand({
                name: 'PunishPlayer',
                method: 'POST',
                path: '/api/v2/punish'
            }, {
                player_id: playerId,
                reason: reason
            });

            if (result.success) {
                ResponseComponent.showSuccess(`${playerName} has been punished`);
            } else {
                ResponseComponent.showError(`Failed to punish player: ${result.error}`);
            }
        } catch (error) {
            ResponseComponent.showError(`Error punishing player: ${error.message}`);
        }
    }

    static async switchPlayerTeam(playerId, playerName) {
        const choice = I18n.prompt(
            `Teamwechsel fuer ${playerName}:` + "\n" +
            "1 = Sofort\n" +
            "0 = Beim naechsten Tod\n\n" +
            "Bitte 1 oder 0 eingeben:"
        );
        if (choice === null) return;
        if (choice !== '0' && choice !== '1') {
            I18n.alert('Ungueltige Auswahl. Bitte 0 oder 1 eingeben.');
            return;
        }
        const forceMode = Number(choice);
        if (!I18n.confirm(`Teamwechsel fuer ${playerName} wirklich ausfuehren?`)) return;

        try {
            const result = await ApiService.executeCommand({
                name: 'ForceTeamSwitch',
                method: 'POST',
                path: '/api/v2/force-team-switch'
            }, {
                player_id: playerId,
                force_mode: forceMode
            });

            if (result.success) {
                ResponseComponent.showSuccess(`${playerName} team switch initiated`);
            } else {
                ResponseComponent.showError(`Failed to switch player team: ${result.error}`);
            }
        } catch (error) {
            ResponseComponent.showError(`Error switching player team: ${error.message}`);
        }
    }

    // Update version information in footer using cached data
    static updateVersionFooter(versionElementId) {
        if (window.appVersionData) {
            const versionEl = document.getElementById(versionElementId);
            const githubLinkEl = document.getElementById("githubLink");

            if (versionEl) {
                versionEl.textContent = window.appVersionData.version;
                versionEl.href = window.appVersionData.githubUrl;
                versionEl.title = window.appVersionData.title;
            }

            if (githubLinkEl) {
                githubLinkEl.href = window.appVersionData.githubUrl;
            }
        }
    }

    // Load live match data
    static async loadMatchData() {
        const matchContainer = document.getElementById('liveMatchData');
        if (!matchContainer) return;

        try {
            // Only show loading on first render
            if (!matchContainer.querySelector('.match-data-grid')) {
                matchContainer.innerHTML = '<div class="loading-message">Loading match data...</div>';
            }

            // Fetch session data (scores, time, map info)
            const sessionResult = await ApiService.executeCommand({
                name: 'GetSessionData',
                method: 'GET',
                path: '/api/v2/server?type=session'
            });

            // Fetch server config (current map, etc.)
            const configResult = await ApiService.executeCommand({
                name: 'GetServerConfig',
                method: 'GET',
                path: '/api/v2/server?type=serverconfig'
            });

            if (sessionResult.success && configResult.success) {
                this.renderMatchData(sessionResult.data, configResult.data);
            } else {
                matchContainer.innerHTML = '<div class="error-message">Failed to load match data</div>';
            }
        } catch (error) {
            console.error('Error loading match data:', error);
            matchContainer.innerHTML = '<div class="error-message">Error loading match data</div>';
        }
    }

    // Render match data
    static renderMatchData(sessionData, configData) {
        const matchContainer = document.getElementById('liveMatchData');
        if (!matchContainer) return;

        try {
            // Parse the data (adjust based on actual API response structure)
            let currentMap = 'Unknown Map';
            let timeRemaining = 'Unknown';
            let alliedScore = 0;
            let axisScore = 0;
            let maxPlayers = 100;
            let currentPlayers = 0;

            // Handle different possible response formats
            if (typeof configData === 'string') {
                configData = JSON.parse(configData);
            }
            if (typeof sessionData === 'string') {
                sessionData = JSON.parse(sessionData);
            }

            // Extract data from HLL RCON response
            currentMap = sessionData?.mapName || sessionData?.mapId || 'Unknown Map';
            timeRemaining = sessionData?.remainingMatchTime ?? 'Unknown';
            if (typeof timeRemaining === 'number') {
                this.lastRemainingTime = timeRemaining;
            }
            alliedScore = sessionData?.alliedScore || 0;
            axisScore = sessionData?.axisScore || 0;
            maxPlayers = sessionData?.maxPlayerCount || 100;
            currentPlayers = sessionData?.playerCount || 0;

            // Update in-place if grid already exists, otherwise build it
            const existing = matchContainer.querySelector('.match-data-grid');
            if (existing) {
                existing.querySelector('.map-card .card-value').textContent = this.formatMapName(currentMap);
                existing.querySelector('.time-card .card-value').textContent = this.formatTimeRemaining(timeRemaining);
                existing.querySelector('.allied-score').textContent = alliedScore;
                existing.querySelector('.axis-score').textContent = axisScore;
                existing.querySelector('.players-card-data .card-value').textContent = `${currentPlayers}/${maxPlayers}`;
                existing.querySelector('.progress-bar').style.width = `${Math.min((currentPlayers / maxPlayers) * 100, 100)}%`;
            } else {
                matchContainer.innerHTML = `
                    <div class="match-data-grid">
                        <div class="match-data-card map-card">
                            <div class="card-icon"><svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polygon points="3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21 3 6"/><line x1="9" y1="3" x2="9" y2="18"/><line x1="15" y1="6" x2="15" y2="21"/></svg></div>
                            <div class="card-content">
                                <div class="card-label">Current Map</div>
                                <div class="card-value" translate="no">${this.formatMapName(currentMap)}</div>
                            </div>
                        </div>
                        <div class="match-data-card time-card">
                            <div class="card-icon"><svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg></div>
                            <div class="card-content">
                                <div class="card-label">Time Remaining</div>
                                <div class="card-value">${this.formatTimeRemaining(timeRemaining)}</div>
                            </div>
                        </div>
                        <div class="match-data-card score-card">
                            <div class="card-icon"><svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8 21h8M12 17v4M7 4h10v7a5 5 0 0 1-10 0V4Z"/><path d="M7 6H4v3a4 4 0 0 0 4 4M17 6h3v3a4 4 0 0 1-4 4"/></svg></div>
                            <div class="card-content">
                                <div class="card-label">Score</div>
                                <div class="card-value">
                                    <span class="allied-score">${alliedScore}</span>
                                    <span class="score-separator">-</span>
                                    <span class="axis-score">${axisScore}</span>
                                </div>
                                <div class="score-labels">
                                    <span class="allied-label">Allies</span>
                                    <span class="axis-label">Axis</span>
                                </div>
                            </div>
                        </div>
                        <div class="match-data-card players-card-data">
                            <div class="card-icon"><svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="9" cy="8" r="3"/><path d="M3 20v-2a6 6 0 0 1 12 0v2M17 5a3 3 0 0 1 0 6M19 14a5 5 0 0 1 2 4v2"/></svg></div>
                            <div class="card-content">
                                <div class="card-label">Players</div>
                                <div class="card-value">${currentPlayers}/${maxPlayers}</div>
                                <div class="players-progress">
                                    <div class="progress-bar" style="width: ${Math.min((currentPlayers / maxPlayers) * 100, 100)}%"></div>
                                </div>
                            </div>
                        </div>
                    </div>
                `;
            }
        } catch (error) {
            console.error('Error rendering match data:', error);
            matchContainer.innerHTML = '<div class="error-message">Error displaying match data</div>';
        }
    }

    // Helper method to format map names
    static formatMapName(mapId) {
        const vietnamMaps = {
            'wdeva_warfare_day': 'Van Tuong',
            'wdevb_warfare_day': 'Quang Ngai',
            'wdevc_warfare_day': 'Hue Outskirts',
            'wdevd_warfare_day': 'Dak To Airfield',
            'wdeve_warfare_day': 'Cam Ranh Port',
            'wdevf_warfare_day': 'Thanh Hòa Bridge',
            'wdevg_warfare_day': 'Khe Sanh'
        };

        if (vietnamMaps[mapId]) {
            return vietnamMaps[mapId];
        }
        if (!mapId || mapId === 'Unknown Map') return mapId;

        // Convert map ID to readable name
        return mapId
            .replace(/_/g, ' ')
            .replace(/\b\w/g, l => l.toUpperCase())
            .replace(/Warfare/gi, 'Warfare')
            .replace(/Offensive/gi, 'Offensive')
            .replace(/Skirmish/gi, 'Skirmish');
    }

    // Helper method to format time remaining
    static formatTimeRemaining(timeData) {
        if (!timeData || timeData === 'Unknown') return 'Unknown';

        // Handle different time formats
        if (typeof timeData === 'number') {
            // Assume seconds
            const totalMinutes = Math.floor(timeData / 60);
            const seconds = timeData % 60;
            const hours = Math.floor(totalMinutes / 60);
            const minutes = totalMinutes % 60;

            if (hours > 0) {
                return `${hours}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
            }
            return `${minutes}:${seconds.toString().padStart(2, '0')}`;
        }

        if (typeof timeData === 'string') {
            // Return as-is if it's already formatted
            return timeData;
        }

        return 'Unknown';
    }

    static startRefresh() {
        this.stopRefresh();
        this.refreshInterval = setInterval(() => this.refreshLiveView(), 5000);
        this.timerInterval = setInterval(() => this.tickTimer(), 1000);
    }

    static stopRefresh() {
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
            this.refreshInterval = null;
        }
        if (this.timerInterval) {
            clearInterval(this.timerInterval);
            this.timerInterval = null;
        }
    }

    static tickTimer() {
        if (this.lastRemainingTime == null || this.lastRemainingTime <= 0) return;
        this.lastRemainingTime--;
        const el = document.querySelector('.time-card .card-value');
        if (el) el.textContent = this.formatTimeRemaining(this.lastRemainingTime);
    }

    // Enhanced refresh function for both match data and players
    static async refreshLiveView() {
        await Promise.all([
            this.loadMatchData(),
            this.loadPlayers()
        ]);
    }

    // Initialize players component
    static init() {
        // Set Commands as the default active menu button
        this.setActiveMenuButton('commandsMenuBtn');
        console.log('Players component initialized');
    }
}

// Export global functions for HTML onclick handlers
window.showPlayersPage = () => PlayersComponent.renderPlayersPage();
window.refreshPlayers = () => PlayersComponent.loadPlayers();
window.refreshLiveView = () => PlayersComponent.refreshLiveView();
window.togglePlayerDetails = (rowId) => PlayersComponent.togglePlayerDetails(rowId);
window.messagePlayer = (playerId, playerName) => PlayersComponent.messagePlayer(playerId, playerName);
window.kickPlayer = (playerId, playerName) => PlayersComponent.kickPlayer(playerId, playerName);
window.punishPlayer = (playerId, playerName) => PlayersComponent.punishPlayer(playerId, playerName);
window.switchPlayerTeam = (playerId, playerName) => PlayersComponent.switchPlayerTeam(playerId, playerName);

window.banPlayer = (playerId, playerName) => PlayersComponent.banPlayer(playerId, playerName);
