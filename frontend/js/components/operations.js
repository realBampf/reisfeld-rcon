import { I18n } from '../core/i18n.js?v=0.11.3';

export const STATE_LABELS = {
    ok: 'Aktiv', starting: 'Startet', reconnecting: 'Verbindet neu',
    restarting: 'Neustart', degraded: 'Eingeschränkt', error: 'Fehler',
    stale: 'Keine aktuelle Rückmeldung', unknown: 'Status fehlt', disabled: 'Deaktiviert',
    pending: 'Ausstehend', dispatching: 'Wird vergeben', granted: 'VIP vergeben',
    removing: 'Wird entfernt', expired: 'Abgelaufen', skipped: 'Ausgenommen', review: 'Prüfung nötig', protected: 'Dauerhaft geschützt'
};

export function escapeText(value) {
    return String(value ?? '').replace(/[&<>"']/g, character => ({
        '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    })[character]);
}

function dateText(value) {
    if (!value || String(value).startsWith('0001-')) return 'Noch nicht bestätigt';
    const date = new Date(typeof value === 'number' ? value * 1000 : value);
    return Number.isNaN(date.getTime()) ? 'Unbekannt' : date.toLocaleString(I18n.locale);
}

export class OperationsComponent {
    static timer = null;
    static controller = null;
    static generation = 0;

    static mount(parent) {
        this.stop();
        const panel = document.createElement('section');
        panel.id = 'operationsPanel';
        panel.className = 'operations-panel';
        panel.setAttribute('aria-label', 'Betriebsstatus');
        panel.innerHTML = `
            <div class="operations-heading"><h3>Betriebsübersicht</h3>
                <span id="operationsUpdated" class="operations-muted">Warte auf Status …</span></div>
            <p id="operationsError" class="operations-error" role="status" aria-live="polite"></p>
            <div id="operationsModules" class="operations-grid"></div>
            <p class="operations-muted">Status anhand echter Verarbeitung. Mic-Hinweise laufen im Squad-Modul.</p>`;
        parent.appendChild(panel);
        this.refresh();
        this.timer = setInterval(() => this.refresh(), 5000);
    }

    static stop() {
        if (this.timer) clearInterval(this.timer);
        this.timer = null;
        this.controller?.abort();
        this.controller = null;
        this.generation++;
    }

    static async refresh() {
        const panel = document.getElementById('operationsPanel');
        if (!panel) { this.stop(); return; }
        if (this.controller) return;
        const generation = this.generation;
        const controller = new AbortController();
        this.controller = controller;
        const timeout = setTimeout(() => controller.abort(), 8000);
        try {
            const response = await fetch('/api/v2/operations/status', {
                credentials: 'same-origin', cache: 'no-store', signal: controller.signal
            });
            const data = await response.json();
            if (!response.ok) throw new Error(data.error || `Statusabfrage fehlgeschlagen (${response.status})`);
            if (!Array.isArray(data.modules)) throw new Error('Ungültige Statusantwort');
            if (generation !== this.generation || !panel.isConnected) return;
            panel.classList.remove('operations-unavailable');
            panel.querySelector('#operationsError').textContent = '';
            panel.querySelector('#operationsUpdated').textContent = `Aktualisiert: ${dateText(data.updatedAt)}`;
            const labels = { seeding: 'Seeding', welcome: 'Begrüßung', squadlead: 'Squad & Mic', chat: 'Chatbefehle', rewards: 'VIP-Vergabe', web: 'Verwaltung' };
            panel.querySelector('#operationsModules').innerHTML = data.modules.map(module => {
                const state = Object.hasOwn(STATE_LABELS, module.state) ? module.state : 'unknown';
                return `<article class="operation-module" data-state="${state}">
                    <div class="operation-title">${escapeText(labels[module.name] || module.name)}</div>
                    <strong class="operation-state">${escapeText(STATE_LABELS[state])}</strong>
                    <small>Letzter Erfolg: ${escapeText(dateText(module.lastSuccess))}</small>
                    ${module.error ? `<p class="operation-detail">${escapeText(module.error)}</p>` : ''}
                </article>`;
            }).join('');
            this.updateRewards(data);
        } catch (error) {
            if (generation !== this.generation || !panel.isConnected) return;
            panel.classList.add('operations-unavailable');
            panel.querySelector('#operationsError').textContent = error.name === 'AbortError'
                ? 'Statusabfrage hat zu lange gedauert. Angezeigte Werte sind nicht aktuell.'
                : `${error.message}. Angezeigte Werte sind nicht aktuell.`;
        } finally {
            clearTimeout(timeout);
            if (this.controller === controller) this.controller = null;
        }
    }

    static renderRewards() {
        const page = document.getElementById('interfaceCard');
        if (!page) return;
        page.innerHTML = `<section class="card seeding-page">
            <div class="seeding-header"><div><h2>Automatische VIP-Vergabe</h2>
                <p>Dauerhafte Ansprüche und Verarbeitung je Spieler</p></div></div>
            <p id="rewardMode" class="operations-notice" role="status">Status wird geladen …</p>
            <div id="rewardCounts" class="operations-grid"></div>
            <p id="rewardTracker" class="operations-muted"></p>
            <p class="operations-muted">Ein verlassener Server unterbricht keine bereits gespeicherte Vergabe.
                Unklare RCON-Ergebnisse werden einzeln zur Prüfung markiert; andere Spieler werden weiterverarbeitet.</p>
            <div class="operations-table-wrap"><table class="operations-table">
                <thead><tr><th>Spieler / ID</th><th>Status</th><th>Erfasst</th><th>VIP bis</th><th>Hinweis</th></tr></thead>
                <tbody id="rewardJobs"><tr><td colspan="5">Lade Aufträge …</td></tr></tbody>
            </table></div>
            <p class="operations-muted">Die letzten 50 Aufträge. Manuelle und geschützte VIPs werden nicht übernommen.
                Neue Vergaben sind 24 Stunden gültig. Offene Ansprüche älter als 24 Stunden verfallen.</p>
            <h3 style="margin-top:24px">Dauerhaft geschützte VIPs</h3>
            <p class="operations-muted">„Add VIP“ in dieser Oberfläche schützt die Spieler-ID automatisch und dauerhaft.
                Auch ein vorheriger Seeding-VIP wird dann nicht automatisch entfernt. Angezeigt wird der letzte bekannte Spielername.</p>
            <div class="operations-table-wrap"><table class="operations-table">
                <thead><tr><th>Spieler / ID</th><th>Schutz</th><th>Grund</th></tr></thead>
                <tbody id="protectedPlayers"><tr><td colspan="3">Lade Schutzliste …</td></tr></tbody>
            </table></div>
        </section>`;
    }

    static updateRewards(data) {
        const mode = document.getElementById('rewardMode');
        if (!mode) return;
        const summary = data.rewards;
        if (!summary) {
            mode.textContent = data.rewardError || 'Keine VIP-Daten verfügbar';
            document.getElementById('rewardJobs').innerHTML = '<tr><td colspan="5">Keine bestätigten Daten verfügbar.</td></tr>';
            return;
        }
        mode.textContent = typeof data.rewardEnabled !== 'boolean'
            ? 'Noch keine aktuelle Rückmeldung des VIP-Workers zur Vergabefreigabe.'
            : data.rewardEnabled
            ? `VIP-Vergabe freigegeben. Automatische Entfernung: ${data.expiryEnabled ? 'freigegeben' : 'deaktiviert'}.`
            : 'Vergabe deaktiviert. Ansprüche werden gespeichert, es werden keine VIPs vergeben oder entfernt.';
        const states = ['pending', 'granted', 'review', 'expired', 'skipped', 'protected'];
        document.getElementById('rewardCounts').innerHTML = states.map(state =>
            `<article class="operation-module" data-state="${state}"><span>${STATE_LABELS[state]}</span>
                <strong class="operation-count">${Number(summary.counts?.[state] || 0)}</strong></article>`).join('');
        const tracker = summary.tracker;
        const eligible = tracker ? Object.values(tracker.candidates || {}).filter(Boolean).length : 0;
        document.getElementById('rewardTracker').textContent = tracker
            ? `${tracker.active ? 'Seeding wird erfasst' : 'Keine aktive Seedingphase'} · ${eligible} Kandidaten · letzter gültiger Snapshot: ${dateText(tracker.lastSeen)}${tracker.warning ? ` · ${tracker.warning}` : ''}`
            : 'Noch kein vollständiger Anwesenheits-Snapshot erfasst.';
        if (summary.observationError) {
            document.getElementById('rewardTracker').textContent += ` · ${summary.observationError}`;
        }
        document.getElementById('rewardTracker').classList.toggle('operations-error', Boolean(summary.observationError));
        const protectedIDs = new Set((summary.protected || []).map(player => player.playerId));
        const playerCell = player => `<strong ${player.playerName ? 'translate="no"' : ''}>${escapeText(player.playerName || 'Name noch nicht bekannt')}</strong><br><code>${escapeText(player.playerId)}</code>`;
        document.getElementById('rewardJobs').innerHTML = summary.recent.length
            ? summary.recent.map(job => `<tr><td>${playerCell(job)}</td>
                <td>${escapeText(STATE_LABELS[job.status] || job.status)}</td>
                <td>${escapeText(dateText(job.createdAt))}</td>
                <td>${protectedIDs.has(job.playerId) ? 'Geschützt – kein automatischer Entzug' : (job.expiresAt ? escapeText(dateText(job.expiresAt)) : '—')}</td>
                <td>${escapeText(job.lastError || '—')}</td></tr>`).join('')
            : '<tr><td colspan="5">Noch keine VIP-Aufträge vorhanden.</td></tr>';
        document.getElementById('protectedPlayers').innerHTML = summary.protected?.length
            ? summary.protected.map(player => `<tr><td>${playerCell(player)}</td><td>Dauerhaft · kein automatischer Entzug</td><td>${escapeText(player.reason)}</td></tr>`).join('')
            : '<tr><td colspan="3">Noch keine dauerhaft geschützten IDs gespeichert.</td></tr>';
    }
}
