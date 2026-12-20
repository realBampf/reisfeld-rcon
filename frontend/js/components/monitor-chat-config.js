import { I18n } from '../core/i18n.js?v=0.11.3';
const API_URL = '/api/v2/chat/config';

export class ChatConfigComponent {
    static config = null;
    static original = null;
    static loading = false;
    static dirty = false;
    static requestId = 0;

    static escape(value) {
        return String(value ?? '').replace(/[&<>"']/g, ch => ({
            '&': '&amp;', '<': '&lt;', '>': '&gt;',
            '"': '&quot;', "'": '&#39;'
        })[ch]);
    }

    static clone(value) {
        return JSON.parse(JSON.stringify(value));
    }

    static async open() {
        const requestId = ++this.requestId;
        const page = document.getElementById('interfaceCard');
        if (!page) return;

        page.innerHTML = `
            <div class="card seeding-page">
                <div class="seeding-header">
                    <div>
                        <h2>Chat Monitor</h2>
                        <p>Ingame-Chatbefehle und Discord-Integration</p>
                    </div>
                    <span class="seeding-pill">KONFIGURATION</span>
                </div>
                <p id="chatConfigStatus">Konfiguration wird geladen ...</p>
                <div id="chatConfigContent"></div>
            </div>
        `;

        this.config = null;
        this.original = null;
        this.dirty = false;
        this.loading = true;

        try {
            const response = await fetch(API_URL, {
                credentials: 'same-origin',
                cache: 'no-store'
            });

            const result = await response.json();

            if (requestId !== this.requestId) return;

            if (!response.ok) {
                throw new Error(
                    result.error || `HTTP ${response.status}`
                );
            }

            if (!result.commands || typeof result.commands !== 'object') {
                throw new Error('Ungültige Konfigurationsantwort');
            }

            this.config = this.clone(result);
            this.original = this.clone(result);
            this.loading = false;
            this.render();
        } catch (error) {
            if (requestId !== this.requestId) return;
            this.loading = false;
            this.status('Laden fehlgeschlagen: ' + error.message, true);
        }
    }

    static status(message, error = false) {
        const el = document.getElementById('chatConfigStatus');
        if (!el) return;
        el.textContent = message;
        el.style.color = error ? '#ff7676' : 'var(--text-muted)';
    }

    static render() {
        const container = document.getElementById('chatConfigContent');
        if (!container || !this.config) return;

        const commands = Object.entries(this.config.commands)
            .sort(([a], [b]) => a.localeCompare(b));

        container.innerHTML = `
            <div class="seeding-stats" style="margin:20px 0;">
                <div class="seeding-stat">
                    <span>Konfigurierte Befehle</span>
                    <strong>${commands.length}</strong>
                    <small>Maximal 50</small>
                </div>
                <div class="seeding-stat">
                    <span>Aktive Befehle</span>
                    <strong>${commands.filter(([, c]) => c.enabled).length}</strong>
                    <small>Ingame verfügbar</small>
                </div>
                <div class="seeding-stat">
                    <span>Admin-Alarm</span>
                    <strong>${this.config.commands.admin?.enabled ? 'AN' : 'AUS'}</strong>
                    <small>!admin und !report</small>
                </div>
            </div>

            <div style="display:flex;justify-content:space-between;
                        align-items:center;gap:12px;flex-wrap:wrap;
                        margin-bottom:20px;">
                <h3 style="margin:0;">Chatbefehle verwalten</h3>
                <button id="chatAddCommand" class="menu-button">
                    + Befehl hinzufügen
                </button>
            </div>

            <div id="chatCommandCards" style="display:grid;gap:16px;">
                ${commands.map(([name, cfg]) => this.commandHTML(name, cfg)).join('')}
            </div>

            <div style="display:flex;justify-content:flex-end;
                        gap:12px;flex-wrap:wrap;margin-top:28px;">
                <button id="chatResetConfig" class="menu-button">
                    Änderungen verwerfen
                </button>
                <button id="chatSaveConfig" class="menu-button active">
                    Änderungen übernehmen
                </button>
            </div>
        `;

        document.getElementById('chatAddCommand')
            ?.addEventListener('click', () => this.addCommand());

        document.getElementById('chatResetConfig')
            ?.addEventListener('click', () => this.reset());

        document.getElementById('chatSaveConfig')
            ?.addEventListener('click', () => this.save());

        container.querySelectorAll('[data-chat-field]').forEach(input => {
            input.addEventListener('input', () => {
                const name = input.dataset.command;
                const key = input.dataset.chatField;
                const cfg = this.config.commands[name];
                if (!cfg) return;

                if (key === 'enabled') {
                    cfg.enabled = input.checked;
                } else if (key === 'cooldownSeconds') {
                    cfg.cooldownSeconds = Number(input.value);
                    const display = input.closest('[data-command-card]')
                        ?.querySelector('[data-cooldown-display]');
                    if (display) display.textContent =
                        `${cfg.cooldownSeconds} Sekunden`;
                } else if (key === 'reply') {
                    cfg.reply = input.value;
                }

                this.changed();
            });
        });

        container.querySelectorAll('[data-remove-command]').forEach(button => {
            button.addEventListener('click', () =>
                this.removeCommand(button.dataset.removeCommand)
            );
        });

        this.status(this.dirty
            ? 'Ungespeicherte Änderungen'
            : 'Konfiguration geladen. Keine Änderungen.');
    }

    static commandHTML(name, cfg) {
        const admin = name === 'admin';
        const fixed = ['discord', 'help', 'rules', 'seed', 'admin']
            .includes(name);
        const safeName = this.escape(name);

        return `
            <div class="card" data-command-card="${safeName}"
                 style="padding:20px;">
                <div style="display:flex;justify-content:space-between;
                            align-items:center;gap:12px;flex-wrap:wrap;">
                    <div>
                        <h3 style="margin:0;">!${safeName}</h3>
                        ${admin ? `<small>!report verwendet dieselben Einstellungen</small>` : ''}
                    </div>
                    <div style="display:flex;align-items:center;gap:14px;">
                        <label style="display:flex;gap:8px;align-items:center;">
                            <span>Aktiv</span>
                            <input type="checkbox"
                                data-command="${safeName}"
                                data-chat-field="enabled"
                                ${cfg.enabled ? 'checked' : ''}>
                        </label>
                        ${!fixed ? `
                            <button class="menu-button"
                                data-remove-command="${safeName}">
                                Löschen
                            </button>` : ''}
                    </div>
                </div>

                <div style="margin-top:18px;">
                    <div style="display:flex;justify-content:space-between;
                                gap:12px;margin-bottom:8px;">
                        <strong>Cooldown</strong>
                        <span data-cooldown-display>
                            ${cfg.cooldownSeconds} Sekunden
                        </span>
                    </div>
                    <input type="range"
                        style="width:100%;"
                        min="${admin ? 30 : 0}"
                        max="${admin ? 600 : 3600}"
                        step="${admin ? 10 : 5}"
                        value="${cfg.cooldownSeconds}"
                        data-command="${safeName}"
                        data-chat-field="cooldownSeconds">
                </div>

                ${admin ? `
                    <p style="margin-top:16px;color:var(--text-muted);">
                        Adminmeldungen werden über den Discord-Webhook
                        versendet. Der Webhook selbst ist hier nicht sichtbar.
                    </p>
                ` : `
                    <div style="margin-top:18px;">
                        <strong>Private Ingame-Antwort</strong>
                        <textarea rows="4"
                            style="display:block;width:100%;
                                   margin-top:10px;padding:12px;
                                   box-sizing:border-box;resize:vertical;"
                            data-command="${safeName}"
                            data-chat-field="reply"
                            maxlength="1000">${this.escape(cfg.reply)}</textarea>
                        <small>Aktuelle Seeding-Werte: {seedingRules}, {playerLimit}, {graceSeconds}</small>
                    </div>
                `}
            </div>
        `;
    }

    static changed() {
        this.dirty = true;
        this.status('Ungespeicherte Änderungen');
    }

    static addCommand() {
        if (!this.config) return;

        const raw = I18n.prompt(
            'Neuer Befehl (ohne !), z. B. event oder website:'
        );
        if (raw === null) return;

        const name = raw.trim().toLowerCase().replace(/^!/, '');

        if (!/^[a-z][a-z0-9_-]{0,31}$/.test(name)) {
            I18n.alert('Ungültiger Name. Erlaubt: a-z, 0-9, _ und -');
            return;
        }

        if (name === 'report' || this.config.commands[name]) {
            I18n.alert('Dieser Befehl ist bereits vergeben oder reserviert.');
            return;
        }

        if (Object.keys(this.config.commands).length >= 50) {
            I18n.alert('Maximal 50 Befehle möglich.');
            return;
        }

        this.config.commands[name] = {
            enabled: false,
            reply: '',
            cooldownSeconds: 30
        };

        this.dirty = true;
        this.render();
    }

    static removeCommand(name) {
        if (['discord', 'help', 'rules', 'seed', 'admin'].includes(name)) {
            return;
        }

        if (!I18n.confirm(`Befehl !${name} wirklich löschen?`)) return;

        delete this.config.commands[name];
        this.dirty = true;
        this.render();
    }

    static reset() {
        if (!this.original) return;
        if (this.dirty && !I18n.confirm('Ungespeicherte Änderungen verwerfen?')) {
            return;
        }

        this.config = this.clone(this.original);
        this.dirty = false;
        this.render();
    }

    static validate() {
        const commands = this.config?.commands;
        if (!commands) return 'Konfiguration fehlt.';

        const entries = Object.entries(commands);
        if (entries.length < 1 || entries.length > 50) {
            return 'Es müssen 1 bis 50 Befehle vorhanden sein.';
        }

        for (const [name, cfg] of entries) {
            if (!/^[a-z][a-z0-9_-]{0,31}$/.test(name) ||
                name === 'report') {
                return `Ungültiger Befehlsname: ${name}`;
            }

            if (!Number.isInteger(cfg.cooldownSeconds) ||
                cfg.cooldownSeconds < (name === 'admin' ? 30 : 0) ||
                cfg.cooldownSeconds > 3600) {
                return `Ungültiger Cooldown für !${name}`;
            }

            if (new TextEncoder().encode(cfg.reply ?? '').length > 1000) {
                return `Antwort für !${name} ist zu lang.`;
            }

            if (name !== 'admin' && cfg.enabled && !cfg.reply?.trim()) {
                return `Für !${name} fehlt ein Antworttext.`;
            }
        }

        return null;
    }

    static async save() {
        if (!this.config || this.loading || !this.dirty) return;

        const error = this.validate();
        if (error) {
            this.status(error, true);
            return;
        }

        if (!I18n.confirm(
            'Chatbefehle speichern? Der laufende Chat Monitor übernimmt ' +
            'die Einstellungen anschließend automatisch.'
        )) return;

        this.loading = true;
        this.status('Speichere Konfiguration ...');

        try {
            const response = await fetch(API_URL, {
                method: 'PUT',
                credentials: 'same-origin',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Reisfeld-Config-Write': 'confirm'
                },
                body: JSON.stringify(this.config)
            });

            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.error || `HTTP ${response.status}`);
            }

            this.original = this.clone(this.config);
            this.dirty = false;
            this.render();

            this.status(
                'Gespeichert. Der Chat Monitor übernimmt die Datei ' +
                'beim nächsten Abfragezyklus. Live-Übernahme noch nicht bestätigt.'
            );
        } catch (error) {
            this.status('Speichern fehlgeschlagen: ' + error.message, true);
        } finally {
            this.loading = false;
        }
    }
}
