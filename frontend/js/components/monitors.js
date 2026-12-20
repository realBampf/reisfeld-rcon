import { ChatConfigComponent } from './monitor-chat-config.js?v=0.11.3';
import { SeedingComponent } from './seeding.js?v=0.11.3';
import { MonitorDetailsComponent } from './monitor-details.js?v=0.11.3';
import { MonitorSettingsComponent } from './monitor-settings.js?v=0.11.3';
import { PlayersComponent } from './players.js?v=0.11.3';
import { OperationsComponent } from './operations.js?v=0.11.3';

export class MonitorsComponent {
    static selected = 'seeding';

    static render() {
        if (this.selected === 'rewards') {
            SeedingComponent.stopLiveRefresh();
            PlayersComponent.stopRefresh();
            document.querySelectorAll('.menu-button').forEach(button => button.classList.remove('active'));
            OperationsComponent.renderRewards();
            this.renderSelector();
            document.getElementById('seedingMenuBtn')?.classList.add('active');
            return;
        }
        if (this.selected === 'chat') {
            SeedingComponent.stopLiveRefresh();

            document.querySelectorAll('.menu-button')
                .forEach(button => button.classList.remove('active'));

            ChatConfigComponent.open();
            this.renderSelector();

            document.getElementById('seedingMenuBtn')
                ?.classList.add('active');

            return;
        }
        const page = document.getElementById('interfaceCard');
        if (!page) return;

        if (this.selected === 'seeding') {
            SeedingComponent.render();
        } else {
            SeedingComponent.stopLiveRefresh();
            PlayersComponent.stopRefresh();

            document.querySelectorAll('.menu-button')
                .forEach(button => button.classList.remove('active'));

            MonitorDetailsComponent.render(this.selected);
        }

        this.renderSelector();

        
        const settingsPanel = document.createElement('div');
        settingsPanel.id = 'monitorSettingsPanel';

        const stats = page.querySelector('.seeding-stats');

        if (stats) {
            stats.insertAdjacentElement('afterend', settingsPanel);
        } else {
            page.appendChild(settingsPanel);
        }

        MonitorSettingsComponent.render(this.selected);
        MonitorSettingsComponent.load(this.selected);

        document.getElementById('seedingMenuBtn')
            ?.classList.add('active');
    }

    static renderSelector() {
        const page = document.getElementById('interfaceCard');
        if (!page) return;

        const selector = document.createElement('div');
        selector.id = 'monitorSelector';
        selector.className = 'card';

        selector.style.cssText =
            'margin-bottom:16px;padding:18px;';

        selector.innerHTML = `
            <div style="display:flex;align-items:center;gap:16px;flex-wrap:wrap;">
                <div style="flex:1;min-width:180px;">
                    <h2 style="margin:0 0 4px;">MONITORS</h2>
                    <p style="margin:0;color:var(--text-muted);">
                        ReisfeldRCON – Automated Server Administration
                    </p>
                </div>
            </div>

            <select id="monitorDropdown"
                    style="width:100%;margin-top:16px;padding:12px;"
                    onchange="window.selectMonitor(this.value)">
                <option value="seeding">Seeding Monitor</option>
                <option value="welcome">Welcome Monitor</option>
                <option value="squadlead">Squadlead Check</option>
                <option value="mic">Mic Check</option>
                <option value="chat">Chat Monitor</option>
                <option value="rewards">VIP-Vergabe & Aufträge</option>
            </select>
        `;

        page.prepend(selector);
        OperationsComponent.mount(selector);

        document.getElementById('monitorDropdown').value =
            this.selected;
    }

    static select(name) {
        if (!['seeding', 'welcome', 'squadlead', 'mic', 'chat', 'rewards'].includes(name)) {
            return;
        }

        this.selected = name;
        this.render();
    }
}

window.showMonitorsPage = () => MonitorsComponent.render();
window.selectMonitor = name => MonitorsComponent.select(name);
