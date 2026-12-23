// Die Seite „Größte Dateien und Ordner“. Die Daten kommen von /api/groesste.
// Namen werden nur als Text eingesetzt (textContent), nie als HTML.
import { finderHref, formatCount, formatSize, NO_SHARE } from './ring-math.js';
import { element, folderButtons } from './buttons.js';
import { graphHref, KINDS, readQuery, visibleEntries, writeQuery } from './list-math.js';

const section = document.getElementById('largest');
const diskSelect = document.getElementById('disk');
const orderSelect = document.getElementById('order');
const filter = document.getElementById('filter');
const explain = document.getElementById('explain');
const stand = document.getElementById('stand');
const notice = document.getElementById('notice');
const head = document.getElementById('head');
const rows = document.getElementById('rows');

let state = readQuery(location.search);
let loaded = []; // Einträge der letzten Antwort
let hints = []; // Hinweise dazu
let request = 0; // nur die Antwort auf die neueste Anfrage zählt

function row(entry, columns) {
  const [name, folder, disk, size, last] = columns;
  const cell = (label, content) => {
    const td = element('td', { 'data-label': label });
    td.append(content);
    return td;
  };
  const tr = element('tr');
  const first = cell(name, element('strong', {}, entry.name));
  const actions = element('div', { class: 'actions' });
  actions.append(element('a', { href: graphHref(entry), class: 'button small' }, 'In der Grafik zeigen'),
    ...folderButtons(entry));
  if (!finderHref(entry)) actions.append(element('span', { class: 'note' }, NO_SHARE));
  first.append(actions);
  const lastText = state.art === 'ordner' ? formatCount(entry.dateien ?? 0) : entry.geaendertText ?? '–';
  tr.append(first, cell(folder, entry.ordner || 'direkt auf der Platte'), cell(disk, entry.plattenName),
    cell(size, formatSize(entry.groesse)), cell(last, lastText));
  return tr;
}

function draw() {
  const { columns } = KINDS[state.art];
  const visible = visibleEntries(loaded, filter.value, orderSelect.value);
  head.replaceChildren(...columns.map((c) => element('th', { scope: 'col' }, c)));
  rows.replaceChildren(...visible.map((e) => row(e, columns)));
  const empty = loaded.length === 0 ? 'Keine Einträge.' : visible.length === 0 ? 'Kein Name passt zur Suche.' : '';
  notice.textContent = [...hints, empty].filter(Boolean).join(' ');
}

// Beim Wechsel der Art passt die Sortierung womöglich nicht mehr.
const forKind = (art) => readQuery(writeQuery({ ...state, art }));

function showTabs() {
  for (const art of Object.keys(KINDS)) {
    const tab = document.getElementById(`tab-${art}`);
    tab.href = writeQuery(forKind(art));
    if (art === state.art) tab.setAttribute('aria-current', 'page');
    else tab.removeAttribute('aria-current');
  }
}

// showControls stellt Reiter, Auswahl und Erklärung auf den Zustand ein.
function showControls() {
  showTabs();
  diskSelect.value = state.platte;
  // Eine Platte aus einem alten Lesezeichen gibt es vielleicht nicht mehr.
  if (diskSelect.selectedIndex < 0) diskSelect.value = state.platte = 'alle';
  const { orders, explain: text } = KINDS[state.art];
  orderSelect.replaceChildren(...orders.map(([value, label]) => element('option', { value }, label)));
  orderSelect.value = state.sortierung;
  filter.value = state.suche;
  explain.textContent = text;
}

async function load() {
  const mine = ++request;
  showControls();
  loaded = [];
  hints = [];
  stand.textContent = '';
  rows.replaceChildren();
  notice.textContent = 'Wird geladen …';
  section.hidden = false;
  try {
    const response = await fetch(`/api/groesste${writeQuery(state)}`, { cache: 'no-store' });
    const body = await response.json();
    if (mine !== request) return;
    if (!response.ok) {
      notice.textContent = body.fehler;
      return;
    }
    loaded = body.eintraege;
    hints = body.hinweise ?? [];
    stand.textContent = `Stand: ${body.stand}. Was du seitdem gelöscht hast, verschwindet erst nach dem nächsten Einlesen.`;
    draw();
  } catch {
    if (mine === request) notice.textContent = 'Der Server antwortet gerade nicht.';
  }
}

function change(next) {
  state = { ...state, ...next };
  history.pushState(null, '', writeQuery(state));
  load();
}

// Sortieren und Suchen laden nichts neu und sollen „Zurück“ nicht füllen.
function refine(next) {
  state = { ...state, ...next };
  history.replaceState(null, '', writeQuery(state));
  showTabs();
  draw();
}

for (const art of Object.keys(KINDS)) {
  document.getElementById(`tab-${art}`).addEventListener('click', (event) => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    change(forKind(art));
  });
}
diskSelect.addEventListener('change', () => change({ platte: diskSelect.value }));
orderSelect.addEventListener('change', () => refine({ sortierung: orderSelect.value }));
filter.addEventListener('input', () => refine({ suche: filter.value }));
window.addEventListener('popstate', () => {
  state = readQuery(location.search);
  load();
});
load();
