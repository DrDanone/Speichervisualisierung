import assert from 'node:assert/strict';
import test from 'node:test';

import { graphHref, readQuery, visibleEntries, writeQuery } from './list-math.js';

const entries = [
  { name: 'Urlaub.mkv', groesse: 30, geaendert: 1 },
  { name: 'Übung.mov', groesse: 20, geaendert: 3 },
  { name: 'alt.zip', groesse: 10 },
];
const names = (list) => list.map((e) => e.name);

test('Filter achtet nicht auf groß und klein, auch bei Umlauten', () => {
  assert.deepEqual(names(visibleEntries(entries, ' ÜB ', 'groesse')), ['Übung.mov']);
  // Der Mac schreibt Umlaute in Dateinamen zerlegt.
  assert.equal(visibleEntries([{ name: 'U\u0308bung' }], 'üb', 'groesse').length, 1);
});

test('Sortieren nach Größe und Datum, ohne Datum immer ans Ende', () => {
  assert.deepEqual(names(visibleEntries(entries, '', 'groesse')), ['Urlaub.mkv', 'Übung.mov', 'alt.zip']);
  assert.deepEqual(names(visibleEntries(entries, '', 'neu')), ['Übung.mov', 'Urlaub.mkv', 'alt.zip']);
  assert.deepEqual(names(visibleEntries(entries, '', 'alt')), ['Urlaub.mkv', 'Übung.mov', 'alt.zip']);
  assert.equal(entries[0].name, 'Urlaub.mkv', 'die geladene Liste bleibt unverändert');
});

test('Seitenadresse merkt sich Art, Platte, Sortierung und Suche', () => {
  const start = { art: 'dateien', platte: 'alle', sortierung: 'groesse', suche: '' };
  assert.deepEqual(readQuery(''), start);
  assert.deepEqual(readQuery('?art=unsinn&sortierung=dateien'), start);
  const state = { art: 'ordner', platte: 'a', sortierung: 'dateien', suche: 'A & B' };
  assert.deepEqual(readQuery(writeQuery(state)), state);
  assert.equal(writeQuery(start), '?art=dateien&platte=alle');
});

test('Verweis in die Grafik kodiert den Ordner', () => {
  assert.equal(graphHref({ platte: 'a', pfad: '' }), '/platte/a');
  assert.equal(graphHref({ platte: 'a', pfad: 'A & B/#1' }), '/platte/a?pfad=A%20%26%20B%2F%231');
});
