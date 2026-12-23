import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  arcPath, describeEntry, explanation, finderHref, folderTarget, freeNode, formatFiles, freeShownByDefault, formatPercent, formatSize, listColors, pageQuery, pageTitle, ringSegments,
} from './ring-math.js';

const dir = (n, s, c) => ({ n, s, f: 1, c });

test('Winkel sind proportional zur Größe, Unterordner liegen in ihrem Ordner', () => {
  const tree = dir('A', 100, [dir('gross', 75, [dir('innen', 25)]), dir('klein', 25)]);
  const got = ringSegments(tree).map((s) => [s.node.n, s.level, s.start, s.end]);
  assert.deepEqual(got, [['gross', 1, 0, 270], ['innen', 2, 0, 90], ['klein', 1, 270, 360]]);
});

test('Farben: Ordner der ersten Ebene je eine, Unterordner dieselbe, Dateien ein heller Ton davon', () => {
  const tree = dir('A', 100, [
    dir('eins', 40, [dir('innen', 20), { n: 'f', s: 20, f: 1, file: true }]),
    dir('zwei', 40),
    { n: '(weitere)', s: 20, f: 2, agg: true },
  ]);
  const got = Object.fromEntries(ringSegments(tree).map((s) => [s.node.n, s.color]));
  assert.deepEqual(got, { eins: 'farbe0', innen: 'farbe0', f: 'farbe0 datei', zwei: 'farbe1', '(weitere)': 'grau datei' });
  assert.deepEqual(listColors(tree.c, 'farbe2'), ['farbe0', 'farbe1', 'farbe2 datei']);
  assert.deepEqual(listColors([{ n: 'P', farbe: 'farbe3' }]), ['farbe3']);
  assert.deepEqual(listColors([{ n: 'Rest', agg: true, info: 'x' }, freeNode(1)], 'farbe2'), ['grau', 'frei']);
});

test('Pfade folgen den Schlüsseln der Platten', () => {
  const tree = dir('Alle', 10, [{ n: 'HDD 1', k: 'hdd1', s: 10, f: 1, c: [dir('x', 10)] }]);
  assert.deepEqual(ringSegments(tree).map((s) => s.path), [['hdd1'], ['hdd1', 'x']]);
});

test('Abschnitte unter 0,5 Grad werden nicht einzeln gezeichnet', () => {
  const tiny = Array.from({ length: 100 }, (_, i) => dir(`t${i}`, 1));
  const segments = ringSegments(dir('A', 1000, [dir('gross', 900), ...tiny]));
  assert.equal(segments.length, 2);
  assert.equal(segments[1].node.n, '100 kleine Einträge');
  assert.equal(segments[1].node.s, 100);
  assert.equal(segments[1].folder, false);
  assert.equal(ringSegments(dir('A', 10000, [dir('gross', 9999), dir('winzig', 1)])).length, 1);
});

test('nur drei Ringe, leerer Ordner ohne Abschnitte', () => {
  const tree = dir('A', 1, [dir('1', 1, [dir('2', 1, [dir('3', 1, [dir('4', 1)])])])]);
  assert.equal(ringSegments(tree).length, 3);
  assert.deepEqual(ringSegments(dir('leer', 0)), []);
});

test('Ringabschnitt als SVG-Pfad, voller Kreis in zwei Hälften', () => {
  assert.equal(arcPath(1, 2, 0, 90), 'M 0 -2 A 2 2 0 0 1 2 0 L 1 0 A 1 1 0 0 0 0 -1 Z');
  assert.equal(arcPath(1, 2, 0, 360).match(/M /g).length, 2);
});

test('Größen wie auf dem Server', () => {
  const cases = [
    [0, '0 Bytes'], [999, '999 Bytes'], [1000, '1,0 kB'], [1_500_000, '1,5 MB'],
    [999_949_999, '999,9 MB'], [999_950_000, '1,0 GB'], [1_180_000_000_000, '1,2 TB'],
    [1_000_000_000_000_000, '1,0 PB'],
  ];
  for (const [bytes, want] of cases) assert.equal(formatSize(bytes), want);
});

test('Anteil, Anzahl und Adresse', () => {
  assert.equal(formatPercent(1, 3), '33,3 %');
  assert.equal(formatPercent(1, 100000), 'unter 0,1 %');
  assert.equal(formatPercent(0, 0), '0,0 %');
  assert.equal(formatFiles(1), '1 Datei');
  assert.equal(formatFiles(12345), '12.345 Dateien');
  assert.equal(pageQuery(''), '');
  assert.equal(pageQuery('a b/c&d'), '?pfad=a%20b%2Fc%26d');
});

