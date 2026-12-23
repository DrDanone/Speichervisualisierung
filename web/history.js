// Die Verlaufsgrafik und die Tabelle „Am stärksten gewachsen“ auf der
// Startseite. Die Daten kommen von /api/verlauf; Namen werden nur als Text
// eingesetzt (textContent), nie als HTML.
import { element } from './buttons.js';
import { allTimes, BOX, nearest, polyline, scales, timeAt, valuesAt } from './history-math.js';
import { formatSize } from './ring-math.js';

const byId = (id) => document.getElementById(id);
const section = byId('trend');
const notice = byId('trend-notice');
const chart = byId('chart');
const detail = byId('trend-detail');
const legend = byId('trend-legend');
const buttons = section.querySelectorAll('button[data-days]');

let shown = null; // { lines, scale, times, selected, cursor }
let request = 0; // nur die Antwort auf die neueste Anfrage zählt

function svg(tag, attributes, text) {
  const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  if (text !== undefined) node.textContent = text;
  return node;
}

// Das Bild ist so breit wie sein Platz, damit die Beschriftung auf dem Handy
// nicht mit verkleinert wird.
let box = BOX;

function select(t) {
  shown.selected = t;
  const x = shown.scale.x(t);
  shown.cursor.setAttribute('x1', x);
  shown.cursor.setAttribute('x2', x);
  detail.textContent = valuesAt(shown.lines, t, formatSize);
}

function drawChart(lines) {
  box = { ...BOX, width: Math.max(280, Math.round(chart.clientWidth)) };
  chart.setAttribute('viewBox', `0 0 ${box.width} ${box.height}`);
  const scale = scales(lines, box);
  const parts = [];
  for (const value of scale.ticks) {
    const y = scale.y(value);
    parts.push(svg('line', { class: 'grid', x1: box.left, x2: box.width - box.right, y1: y, y2: y }),
      svg('text', { x: box.left - 6, y: y + 4, 'text-anchor': 'end' }, value === 0 ? '0' : formatSize(value)));
  }
  const dateOf = (t) => lines.flatMap((l) => l.punkte).find((p) => p.t === t).datum.split(',')[0];
  const bottom = box.height - 6;
  parts.push(svg('text', { x: box.left, y: bottom }, dateOf(scale.first)),
    svg('text', { x: box.width - box.right, y: bottom, 'text-anchor': 'end' }, dateOf(scale.last)));
  const cursor = svg('line', { class: 'cursor', y1: box.top, y2: box.height - box.bottom });
  parts.push(cursor);
  for (const line of lines) {
    parts.push(svg('polyline', { class: line.farbe, points: polyline(line.punkte, scale) }));
    // Punkte nur, solange sie einzeln zu erkennen sind.
    if (line.punkte.length <= 40) {
      parts.push(...line.punkte.map((p) => svg('circle', { class: line.farbe, cx: scale.x(p.t), cy: scale.y(p.belegt), r: 3 })));
    }
  }
  chart.replaceChildren(...parts);
  shown = { lines, scale, times: allTimes(lines), cursor };
  select(shown.times.at(-1));
  legend.replaceChildren(...lines.map((line) => {
    const item = element('li');
    item.append(element('span', { class: `swatch ${line.farbe}`, 'aria-hidden': 'true' }), line.name);
    return item;
  }));
}

function drawGrowth(changes, period) {
  byId('growth').hidden = period === undefined;
  byId('growth-period').textContent = changes.length ? period ?? '' : 'In diesem Zeitraum hat sich kein Ordner nennenswert verändert.';
  byId('growth-rows').replaceChildren(...changes.map((change) => {
    const row = element('tr');
    row.append(element('td', {}, change.ordner), element('td', {}, change.text));
    return row;
  }));
  byId('growth-rows').closest('table').hidden = changes.length === 0;
}

async function load(days) {
  const mine = ++request;
  for (const button of buttons) button.setAttribute('aria-pressed', String(button.dataset.days === days));
  notice.textContent = 'Wird geladen …';
  section.hidden = false;
  try {
    const response = await fetch(`/api/verlauf?platte=alle&tage=${days}`, { cache: 'no-store' });
    const body = await response.json();
    if (mine !== request) return;
    notice.textContent = response.ok ? (body.hinweise ?? []).join(' ') : body.fehler;
    const lines = response.ok ? body.linien : [];
    byId('trend-chart').hidden = lines.length === 0;
    byId('trend-since').textContent = (response.ok && body.seit) || '';
    if (lines.length) drawChart(lines);
    else shown = null;
    byId('trend-forecast').textContent = (response.ok && body.prognose) || '';
    drawGrowth(response.ok ? body.gewachsen : [], response.ok ? body.zeitraum : undefined);
  } catch {
    if (mine !== request) return;
    notice.textContent = 'Der Server antwortet gerade nicht.';
    byId('trend-chart').hidden = true;
    byId('growth').hidden = true;
    byId('trend-forecast').textContent = '';
    shown = null;
  }
}

function point(event) {
  if (!shown) return;
  const frame = chart.getBoundingClientRect();
  const x = ((event.clientX - frame.left) / frame.width) * box.width;
  select(nearest(shown.times, timeAt(x, shown.scale, box)));
}

chart.addEventListener('pointermove', point);
chart.addEventListener('pointerdown', point);
chart.addEventListener('keydown', (event) => {
  const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
  if (!step || !shown) return;
  event.preventDefault();
  const index = shown.times.indexOf(shown.selected) + step;
  select(shown.times[Math.min(shown.times.length - 1, Math.max(0, index))]);
});
window.addEventListener('resize', () => {
  if (shown && Math.round(chart.clientWidth) !== box.width) drawChart(shown.lines);
});
for (const button of buttons) button.addEventListener('click', () => load(button.dataset.days));
load('90');
