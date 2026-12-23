import assert from 'node:assert/strict';
import { test } from 'node:test';
import { allTimes, BOX, nearest, niceMax, polyline, scales, timeAt, valuesAt } from './history-math.js';

const lines = [
  { name: 'A', punkte: [{ t: 0, belegt: 100, datum: 'eins' }, { t: 100, belegt: 180, datum: 'zwei' }] },
  { name: 'Gesamt', punkte: [{ t: 100, belegt: 190, datum: 'zwei' }] },
];

test('niceMax rundet auf glatte Werte', () => {
  assert.equal(niceMax(0), 1);
  assert.equal(niceMax(190), 200);
  assert.equal(niceMax(2.1e12), 2.5e12);
  assert.equal(niceMax(5e12), 5e12);
});

test('Achsen reichen von null bis zur glatten Obergrenze und vom ersten zum letzten Punkt', () => {
  const s = scales(lines);
  assert.equal(s.max, 200);
  assert.equal(s.x(0), BOX.left);
  assert.equal(s.x(100), BOX.width - BOX.right);
  assert.equal(s.y(0), BOX.height - BOX.bottom);
  assert.equal(s.y(200), BOX.top);
  assert.deepEqual(s.ticks, [0, 50, 100, 150, 200]);
  assert.equal(polyline(lines[0].punkte, s).split(' ').length, 2);
});

test('Zeiger findet den nächsten Zeitpunkt', () => {
  const s = scales(lines);
  assert.deepEqual(allTimes(lines), [0, 100]);
  assert.equal(nearest([0, 100], timeAt(BOX.left - 50, s)), 0);
  assert.equal(nearest([0, 100], timeAt(BOX.width, s)), 100);
});

test('Datum und Werte nur der Linien, die dort einen Punkt haben', () => {
  assert.equal(valuesAt(lines, 0, String), 'eins · A: 100');
  assert.equal(valuesAt(lines, 100, String), 'zwei · A: 180 · Gesamt: 190');
});
