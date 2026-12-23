// Ringgrafik und Liste einer Platte oder aller Platten. Die Daten kommen von
// /api/baum. Namen werden nur als Text eingesetzt (textContent), nie als HTML.
import {
  arcPath, describeEntry, formatPercent, formatSize, listColors, pageQuery, pageTitle, ringSegments,
} from './ring-math.js';

const SVG = 'http://www.w3.org/2000/svg';
const CENTER = 62;
const RING = 44;

const explorer = document.getElementById('explorer');
const disk = explorer.dataset.disk;
const crumbs = document.getElementById('crumbs');
const notice = document.getElementById('notice');
const ring = document.getElementById('ring');
const detail = document.getElementById('detail');
const entries = document.getElementById('entries');

let view = null; // die angezeigte Antwort
let request = 0; // nur die Antwort auf die neueste Anfrage zählt
let pointer = 'mouse';
let selected = null; // zuletzt angetippter Abschnitt

const currentPath = () => new URLSearchParams(location.search).get('pfad') ?? '';
const join = (base, parts) => [...(base === '' ? [] : [base]), ...parts].join('/');

function element(tag, attributes = {}, text) {
  const node = document.createElement(tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  if (text !== undefined) node.textContent = text;
  return node;
}

function shape(tag, attributes = {}, text) {
  const node = document.createElementNS(SVG, tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  if (text !== undefined) node.textContent = text;
  return node;
}

// link ist eine echte Adresse (Lesezeichen, neuer Tab); der einfache Klick
// lädt nur die Daten.
function link(path, text) {
  const a = element('a', { href: location.pathname + pageQuery(path) }, text);
  a.addEventListener('click', (event) => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    open(path);
  });
  return a;
}

async function fetchTree(path) {
  const query = new URLSearchParams({ platte: disk, pfad: path });
  const response = await fetch(`/api/baum?${query}`, { cache: 'no-store' });
  const body = await response.json();
  return { ok: response.ok, body };
}

// load holt den Ordner und zeigt ihn. Gibt es ihn nicht (mehr), erscheint der
// tiefste vorhandene Ordner mit einem Hinweis.
async function load(path, hint = '') {
  const mine = ++request;
  try {
    const { ok, body } = await fetchTree(path);
    if (mine !== request) return;
    if (!ok && typeof body.vorhanden === 'string' && body.vorhanden !== path) {
      history.replaceState(null, '', location.pathname + pageQuery(body.vorhanden));
      await load(body.vorhanden, `${body.fehler} Hier ist der nächste vorhandene Ordner darüber.`);
      return;
    }
    if (!ok) {
      notice.textContent = body.fehler;
      explorer.hidden = false;
      return;
    }
    // Beim Neuzeichnen verschwindet das angewählte Element; ohne das Folgende
    // begänne die Bedienung mit der Tastatur wieder am Seitenanfang.
    const hadFocus = explorer.contains(document.activeElement);
    view = body;
    selected = null;
    notice.textContent = [hint, ...(body.hinweise ?? [])].filter(Boolean).join(' ');
    detail.textContent = '';
    explorer.hidden = false;
    drawCrumbs();
    drawRing();
    drawList();
    document.title = pageTitle(view.namen);
    if (hadFocus) crumbs.querySelector('[aria-current]').focus({ preventScroll: true });
  } catch {
    if (mine !== request) return;
    notice.textContent = 'Der Server antwortet gerade nicht.';
    explorer.hidden = false;
  }
}

function open(path) {
  history.pushState(null, '', location.pathname + pageQuery(path));
  load(path);
}

function up() {
  if (view.pfad === '') return;
  open(view.pfad.split('/').slice(0, -1).join('/'));
}

function drawCrumbs() {
  const parts = view.pfad === '' ? [] : view.pfad.split('/');
  crumbs.replaceChildren(...view.namen.map((name, i) => {
    const item = element('li');
    if (i === view.namen.length - 1) item.append(element('span', { 'aria-current': 'page', tabindex: '-1' }, name));
    else item.append(link(parts.slice(0, i).join('/'), name));
    return item;
  }));
}

const describe = (node) => describeEntry(node, view.baum.s);

function drawRing() {
  const tree = view.baum;
  const root = shape('g', { class: 'turn' });
  for (const segment of ringSegments(tree)) {
    const inner = CENTER + (segment.level - 1) * RING;
    const path = shape('path', {
      d: arcPath(inner, inner + RING, segment.start, segment.end),
      class: `${segment.color} ebene${segment.level}${segment.folder ? ' folder' : ''}`,
    });
    path.append(shape('title', {}, describe(segment.node)));
    path.addEventListener('pointerenter', (event) => {
      if (event.pointerType !== 'touch') detail.textContent = describe(segment.node);
    });
    path.addEventListener('pointerdown', (event) => { pointer = event.pointerType; });
    path.addEventListener('click', () => {
      detail.textContent = describe(segment.node);
      // Auf dem Handy zeigt das erste Antippen die Angaben, das zweite öffnet.
      const confirmed = pointer !== 'touch' || selected === path;
      selected?.classList.remove('selected');
      selected = path;
      path.classList.add('selected');
      if (segment.folder && confirmed) open(join(view.pfad, segment.path));
    });
    root.append(path);
  }

  const canGoUp = view.pfad !== '';
  const center = shape('g', { class: canGoUp ? 'center up' : 'center' });
  if (canGoUp) {
    center.setAttribute('role', 'button');
    center.setAttribute('tabindex', '0');
    center.setAttribute('aria-label', 'Eine Ebene zurück');
    center.addEventListener('click', up);
    center.addEventListener('keydown', (event) => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      up();
    });
  }
  const name = tree.n.length > 16 ? `${tree.n.slice(0, 15)}…` : tree.n;
  center.append(
    shape('circle', { r: CENTER - 4 }),
    shape('title', {}, canGoUp ? `${tree.n} – eine Ebene zurück` : tree.n),
    shape('text', { y: -6, class: 'center-name' }, name),
    shape('text', { y: 16 }, formatSize(tree.s)),
  );
  ring.replaceChildren(root, center);
}

function drawList() {
  const children = view.baum.c ?? [];
  if (children.length === 0) {
    entries.replaceChildren(element('li', { class: 'empty' }, 'Dieser Ordner ist leer.'));
    return;
  }
  const colors = listColors(children);
  entries.replaceChildren(...children.map((node, i) => {
    const item = element('li');
    const head = element('div', { class: 'entry-head' });
    const folder = !node.file && !node.agg;
    head.append(folder ? link(join(view.pfad, [node.k ?? node.n]), node.n) : element('span', {}, node.n));
    head.append(element('span', { class: 'entry-size' }, `${formatSize(node.s)} · ${formatPercent(node.s, view.baum.s)}`));
    const bar = shape('svg', { class: 'entry-bar', 'aria-hidden': 'true', focusable: 'false' });
    const share = view.baum.s > 0 ? (node.s / view.baum.s) * 100 : 0;
    bar.append(shape('rect', { class: colors[i], x: 0, y: 0, width: `${share.toFixed(3)}%`, height: '100%' }));
    item.append(head, bar);
    if (node.info) item.append(element('p', { class: 'note' }, node.info));
    return item;
  }));
}

window.addEventListener('popstate', () => load(currentPath()));
load(currentPath());
