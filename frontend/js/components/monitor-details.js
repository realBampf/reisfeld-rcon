export class MonitorDetailsComponent {
    static definitions = {
        welcome: {
            title: 'Welcome Monitor',
            subtitle: 'Automatische Spielerbegrüßung und Seeding-Hinweise',
            stats: [
                ['Begrüßung', '10s', 'Nach erkanntem Beitritt'],
                ['Seeding-Erinnerung', '30s', 'Nach der Begrüßung'],
                ['Prüfintervall', '5s', 'Spielerabfrage'],
                ['Nachrichten', 'DE / EN', 'Zweisprachig']
            ],
            description: 'Begrüßt neue Spieler automatisch. Während des Seedings werden zusätzlich die geltenden Seeding-Regeln angezeigt.',
            rules: [
                'Bereits anwesende Spieler beim Monitorstart werden nicht erneut begrüßt.',
                'Seeding-Regeln werden anhand der aktuellen Session geprüft.',
                'Die einmalige Erinnerung entfällt, wenn das Seeding beendet wurde.'
            ]
        },
        squadlead: {
            title: 'Squadlead Check',
            subtitle: 'Automatische Überwachung führungsloser Squads',
            stats: [
                ['Erste Warnung', 'Sofort', 'Bei erkanntem führungslosem Squad'],
                ['Erinnerungen', '–', 'Konfiguration wird geladen'],
                ['Strafgrenze', '–', 'Konfiguration wird geladen'],
                ['Prüfintervall', '5s', 'RCON-Spielerliste']
            ],
            description: 'Überwacht Squads auf eine besetzte Führungsrolle (Rollen 4, 9, 12, 14 und 17). Warnungen gehen gezielt an die Mitglieder des betroffenen Squads.',
            rules: [
                'Squads werden anhand von Team und Platoon identifiziert.',
                'Commander (Role 20) werden nicht als Squadmitglieder berücksichtigt.',
                'Nach einem Officer-Verlust wird eine zweite Spielerabfrage abgewartet.',
                'Der Strafmodus ist über die Serverkonfiguration steuerbar.'
            ]
        },
        mic: {
            title: 'Mic Check',
            subtitle: 'Kommunikationserinnerung für aktive Squadleads',
            stats: [
                ['Erste Erinnerung', '1 Min.', 'Nach Officer-Erkennung'],
                ['Wiederholung', '15 Min.', 'Solange Officer aktiv'],
                ['Führungsrollen', '4 / 9 / 12 / 14 / 17', 'Vom Monitor erkannte Rollen'],
                ['Bestätigung', 'Y', 'Admin-Nachricht']
            ],
            description: 'Erinnert ausschließlich aktive Squadleads an die verpflichtende Voice-Kommunikation.',
            rules: [
                'Nur Spieler in einer erkannten Führungsrolle erhalten die Nachricht.',
                'Bei einem Rollenwechsel wird der Erinnerungstimer zurückgesetzt.',
                'Commander mit Role 20 sind ausgeschlossen.',
                'Die Bestätigung belegt nur den Erhalt des Hinweises, keine tatsächliche Mikrofonaktivität.'
            ]
        }
    };

    static render(name) {
        const data = this.definitions[name];
        const page = document.getElementById('interfaceCard');

        if (!page || !data) return;

        page.innerHTML = `
            <div class="card seeding-page">
                <div class="seeding-header">
                    <div>
                        <h2>${data.title}</h2>
                        <p>${data.subtitle}</p>
                    </div>
                    
                </div>

                <div class="seeding-stats">
                    ${data.stats.map(([label, value, description]) => `
                        <div class="seeding-stat">
                            <span>${label}</span>
                            <strong>${value}</strong>
                            <small>${description}</small>
                        </div>
                    `).join('')}
                </div>

                <h3 style="margin-top:28px;">Monitor-Funktion</h3>
                <p style="color:var(--text-muted);line-height:1.7;">
                    ${data.description}
                </p>

                <h3 style="margin-top:28px;">Überwachungsregeln</h3>
                <div class="seeding-table-wrap">
                    <table class="seeding-table">
                        <thead>
                            <tr>
                                <th>Nr.</th>
                                <th>Regel / Verhalten</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${data.rules.map((rule, index) => `
                                <tr>
                                    <td>${index + 1}</td>
                                    <td>${rule}</td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>

                
            </div>
        `;
    }
}
