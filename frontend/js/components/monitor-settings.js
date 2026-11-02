import { I18n } from '../core/i18n.js?v=0.10.0';
const monitorConfigs = {
    seeding: {
        title: "Seeding Monitor",
        fields: [
            { key: "enabled", label: "Seeding aktiv", type: "boolean", value: true },
            { key: "playerLimit", label: "Spielergrenze", type: "range", min: 10, max: 100, step: 1, value: 40, unit: "Spieler" },
            { key: "graceSeconds", label: "Warn-Countdown", type: "range", min: 5, max: 60, step: 1, value: 10, unit: "Sek." },
            { key: "zoneTolerance", label: "Grenztoleranz", type: "range", min: 0, max: 1000, step: 25, value: 250, unit: "Einheiten" },
            { key: "punishEnabled", label: "Automatische Bestrafung", type: "boolean", value: true }
        ]
    },
    welcome: {
        title: "Welcome Monitor",
        fields: [
            { key: "enabled", label: "Welcome aktiv", type: "boolean", value: true },
            { key: "welcomeDelay", label: "Begrüßungsverzögerung", type: "range", min: 0, max: 60, step: 5, value: 10, unit: "Sek." },
            { key: "reminderEnabled", label: "Seeding-Erinnerung", type: "boolean", value: true },
            { key: "reminderDelay", label: "Erinnerung nach", type: "range", min: 10, max: 120, step: 5, value: 30, unit: "Sek." },
            { key: "message", label: "Begrüßungstext", type: "textarea", value: "[DE] Willkommen auf unserem Server!\n[EN] Welcome to our server!" }
        ]
    },
    squadlead: {
        title: "Squadlead Check",
        fields: [
            { key: "enabled", label: "Squadlead Check aktiv", type: "boolean", value: true },
            { key: "firstReminder", label: "Erste Folgewarnung", type: "range", min: 1, max: 10, step: 1, value: 5, unit: "Min." },
            { key: "warningInterval", label: "Warnintervall", type: "range", min: 1, max: 5, step: 1, value: 1, unit: "Min." },
            { key: "punishAfter", label: "Bestrafung nach", type: "range", min: 5, max: 30, step: 1, value: 10, unit: "Min." },
            { key: "punishEnabled", label: "Automatische Bestrafung", type: "boolean", value: true },
            { key: "message", label: "Warntext", type: "textarea", value: "[DE] Euer Squad braucht einen Squadlead!\n[EN] Your squad needs a leader!" }
        ]
    },
    mic: {
        title: "Mic Check",
        fields: [
            { key: "enabled", label: "Mic Check aktiv", type: "boolean", value: true },
            { key: "firstReminder", label: "Erste Erinnerung", type: "range", min: 1, max: 15, step: 1, value: 1, unit: "Min." },
            { key: "repeatInterval", label: "Wiederholung", type: "range", min: 5, max: 60, step: 1, value: 15, unit: "Min." },
            { key: "message", label: "Mikrofonpflicht-Hinweis", type: "textarea", value: "[DE] MIKROFONPFLICHT! Bitte aktiv kommunizieren.\n[EN] MICROPHONE REQUIRED! Please communicate." }
        ]
    }
};

export class MonitorSettingsComponent {
    static drafts = {};

