import test from 'node:test';
import assert from 'node:assert/strict';
import { translate } from '../js/core/i18n.js';
import { catalog } from '../js/core/translations.js';

test('switches command labels, monitor status and accessible hints in both directions', () => {
    assert.equal(translate('Commands', 'de'), 'Befehle');
    assert.equal(translate('Befehle', 'en'), 'Commands');
    assert.equal(translate('⭐・Add VIP', 'de'), '⭐・VIP hinzufügen');
    assert.equal(translate('⭐・VIP hinzufügen', 'en'), '⭐・Add VIP');
    assert.equal(translate('Prüfung nötig', 'en'), 'Review needed');
    assert.equal(translate('Spieler suchen', 'en'), 'Search players');
    assert.equal(translate('QUICK ACTIONS', 'de'), 'SCHNELLAKTIONEN');
});

test('preserves player names in prompts, numbers and unknown protocol values', () => {
    assert.equal(translate('Send message to [CLAN] Commands:', 'de'), 'Nachricht an [CLAN] Commands senden:');
    assert.equal(translate('42 Spieler', 'en'), '42 players');
    assert.equal(translate('1 Spieler', 'en'), '1 player');
    assert.equal(translate('1 Sekunden', 'en'), '1 second');
    assert.equal(translate('GetAdminLog', 'de'), 'GetAdminLog');
    assert.equal(translate('wdeva_warfare_day', 'de'), 'wdeva_warfare_day');
    assert.equal(translate('ID-ABC-123', 'en'), 'ID-ABC-123');
});

test('each catalog entry has two texts and matching named placeholders', () => {
    assert.ok(catalog.length > 300);
    for (const pair of catalog) {
        assert.equal(pair.length, 2, pair[0]);
        assert.ok(pair.every(Boolean), pair[0]);
        const variables = value => [...value.matchAll(/\{\w+\}/g)].map(m => m[0]).sort();
        assert.deepEqual(variables(pair[0]), variables(pair[1]), pair[0]);
    }
});


test('response controls have clean bilingual labels', () => {
    assert.equal(translate('Privacy First', 'de'), 'Datenschutz zuerst');
    assert.equal(translate('Copy Response', 'de'), 'Antwort kopieren');
    assert.equal(translate('Datenschutz zuerst', 'en'), 'Privacy First');
    assert.equal(translate('Antwort kopieren', 'en'), 'Copy Response');
});
