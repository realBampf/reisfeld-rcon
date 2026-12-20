import { SeedingComponent } from './seeding.js?v=0.11.3';
import { PlayersComponent } from './players.js?v=0.11.3';
import { I18n } from '../core/i18n.js?v=0.11.3';

export const escape = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
export const countdown = seconds => seconds == null ? 'Unbekannt' : `${Math.floor(Math.max(0, seconds) / 60)}:${String(Math.floor(Math.max(0, seconds) % 60)).padStart(2, '0')}`;

export class Vote4MapComponent {
    static generation = 0;
    static data = null;
    static requestVersion = 0;
    static number(value) { return new Intl.NumberFormat(I18n.locale, {maximumFractionDigits:2}).format(value); }
    static status(value) {
        return I18n.t(({disabled:'Deaktiviert',waiting:'Wartend',active:'Abstimmung aktiv',completed:'Abgeschlossen',cancelled:'Abgebrochen',error:'Fehler',pending:'Ergebnis wird bestätigt',simulation:'Simulation',available:'Verfügbar',never_played:'Noch nicht erfasst',recent:'Kürzlich gespielt',current:'Aktuelle Karte',admin_excluded:'Vom Administrator ausgeschlossen',guaranteed:'Garantierter Abstimmungsplatz'})[value] || value);
    }
    static event(value) {
        return I18n.t(({map_observed:'Karte erfasst',ballot_started:'Abstimmung gestartet',ballot_cancelled:'Abstimmung abgebrochen',ballot_result:'Abstimmungsergebnis',ballot_reminder:'Abstimmungserinnerung',vote_registered:'Stimme registriert',sequence_attempt:'Versuch zur Sequence-Anpassung',sequence_failed:'Sequence-Anpassung fehlgeschlagen',sequence_confirmed:'Nächste Karte bestätigt',admin_config:'Einstellungen geändert',admin_history_reset:'Historie zurückgesetzt'})[value] || value);
    }
    static text(value) {
        const whole = I18n.t(value || '');
        if (whole !== value) return whole;
        return String(value || '').split('; ').map(part => {
            const bonus = part.match(/^(time|unsuccessful nominations) ([\d.]+)$/);
            return I18n.t(bonus ? `${bonus[1]} ${this.number(Number(bonus[2]))}` : part);
        }).join('; ');
    }
    // Display projection only. Keep source records and configuration untouched.
    static payload(value, key = '') {
        if (key === 'priority' && typeof value === 'number') return Number(value.toFixed(2));
        if (typeof value === 'string') return key === 'status' ? this.status(value) : ['reason','lastError'].includes(key) ? this.text(value) : value;
        if (Array.isArray(value)) return value.map(item => this.payload(item));
        if (value && typeof value === 'object') return Object.fromEntries(Object.entries(value).map(([k,v]) => [k,this.payload(v,k)]));
        return value;
    }
    static async request(path = '', body = null) {
        const response = await fetch(`/api/v2/vote4map${path}`, {
            credentials: 'include', cache: 'no-store', method: body ? 'POST' : 'GET',
            headers: body ? {'Content-Type': 'application/json'} : {}, ...(body ? {body: JSON.stringify(body)} : {})
        });
        const result = await response.json();
        if (!response.ok) throw new Error(result.error || `HTTP ${response.status}`);
        return result;
    }
    static open() {
        SeedingComponent.stopLiveRefresh();
        PlayersComponent.stopRefresh();
        clearInterval(this.interval);
        clearInterval(this.clock);
        this.generation++;
        const page = document.getElementById('interfaceCard');
        document.querySelectorAll('.menu-button').forEach(button => button.classList.remove('active'));
        document.getElementById('vote4mapMenuBtn')?.classList.add('active');
        page.innerHTML = `<section id="vote4mapPage" class="vote4map"><div class="card"><h2>Vote4Map</h2><p>Intelligent Map Rotation</p><p id="v4mNotice" role="status">Lade Serverdaten …</p></div><div id="v4mLive" class="card"></div><div class="card"><h3>Intelligent Rotation Dashboard</h3><div id="v4mRotation" class="v4m-scroll"></div><h3>Vorschau der nächsten Abstimmung</h3><p>Der älteste Kandidat ist garantiert. Die weiteren Plätze sind eine reproduzierbare Vorschau; die tatsächliche Wahl wird gewichtet ausgelost.</p><div id="v4mPreview"></div></div><div class="card" id="v4mAdmin"></div><div class="card"><h3>Einstellungen</h3><form id="v4mSettings"></form></div><div class="card"><h3>Historie und administrative Eingriffe</h3><div id="v4mEvents" class="v4m-scroll"></div></div></section>`;
        const generation = this.generation;
        this.refresh(generation, true);
        this.interval = setInterval(() => {
            if (!document.getElementById('vote4mapPage')) { clearInterval(this.interval); clearInterval(this.clock); this.generation++; return; }
            this.refresh(generation);
        }, 5000);
        this.clock = setInterval(() => this.tick(), 1000);
    }
    static notice(message, error = false) {
        const node = document.getElementById('v4mNotice');
        if (node) { node.textContent = this.text(message); node.className = error ? 'v4m-error' : ''; }
    }
    static async refresh(generation = this.generation, initial = false, force = false) {
        if (this.loading && !force) return false;
        this.loading = true;
        const requestVersion = ++this.requestVersion;
        try {
            const data = await this.request();
            if (generation !== this.generation || requestVersion !== this.requestVersion || !document.getElementById('vote4mapPage')) return false;
            this.data = data;
            this.receivedAt = Date.now();
            this.renderLive();
            this.renderRotation();
            this.renderEvents();
            if (initial || !document.getElementById('v4mSave')) { this.renderSettings(); this.renderAdmin(); }
            if (initial) this.notice('Serverdaten geladen.');
            return true;
        } catch (error) { if (generation === this.generation && requestVersion === this.requestVersion) this.notice(error.message, true); return false; }
        finally { if (requestVersion === this.requestVersion) this.loading = false; }
    }
    static mapName(id) { return this.data?.rotation.find(map => map.id === id)?.name || id || I18n.t('Nicht bestätigt'); }
    static renderLive() {
        const d = this.data, b = d.ballot;
        const liveBallot = b && ['active','pending'].includes(b.status);
        const status = this.status(d.status);
        const options = (b?.candidates || []).map((map, i) => {const count = b.counts[i] || 0, percent = b.total ? count * 100 / b.total : 0; return `<div class="v4m-option"><span>${i+1}. ${escape(map.name)} · ${count} · ${percent.toFixed(1)} %</span><progress max="100" value="${percent}" aria-label="${escape(map.name)}"></progress></div>`;}).join('');
        document.getElementById('v4mLive').innerHTML = `<h3>Live-Monitor · ${escape(status)}</h3>
            <p class="v4m-error">${escape(this.text(d.error || (d.status === 'error' ? 'Keine aktuellen Betriebsdaten verfügbar.' : '')))}</p><p>${escape(this.text(d.reason))}</p>
            ${liveBallot && b.lastError ? `<p class="v4m-error">${escape(this.text(b.lastError))}</p>` : ''}
            <div class="v4m-grid"><p>Aktuelle Karte<br><strong>${escape(this.mapName(d.current))}</strong></p><p>Nächste bestätigte Karte<br><strong>${escape(this.mapName(d.next))}</strong></p><p>Bis Wahlbeginn<br><strong id="v4mStart">–</strong></p><p>Bis Wahlende<br><strong id="v4mEnd">–</strong></p><p>Stimmen / Spieler<br><strong>${liveBallot ? b.total : 0} / ${d.players}</strong></p><p>Wahlbeteiligung<br><strong>${(liveBallot ? d.participation : 0).toFixed(1)} %</strong></p></div>
            <p>Führend: ${escape(liveBallot && d.leader ? this.mapName(d.leader) : I18n.t('Keine eindeutige Führung'))} · Aktualisiert: ${escape(new Date(d.updatedAt).toLocaleString(I18n.locale))}</p>
            <p>${d.sequenceWritesAllowed ? 'Mapsequence-Schreibzugriff freigegeben.' : 'Mapsequence-Schreibzugriff gesperrt. Freigabe über VOTE4MAP_ALLOW_SEQUENCE_WRITES nach ausdrücklicher Genehmigung.'}</p>
            ${liveBallot ? options : b ? `<details><summary>${escape(I18n.t('Letzte Abstimmung'))} · ${escape(this.status(b.status))}</summary><p>${escape(I18n.t('Abgeschlossenes Wahlergebnis; kein aktueller Betriebsfehler.'))}</p><p>${escape(new Date(b.ends).toLocaleString(I18n.locale))}</p>${b.winner ? `<p>${escape(I18n.t('Wahlsieger'))}: ${escape(this.mapName(b.winner))}</p>` : ''}${b.lastError ? `<p>${escape(I18n.t('Damals gemeldeter Fehler'))}: ${escape(this.text(b.lastError))}</p>` : ''}${options}</details>` : ''}`;
        this.tick();
    }
    static tick() {
        if (!this.data || !document.getElementById('v4mStart')) return;
        const elapsed = (Date.now() - this.receivedAt) / 1000;
        document.getElementById('v4mStart').textContent = this.data.ballot?.status === 'active' ? 'Gestartet' : countdown(this.data.startIn == null ? null : this.data.startIn - elapsed);
        document.getElementById('v4mEnd').textContent = this.data.ballot?.status === 'active' ? countdown((Date.parse(this.data.ballot.ends) - Date.parse(this.data.serverTime)) / 1000 - elapsed) : '–';
    }
    static renderRotation() {
        document.getElementById('v4mRotation').innerHTML = `<table><thead><tr>${['Karte','Zuletzt gespielt','Runden abwesend','Gespielt','Wahlsiege','Nominierungen','Letzte Nominierung','Ø Stimmenanteil','Priorität','Status / Begründung'].map(x => `<th>${x}</th>`).join('')}</tr></thead><tbody>${this.data.rotation.map(m => `<tr><td><span translate="no">${escape(m.name)}</span><small>${escape(m.id)}</small></td><td>${m.played ? escape(new Date(m.lastPlayed).toLocaleString(I18n.locale)) : I18n.t('Noch nicht erfasst')}</td><td>${m.roundsAgo}</td><td>${m.played}</td><td>${m.wins}</td><td>${m.nominations}</td><td>${m.nominations ? escape(new Date(m.lastNominated).toLocaleString(I18n.locale)) : '–'}</td><td>${m.averageShare.toFixed(1)} %</td><td data-v4m-priority translate="no">${this.number(m.priority)}</td><td>${escape(this.status(m.status))}<small>${escape(this.text(m.reason))}</small></td></tr>`).join('')}</tbody></table>`;
        document.getElementById('v4mPreview').textContent = this.data.preview.map(m => `${m.guaranteed ? '★ ' : ''}${m.name}`).join(' → ') || 'Keine verfügbaren Karten';
    }
    static renderSettings() {
        const c = this.data.config;
        const toggles = [['enabled','Modul aktivieren'],['allowChanges','Stimmenänderung erlauben'],['allowSeeding','Während Seeding erlauben'],['guaranteed','Garantierten Abstimmungsplatz aktivieren']];
        const numbers = [['minPlayers','Mindestspieleranzahl',0,100],['startBeforeSeconds','Beginn vor Rundenende (Sekunden)',60,86400],['durationSeconds','Abstimmungsdauer (Sekunden)',10,86399],['options','Angebotene Karten',1,32],['minVotes','Mindestanzahl Stimmen',1,100],['excludeRecent','Zuletzt gespielte Karten ausschließen',0,100],['reminderSeconds','Erinnerungsintervall (Sekunden, 0 = aus)',0,86400],['roundWeight','Gewichtung Runden',1,1000],['timeWeight','Gewichtung Zeit (begrenzt)',0,1000],['nominationWeight','Gewichtung erfolglose Nominierungen (begrenzt)',0,1000]];
        const form = document.getElementById('v4mSettings');
        form.innerHTML = `<div class="v4m-grid">${toggles.map(([key,label]) => `<label><input name="${key}" type="checkbox" ${c[key] ? 'checked' : ''}> ${label}</label>`).join('')}${numbers.map(([key,label,min,max]) => `<label>${label}<input name="${key}" type="number" min="${min}" max="${max}" step="${key.endsWith('Weight') ? '0.1' : '1'}" value="${c[key]}" required></label>`).join('')}<label>Nachrichtensprache<select name="language"><option value="en" ${c.language==='en'?'selected':''}>English</option><option value="de" ${c.language==='de'?'selected':''}>Deutsch</option></select></label></div>
            <fieldset><legend>Kartenpool</legend><label><input type="checkbox" name="autoPool" ${c.pool===null?'checked':''}> Warfare automatisch aus den vorhandenen Definitionen und RCON-Daten übernehmen</label><div class="v4m-grid">${this.data.rotation.map(m => `<label><input type="checkbox" name="pool" value="${escape(m.id)}" ${(c.pool===null ? m.mode.toLowerCase()==='warfare' : c.pool.includes(m.id)) ? 'checked' : ''}> ${escape(m.name)}</label>`).join('')}</div></fieldset>
            <details><summary>Nachrichtenvorlagen (Deutsch und Englisch)</summary><p>Platzhalter: {options}, {count}, {minutes}, {map}, {votes}, {reason}. Vorhandene Schlüssel beibehalten.</p><label>Vorlagen als JSON<textarea name="messages" rows="20" spellcheck="false">${escape(JSON.stringify(c.messages, null, 2))}</textarea></label></details>
            <p>Runden haben Vorrang. Zeit und erfolglose Nominierungen liefern begrenzte Zuschläge. Wahlsiege und Popularität erhöhen die Priorität nicht.</p><button id="v4mSave" type="submit" class="connect-button">Einstellungen speichern</button>`;
        form.onsubmit = async event => {
            event.preventDefault();
            try {
                const next = structuredClone(this.data.config);
                for (const [key] of toggles) next[key] = form.elements[key].checked;
                for (const [key] of numbers) next[key] = Number(form.elements[key].value);
                next.language = form.elements.language.value;
                next.messages = JSON.parse(form.elements.messages.value);
                next.pool = form.elements.autoPool.checked ? null : [...form.querySelectorAll('[name="pool"]:checked')].map(n => n.value);
                await this.action({action:'config',config:next});
            } catch (error) { this.notice(error.message, true); }
        };
    }
    static renderAdmin() {
        document.getElementById('v4mAdmin').innerHTML = `<h3>Administration</h3><label>Manuelle Kandidaten (optional, Mehrfachauswahl)<select id="v4mCandidates" multiple size="5">${this.data.rotation.filter(m => m.eligible).map(m => `<option value="${escape(m.id)}">${escape(m.name)}</option>`).join('')}</select></label>
            <div class="v4m-actions"><button data-action="start">Abstimmung starten</button><button data-action="cancel">Abbrechen</button><button data-action="finish">Vorzeitig auswerten</button></div>
            <label>Simulierte Stimmen (Optionsnummern, z. B. 1,2,2)<input id="v4mSimVotes" placeholder="1,2,2"></label><button data-action="simulate">Ohne Gameserver-Auswirkung simulieren</button><pre id="v4mSimulation"></pre>
            <div class="v4m-grid"><label>Karte temporär ausschließen<select id="v4mExclude">${this.data.rotation.map(m => `<option value="${escape(m.id)}">${escape(m.name)}</option>`).join('')}</select></label><label>Dauer (Stunden, 0 = Freigeben)<input type="number" id="v4mExcludeHours" min="0" max="8760" value="24"></label></div><button id="v4mExcludeButton">Ausschluss speichern</button><p id="v4mExclusions"></p>
            <button data-action="reset" class="v4m-danger">Kartenhistorie zurücksetzen …</button>`;
        document.getElementById('v4mAdmin').querySelectorAll('[data-action]').forEach(button => button.onclick = async () => {
            const action = button.dataset.action;
            const body = {action};
            if (action === 'reset') {body.confirm = I18n.prompt('Historie wirklich zurücksetzen? Zur Bestätigung RESET VOTE4MAP HISTORY eingeben.');if (body.confirm !== 'RESET VOTE4MAP HISTORY') return;}
            if (action === 'start') body.candidates = [...document.getElementById('v4mCandidates').selectedOptions].map(o => o.value);
            if (action === 'simulate') body.simulatedVotes = document.getElementById('v4mSimVotes').value.split(',').filter(s => s.trim()).map(s => Number(s.trim()));
            await this.action(body);
        });
        document.getElementById('v4mExcludeButton').onclick = async () => {
            const config = structuredClone(this.data.config), id = document.getElementById('v4mExclude').value, hours = Number(document.getElementById('v4mExcludeHours').value);
            if (!Number.isFinite(hours) || hours < 0 || hours > 8760) { this.notice('Ungültige Ausschlussdauer', true); return; }
            config.excludedUntil ||= {};
            if (hours === 0) delete config.excludedUntil[id]; else config.excludedUntil[id] = new Date(Date.now() + hours * 3600000).toISOString();
            await this.action({action:'config',config});
        };
        document.getElementById('v4mExclusions').textContent = Object.entries(this.data.config.excludedUntil || {}).filter(([,until]) => Date.parse(until) > Date.now()).map(([id,until]) => `${this.mapName(id)}: ${new Date(until).toLocaleString()}`).join(' · ') || 'Keine temporären Ausschlüsse';
    }
    static async action(body) {
        const generation = this.generation;
        try {
            const result = await this.request('/actions', body);
            if (generation !== this.generation || !document.getElementById('vote4mapPage')) return;
            if (body.action === 'simulate') document.getElementById('v4mSimulation').textContent = JSON.stringify(this.payload(result.result), null, 2);
            if (!await this.refresh(generation, false, true)) return;
            if (body.action === 'config') { this.renderSettings(); this.renderAdmin(); }
            this.notice(body.action === 'simulate' ? 'Simulation abgeschlossen; keine Serverbefehle ausgeführt.' : 'Aktion gespeichert. Bestätigte Serverdaten stehen im Live-Monitor.');
        } catch (error) { if (generation === this.generation) this.notice(error.message, true); }
    }
    static renderEvents() {
        document.getElementById('v4mEvents').innerHTML = `<table><thead><tr><th>Zeit</th><th>Ereignis</th><th>Details</th></tr></thead><tbody>${this.data.events.map(e => `<tr><td>${escape(new Date(e.at).toLocaleString(I18n.locale))}</td><td>${escape(this.event(e.kind))}</td><td><details><summary>Anzeigen</summary><pre>${escape(JSON.stringify(this.payload(e.payload),null,2))}</pre></details></td></tr>`).join('')}</tbody></table>`;
    }
}
if (typeof window !== 'undefined') window.showVote4MapPage = () => Vote4MapComponent.open();
if (typeof document !== 'undefined') document.addEventListener?.('languageChanged', () => {
    if (!document.getElementById('vote4mapPage') || !Vote4MapComponent.data) return;
    Vote4MapComponent.renderLive();
    Vote4MapComponent.renderRotation();
    Vote4MapComponent.renderEvents();
});