test('Beim Zeigen: Anzahl auch bei „(kleinere Dateien)“, nicht bei einer einzelnen Datei', () => {
  const small = { n: '(kleinere Dateien)', s: 500, f: 1234, file: true, agg: true };
  assert.equal(describeEntry(small, 1000), '(kleinere Dateien) · 500 Bytes · 50,0 % · 1.234 Dateien');
  assert.equal(describeEntry({ n: 'a.mkv', s: 500, f: 1, file: true }, 1000), 'a.mkv · 500 Bytes · 50,0 %');
  assert.equal(describeEntry({ n: 'Rest', s: 500, f: 0, agg: true, info: 'Warum.' }, 1000), 'Rest · 500 Bytes · 50,0 % – Warum.');
});

test('Seitentitel nennt den offenen Ordner', () => {
  assert.equal(pageTitle(['HDD 1']), 'HDD 1 – Speicher');
  assert.equal(pageTitle(['HDD 1', 'Filme', '2024']), '2024 – HDD 1 – Speicher');
});

test('Freier Platz ist ein eigener Abschnitt innen, die Anteile beziehen sich auf alles', () => {
  const tree = dir('A', 25, [dir('x', 25, [dir('y', 25)])]);
  const segments = ringSegments(tree, { base: 'farbe1', free: 75, freeInfo: 'Warum.' });
  assert.deepEqual(segments.map((s) => [s.node.n, s.level, s.start, s.end, s.color]), [
    ['x', 1, 0, 90, 'farbe0'], ['y', 2, 0, 90, 'farbe0'], ['Frei', 1, 90, 360, 'frei'],
  ]);
  assert.equal(describeEntry(segments[2].node, 100), 'Frei · 75 Bytes · 75,0 % – Warum.');
  // Eine leere, aber freie Platte zeigt nur den freien Platz.
  assert.equal(ringSegments(dir('leer', 0), { free: 5 }).length, 1);
});

test('Erklärung neben dem Ring', () => {
  assert.match(explanation(dir('A', 1, []), true, true), /Innen stehen die Platten.*Gestrichelt: freier Platz/);
  const plain = explanation(dir('A', 1, []), false, false);
  assert.doesNotMatch(plain, /Gestrichelt|Grau/);
  assert.match(explanation(dir('A', 1, [{ n: 'P', s: 1, c: [{ n: 'Rest', s: 1, info: 'x' }] }]), true, false), /Grau/);
});

test('Ist fast alles frei, wird der freie Platz zunächst ausgeblendet', () => {
  assert.equal(freeShownByDefault(21, 620), false);
  assert.equal(freeShownByDefault(0, 620), false);
  assert.equal(freeShownByDefault(50, 950), true);
  assert.equal(freeShownByDefault(600, 400), true);
  assert.equal(freeShownByDefault(0, 0), true);
  assert.match(explanation(dir('A', 1, []), true, false, true), /Der freie Platz ist viel größer als die gezeigten Ordner und deshalb ausgeblendet/);
});

test('Ordner bekommen nie die Farbe der Dateien direkt daneben', () => {
  const tree = dir('P', 3, [dir('a', 1), dir('b', 1), { n: 'f', s: 1, f: 1, file: true }]);
  const colors = ringSegments(tree, { base: 'farbe0' }).map((s) => s.color);
  assert.deepEqual(colors, ['farbe1', 'farbe2', 'farbe0 datei']);
  assert.deepEqual(listColors(tree.c, 'farbe0'), ['farbe1', 'farbe2', 'farbe0 datei']);
});

test('Knöpfe: Ordner meint sich selbst, Datei ihren Ordner, Rest nichts', () => {
  const file = { n: 'f.mkv', s: 40, f: 1, file: true };
  const tree = dir('A', 100, [dir('eins', 60), file]);
  const [folder, leaf] = ringSegments(tree);
  assert.equal(folderTarget(folder.node, folder.parent).folder.n, 'eins');
  assert.equal(folderTarget(leaf.node, leaf.parent).folder, tree);
  assert.equal(folderTarget(leaf.node, leaf.parent).label, 'Ordner von „f.mkv“');
  assert.equal(folderTarget(freeNode(1), tree), null);
  assert.equal(folderTarget({ n: '(weitere)', agg: true }, tree), null);
});

test('Nur smb-Adressen werden zum Link', () => {
  assert.equal(finderHref({ finder: 'smb://server/A' }), 'smb://server/A');
  assert.equal(finderHref({ finder: 'javascript:alert(1)' }), null);
  assert.equal(finderHref({}), null);
});
