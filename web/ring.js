// Ringgrafik und Liste einer Platte oder aller Platten. Die Daten kommen von
// /api/baum. Namen werden nur als Text eingesetzt (textContent), nie als HTML.
import {
  arcPath, describeEntry, explanation, finderHref, folderTarget, formatPercent, formatSize, freeNode,
  freeShownByDefault, isFolder, listColors, NO_SHARE, pageQuery, pageTitle, ringSegments,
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
const explain = document.getElementById('explain');
const freeToggle = document.getElementById('show-free');
const here = document.getElementById('here'); // Knöpfe zum Ordner in der Mitte
const chosen = document.getElementById('chosen'); // Knöpfe zum angeklickten Abschnitt

let view = null; // die angezeigte Antwort
let request = 0; // nur die Antwort auf die neueste Anfrage zählt
let pointer = 'mouse';
let selected = null; // zuletzt angetippter Abschnitt
let freeChoice = null; // Stellung des Schalters, sobald man ihn benutzt hat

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

// copyText legt den Text in die Zwischenablage. navigator.clipboard gibt es nur
// bei https; die App läuft im Heimnetz ohne, deshalb der zweite Weg.
async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const focused = document.activeElement;
    const field = element('textarea', { class: 'offscreen', readonly: '' });
    field.value = text;
    document.body.append(field);
    field.select();
    const copied = document.execCommand('copy');
    field.remove();
    focused?.focus({ preventScroll: true });
    return copied;
  }
}

function copyButton(path) {
  const button = element('button', { type: 'button', class: 'small', title: path }, 'Pfad kopieren');
  button.addEventListener('click', async () => {
    const copied = await copyText(path);
    // Klappt beides nicht, steht der Pfad zum Markieren da.
    button.textContent = copied ? 'Kopiert' : path;
    if (copied) setTimeout(() => { button.textContent = 'Pfad kopieren'; }, 2000);
  });
  return button;
}

// folderButtons sind „Im Finder öffnen“ und „Pfad kopieren“ zu einem Ordner,
// soweit die Einstellungen etwas dazu nennen.
function folderButtons(folder) {
  const buttons = [];
  const href = finderHref(folder);
  if (href) buttons.push(element('a', { href, class: 'button small' }, 'Im Finder öffnen'));
  if (folder.serverpfad) buttons.push(copyButton(folder.serverpfad));
  return buttons;
}

// showActions füllt die Knopfzeile; ohne Ordner verschwindet sie.
function showActions(box, target) {
  box.hidden = !target;
  if (!target) {
    box.replaceChildren();
    return;
  }
  const buttons = folderButtons(target.folder);
  if (!finderHref(target.folder)) buttons.push(element('span', { class: 'note' }, NO_SHARE));
  box.replaceChildren(element('span', { class: 'actions-label' }, `${target.label}:`), ...buttons);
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
    draw();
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

// Der freie Platz, falls er gerade gezeigt wird; die Anteile beziehen sich
// dann auf Belegtes und Freies zusammen, wie der Ring.
const shownFree = () => (freeToggle.checked ? view.frei ?? 0 : 0);
const whole = () => view.baum.s + shownFree();
const describe = (node) => describeEntry(node, whole());

function drawRing() {
  const tree = view.baum;
  const root = shape('g', { class: 'turn' });
  const options = { base: view.farbe || 'grau', free: shownFree(), freeInfo: view.freiInfo };
  for (const segment of ringSegments(tree, options)) {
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
      showActions(chosen, folderTarget(segment.node, segment.parent));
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
  // Der freie Platz steht in der Mitte auch dann, wenn er im Ring
  // ausgeblendet ist.
  // Wird die Platte geteilt, zählt die Mitte nur die gezeigten Ordner; das
  // darf nicht „belegt“ heißen, denn auf der Platte liegt mehr.
  const hasFree = view.frei !== undefined;
  let lines = [[formatSize(tree.s)]];
  if (hasFree && view.freiInfo) lines = [...lines, ['in diesen Ordnern', 'center-small'], [`${formatSize(view.frei)} frei`]];
  else if (hasFree) lines = [[`${formatSize(tree.s)} belegt`], [`${formatSize(view.frei)} frei`]];
  const top = -6 * lines.length + 2;
  center.append(
    shape('circle', { r: CENTER - 4 }),
    shape('title', {}, canGoUp ? `${tree.n} – eine Ebene zurück` : tree.n),
    shape('text', { y: top - 4, class: 'center-name' }, name),
    ...lines.map(([text, style], i) => shape('text', { y: top + 16 + i * 18, ...(style && { class: style }) }, text)),
  );
  ring.replaceChildren(root, center);
}

// „Alle Platten“ selbst ist kein Ordner, alles darunter schon.
const showHere = () => showActions(here, view.platte === 'alle' && view.pfad === ''
  ? null : { folder: view.baum, label: `„${view.baum.n}“` });

function drawList() {
  const children = [...(view.baum.c ?? [])];
  if (shownFree() > 0) children.push(freeNode(view.frei, view.freiInfo));
  if (children.length === 0) {
    entries.replaceChildren(element('li', { class: 'empty' }, 'Dieser Ordner ist leer.'));
    return;
  }
  const colors = listColors(children, view.farbe || 'grau');
  entries.replaceChildren(...children.map((node, i) => {
    const item = element('li');
    const head = element('div', { class: 'entry-head' });
    const folder = isFolder(node);
    head.append(folder ? link(join(view.pfad, [node.k ?? node.n]), node.n) : element('span', {}, node.n));
    head.append(element('span', { class: 'entry-size' }, `${formatSize(node.s)} · ${formatPercent(node.s, whole())}`));
    const bar = shape('svg', { class: 'entry-bar', 'aria-hidden': 'true', focusable: 'false' });
    const share = whole() > 0 ? (node.s / whole()) * 100 : 0;
    bar.append(shape('rect', { class: colors[i], x: 0, y: 0, width: `${share.toFixed(3)}%`, height: '100%' }));
    item.append(head, bar);
    const buttons = folder ? folderButtons(node) : [];
    if (buttons.length > 0) {
      const row = element('div', { class: 'actions' });
      row.append(...buttons);
      item.append(row);
    }
    if (node.info) item.append(element('p', { class: 'note' }, node.info));
    return item;
  }));
}

function draw() {
  freeToggle.closest('label').hidden = view.frei === undefined;
  const byDefault = freeShownByDefault(view.baum.s, view.frei ?? 0);
  freeToggle.checked = freeChoice ?? byDefault;
  explain.textContent = explanation(view.baum, view.platte === 'alle' && view.pfad === '', shownFree() > 0,
    freeChoice === null && !byDefault);
  showActions(chosen, null);
  showHere();
  drawRing();
  drawList();
}

freeToggle.addEventListener('change', () => {
  freeChoice = freeToggle.checked;
  selected = null;
  detail.textContent = '';
  draw();
});

window.addEventListener('popstate', () => load(currentPath()));
load(currentPath());
