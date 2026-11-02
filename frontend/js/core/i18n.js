import { catalog } from './translations.js?v=0.10.0';

const normalize = value => String(value).replace(/\s+/g, ' ').trim();
const escapeRegex = value => value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
const entries = catalog.map(([de, en]) => ({ de, en }));
const exact = new Map();
const patterns = [];
for (const entry of entries) {
    for (const language of ['de', 'en']) {
        const source = normalize(entry[language]);
        if (!source.includes('{')) {
            exact.set(source.toLowerCase(), entry);
        } else {
            const names = [];
            const regex = source.split(/(\{\w+\})/).map(part => {
                if (/^\{\w+\}$/.test(part)) { names.push(part.slice(1, -1)); return '(.+?)'; }
                return escapeRegex(part);
            }).join('');
            patterns.push({ regex: new RegExp(`^${regex}$`, 'u'), names, entry });
        }
    }
}

let language = 'de';
let initialized = false;
const textSources = new WeakMap();
const attributeSources = new WeakMap();
const excluded = 'script,style,textarea,pre,code,[translate="no"],#response:not([data-ui-message]),.reisfeld-player-name,.player-name,.player-detail-name,.clan-tag,.reisfeld-menu-heading';

export function translate(value, target = language) {
    const original = String(value ?? '');
    const source = normalize(original);
    if (!source) return original;
    const direct = exact.get(source.toLowerCase());
    if (direct) {
        let translated = direct[target];
        if (source === source.toUpperCase() && source !== source.toLowerCase()) translated = translated.toUpperCase();
        return original.replace(original.trim(), translated);
    }
    for (const { regex, names, entry } of patterns) {
        const match = source.match(regex);
        if (!match) continue;
        const values = Object.fromEntries(names.map((name, i) => [name,
            ['error', 'monitor', 'role'].includes(name) ? translate(match[i + 1], target) : match[i + 1]]));
        let template = entry[target];
        if (values.count === '1') {
            template = target === 'en'
                ? template.replace('{count} players', '{count} player').replace('{count} candidates', '{count} candidate').replace('{count} seconds', '{count} second')
                : template.replace('{count} Kandidaten', '{count} Kandidat').replace('{count} Sekunden', '{count} Sekunde');
        }
        return template.replace(/\{(\w+)\}/g, (_, name) => values[name] ?? `{${name}}`);
    }
    // Preserve command icons while translating only their known label.
    const prefix = source.match(/^[^\p{L}\p{N}]+/u)?.[0];
    if (prefix) {
        const rest = source.slice(prefix.length);
        const translated = translate(rest, target);
        if (translated !== rest) return prefix + translated;
    }
    return original;
}

function updateText(node) {
    const parent = node.parentElement;
    if (!parent || parent.closest(excluded)) return;
    const previous = textSources.get(node);
    const source = previous && node.nodeValue === previous.last ? previous.source : node.nodeValue;
    const translated = translate(source);
    textSources.set(node, { source, last: translated });
    if (translated !== node.nodeValue) node.nodeValue = translated;
}

function updateAttributes(element) {
    if (element.closest(excluded)) return;
    let saved = attributeSources.get(element);
    if (!saved) { saved = {}; attributeSources.set(element, saved); }
    for (const name of ['placeholder', 'title', 'aria-label']) {
        if (!element.hasAttribute(name)) continue;
        const current = element.getAttribute(name);
        const source = saved[name] && current === saved[name].last ? saved[name].source : current;
        const translated = translate(source);
        saved[name] = { source, last: translated };
        if (current !== translated) element.setAttribute(name, translated);
    }
}

export function localize(root = document.body) {
    if (root.nodeType === 3) { updateText(root); return; }
    if (root.nodeType !== 1 || root.closest(excluded)) return;
    updateAttributes(root);
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
        const node = walker.currentNode;
        if (node.nodeType === 3) updateText(node);
        else updateAttributes(node);
    }
}

export const I18n = {
    get language() { return language; },
    get locale() { return language === 'de' ? 'de-DE' : 'en-GB'; },
    t: translate,
    confirm(message) { return window.confirm(translate(message)); },
    prompt(message, initial) { return window.prompt(translate(message), initial); },
    alert(message) { return window.alert(translate(message)); },
    setLanguage(value) {
        if (!['de', 'en'].includes(value)) return;
        language = value;
        try { localStorage.setItem('reisfeld.language', value); } catch { /* Private browsing can disallow storage. */ }
        document.documentElement.lang = value;
        const selector = document.getElementById('languageSelect');
        if (selector) selector.value = value;
        localize();
        document.dispatchEvent(new CustomEvent('languageChanged', { detail: { language: value } }));
    },
    init() {
        if (initialized) return;
        initialized = true;
        let preferred;
        try { preferred = localStorage.getItem('reisfeld.language'); } catch { /* Optional persistence. */ }
        this.setLanguage(['de', 'en'].includes(preferred) ? preferred : (navigator.language?.startsWith('de') ? 'de' : 'en'));
        document.getElementById('languageSelect')?.addEventListener('change', event => this.setLanguage(event.target.value));
        // Adapt legacy renderers without rebuilding forms or touching their values.
        const observer = new MutationObserver(records => {
            for (const record of records) {
                if (record.type === 'childList') record.addedNodes.forEach(node => localize(node));
                else if (record.type === 'characterData') updateText(record.target);
                else updateAttributes(record.target);
            }
        });
        observer.observe(document.body, { subtree: true, childList: true, characterData: true,
            attributes: true, attributeFilter: ['placeholder', 'title', 'aria-label'] });
    }
};