    static escape(value) {
        return String(value).replace(/[&<>"']/g, c => ({
            '&': '&amp;', '<': '&lt;', '>': '&gt;',
            '"': '&quot;', "'": '&#39;'
        })[c]);
    }

    static getDraft(name) {
        if (!this.drafts[name]) {
            this.drafts[name] = Object.fromEntries(
                monitorConfigs[name].fields.map(f => [f.key, f.value])
            );
        }
        return this.drafts[name];
    }

    static render(name) {
        const config = monitorConfigs[name];
        const values = this.getDraft(name);
        const container = document.getElementById('monitorSettingsPanel');

        if (!container) return;

        container.innerHTML = `
            <div class="card seeding-page" style="margin-top:16px;">
                <div class="seeding-header">
                    <div>
                        <h2>${config.title} – Konfiguration</h2>
                        <p>Monitoreinstellungen</p>
                    </div>
                    
                </div>

                <div style="display:grid;gap:22px;margin-top:24px;">
                    ${config.fields.map(field => this.fieldHTML(field, values[field.key], name)).join('')}
                </div>

                <div style="display:flex;gap:12px;justify-content:flex-end;
                            margin-top:30px;flex-wrap:wrap;">
                    <button class="menu-button" onclick="window.resetMonitorSettings('${name}')">
                        Zurücksetzen
                    </button>
                    <button class="menu-button active" onclick="window.saveMonitorSettings('${name}')">
                        Änderungen übernehmen
                    </button>
                </div>

                <p id="monitorSettingsFeedback" style="margin-top:16px;color:var(--text-muted);">
                    Änderungen werden derzeit nicht an den Gameserver übertragen.
                </p>
            </div>
        `;
    }

    static fieldHTML(field, value, name) {
        const id = `${name}_${field.key}`;
        const label = this.escape(field.label);

        if (field.type === 'boolean') {
            return `
                <label style="display:flex;align-items:center;justify-content:space-between;gap:16px;">
                    <strong>${label}</strong>
                    <input type="checkbox" id="${id}" ${value ? 'checked' : ''}
                        onchange="window.changeMonitorSetting('${name}','${field.key}',this.checked)">
                </label>`;
        }

        if (field.type === 'range') {
            return `
                <div>
                    <div style="display:flex;justify-content:space-between;margin-bottom:10px;">
                        <strong>${label}</strong>
                        <strong id="${id}_value">${value} ${this.escape(field.unit)}</strong>
                    </div>
                    <input type="range" id="${id}" style="width:100%;"
                        min="${field.min}" max="${field.max}" step="${field.step}"
                        value="${value}"
                        oninput="window.changeMonitorSetting('${name}','${field.key}',Number(this.value))">
                </div>`;
        }

        return `
            <div>
                <strong>${label}</strong>
                <textarea id="${id}" rows="5"
                    style="width:100%;margin-top:10px;padding:12px;resize:vertical;"
                    oninput="window.changeMonitorSetting('${name}','${field.key}',this.value)">${this.escape(value)}</textarea>
            </div>`;
    }

    static change(name, key, value) {
        const config = monitorConfigs[name];
        const field = config?.fields.find(f => f.key === key);
        if (!field) return;

        this.getDraft(name)[key] = value;

        const display = document.getElementById(`${name}_${key}_value`);
        if (display) display.textContent = `${value} ${field.unit}`;

        const feedback = document.getElementById('monitorSettingsFeedback');
        if (feedback) feedback.textContent = 'Ungespeicherte Änderungen';
    }

    static async load(name) {
        const feedback = document.getElementById('monitorSettingsFeedback');

        try {
            const response = await fetch(
                `/api/v2/monitors/${name}/config`,
                { credentials: 'same-origin', cache: 'no-store' }
            );

            if (response.status === 404) {
                if (feedback) {
                    feedback.textContent =
                        'Noch keine gespeicherte Konfiguration. Standardwerte werden angezeigt.';
                }
                return;
            }

            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.error || `HTTP ${response.status}`);
            }

            if (!result.config) {
                throw new Error('Konfiguration fehlt');
            }

            const fields = monitorConfigs[name].fields;

            this.drafts[name] = Object.fromEntries(
                fields.map(field => [
                    field.key,
                    result.config[field.key] ?? field.value
                ])
            );

            this.render(name);

            const status = document.getElementById('monitorSettingsFeedback');
            if (status) {
                status.textContent =
                    'Gespeicherte Konfiguration geladen – noch nicht auf Monitor angewendet.';
            }
        } catch (error) {
            if (feedback) {
                feedback.textContent = 'Laden fehlgeschlagen: ' + error.message;
            }
        }
    }

    static async save(name) {
        const values = this.getDraft(name);
        const feedback = document.getElementById('monitorSettingsFeedback');

        if (values.punishEnabled === true &&
            !I18n.confirm('Automatische Bestrafung als Konfiguration speichern? Sie wird noch NICHT aktiviert.')) {
            return;
        }

        if (!I18n.confirm(`Einstellungen für ${monitorConfigs[name].title} speichern?`)) {
            return;
        }

        if (feedback) {
            feedback.textContent = 'Speichere Konfiguration...';
        }

        try {
            const response = await fetch(
                `/api/v2/monitors/${name}/config`,
                {
                    method: 'PUT',
                    credentials: 'same-origin',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(values)
                }
            );

            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.error || `HTTP ${response.status}`);
            }

            if (feedback) {
                feedback.textContent =
                    'Erfolgreich gespeichert. Änderungen sind noch NICHT auf dem Monitor aktiv.';
            }
        } catch (error) {
            if (feedback) {
                feedback.textContent = 'Speichern fehlgeschlagen: ' + error.message;
            }
        }
    }
    static reset(name) {
        delete this.drafts[name];
        this.render(name);
    }
}

window.changeMonitorSetting = (name, key, value) =>
    MonitorSettingsComponent.change(name, key, value);

window.saveMonitorSettings = name =>
    MonitorSettingsComponent.save(name);

window.resetMonitorSettings = name =>
    MonitorSettingsComponent.reset(name);
