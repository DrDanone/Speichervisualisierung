// Der Rechenteil der Ringgrafik: aus Größen werden Winkel, Farben und Texte.
// Ohne Zugriff auf die Seite, damit er sich mit Node prüfen lässt.

export const MIN_DEGREES = 0.5; // kleinere Abschnitte werden nicht einzeln gezeichnet
export const LEVELS = 3;
export const COLOR_COUNT = 8; // Farbklassen farbe0 bis farbe7 in style.css

export const FREE_NAME = 'Frei';

export const isFolder = (node) => !node.file && !node.agg && !node.free;

// Ist weniger als dieser Anteil belegt, wäre neben dem freien Platz vom
// Inhalt kaum etwas zu sehen.
const MIN_USED_SHARE = 0.05;

export function freeShownByDefault(used, free) {
  return !(free > 0) || used / (used + free) >= MIN_USED_SHARE;
}

// Farben der Ordner nebeneinander, der Reihe nach. Die Farbe der Platte
// bleibt ihren Dateien direkt daneben vorbehalten.
function folderColors(base) {
  const names = Array.from({ length: COLOR_COUNT }, (_, i) => `farbe${i}`).filter((name) => name !== base);
  let next = 0;
  return () => names[next++ % names.length];
}

// Ordner tragen die kräftige Farbe, ihre Dateien und Zusammengefasstes einen
// hellen Ton davon (Klasse „datei“). „(nicht zuordenbar)“ (mit Erklärung)
// bleibt grau.
function colorOf(node, own, inherited) {
  if (isFolder(node)) return own;
  return node.info ? 'grau' : `${inherited} datei`;
}

// freeNode ist der freie Platz als Eintrag von Ring und Liste.
export function freeNode(bytes, info) {
  return { n: FREE_NAME, s: bytes, f: 0, free: true, info };
}

// ringSegments verteilt den Teilbaum auf die Ringe. Winkel stehen in Grad ab
// 12 Uhr im Uhrzeigersinn, ihre Breite ist proportional zur Größe. Zu kleine
// Geschwister werden zu einem Abschnitt zusammen gezeichnet, wenn sie
// zusammen groß genug sind. base ist die Farbe der Platte, free der freie
// Platz (nur innen gezeichnet, nach dem Belegten).
export function ringSegments(tree, { base = 'grau', free = 0, freeInfo } = {}) {
  const segments = [];
  const total = tree.s + free;
  if (!(total > 0)) return segments;
  const perByte = 360 / total;
  const nextColor = folderColors(base);

  const walk = (node, start, level, parentColor, path) => {
    let angle = start;
    const small = { count: 0, size: 0, files: 0 };
    for (const child of node.c ?? []) {
      const sweep = child.s * perByte;
      const folder = isFolder(child);
      let own = parentColor;
      if (folder && level === 1) own = child.farbe ?? nextColor();
      const color = colorOf(child, own, parentColor);
      if (sweep < MIN_DEGREES) {
        small.count++;
        small.size += child.s;
        small.files += child.f;
        continue;
      }
      const childPath = [...path, child.k ?? child.n];
      segments.push({ node: child, parent: node, level, start: angle, end: angle + sweep, color, folder, path: childPath });
      if (level < LEVELS) walk(child, angle, level + 1, own, childPath);
      angle += sweep;
    }
    const sweep = small.size * perByte;
    if (sweep >= MIN_DEGREES) {
      const name = small.count === 1 ? '1 kleiner Eintrag' : `${formatCount(small.count)} kleine Einträge`;
      segments.push({
        node: { n: name, s: small.size, f: small.files, agg: true },
        level, start: angle, end: angle + sweep, color: `${parentColor} datei`, folder: false, path: null,
      });
    }
  };
  walk(tree, 0, 1, base, []);
  if (free * perByte >= MIN_DEGREES) {
    segments.push({
      node: freeNode(free, freeInfo), level: 1, start: tree.s * perByte, end: 360,
      color: 'frei', folder: false, path: null,
    });
  }
  return segments;
}

// listColors gibt den Einträgen der Liste dieselben Farben wie dem inneren Ring.
export function listColors(children, base = 'grau') {
  const nextColor = folderColors(base);
  return children.map((c) => {
    if (c.free) return 'frei';
    const own = isFolder(c) ? c.farbe ?? nextColor() : base;
    return colorOf(c, own, base);
  });
}

// folderTarget sagt, welchen Ordner die Knöpfe zu einem Abschnitt meinen: bei
// einem Ordner ihn selbst, bei einer Datei den, in dem sie liegt. Freier Platz
// und Zusammengefasstes sind kein Ordner.
export function folderTarget(node, parent) {
  if (isFolder(node)) return { folder: node, label: `„${node.n}“` };
  if (node.file && !node.agg && parent) return { folder: parent, label: `Ordner von „${node.n}“` };
  return null;
}

export const NO_SHARE = 'Für diesen Ordner gibt es keine Netzwerkfreigabe.';

// finderHref lässt nur smb://-Adressen zum Link werden.
export const finderHref = (folder) => (folder.finder?.startsWith('smb://') ? folder.finder : null);

// explanation sagt neben dem Ring, was die Ringe und Farben bedeuten.
export function explanation(tree, allDisks, showsFree, autoHidden = false) {
  const rings = allDisks
    ? 'Innen stehen die Platten, weiter außen ihre Ordner und was darin liegt.'
    : 'Innen steht, was direkt hier liegt, weiter außen, was in diesen Ordnern steckt.';
  const sentences = [rings, 'Kräftige Farbe: Ordner. Helle Farbe: Dateien.'];
  if ((tree.c ?? []).some((c) => c.info || (c.c ?? []).some((d) => d.info))) {
    sentences.push('Grau: belegt, aber nicht zuzuordnen.');
  }
  if (showsFree) sentences.push('Gestrichelt: freier Platz.');
  if (autoHidden) sentences.push('Der freie Platz ist viel größer als die gezeigten Ordner und deshalb ausgeblendet.');
  return sentences.join(' ');
}

function point(radius, degrees) {
  const rad = (degrees * Math.PI) / 180;
  const fixed = (v) => Number(v.toFixed(3));
  return `${fixed(radius * Math.sin(rad))} ${fixed(-radius * Math.cos(rad))}`;
}

// arcPath ist der SVG-Pfad eines Ringabschnitts um den Nullpunkt.
export function arcPath(inner, outer, start, end) {
  // Ein voller Kreis hat denselben Anfang und Endpunkt; SVG zeichnete dann
  // nichts. Deshalb in zwei Hälften.
  if (end - start >= 359.999) {
    return arcPath(inner, outer, start, start + 180) + arcPath(inner, outer, start + 180, start + 359.998);
  }
  const large = end - start > 180 ? 1 : 0;
  return `M ${point(outer, start)} A ${outer} ${outer} 0 ${large} 1 ${point(outer, end)} ` +
    `L ${point(inner, end)} A ${inner} ${inner} 0 ${large} 0 ${point(inner, start)} Z`;
}

const comma = (value) => value.toFixed(1).replace('.', ',');

// formatSize schreibt wie das Programm auf dem Server (1 TB = 1000⁴ Bytes).
export function formatSize(bytes) {
  if (bytes < 1000) return `${bytes} Bytes`;
  const units = ['kB', 'MB', 'GB', 'TB', 'PB'];
  let value = bytes;
  for (let i = 0; ; i++) {
    value /= 1000;
    if (Math.round(value * 10) / 10 < 1000 || i === units.length - 1) return `${comma(value)} ${units[i]}`;
  }
}

export function formatPercent(part, whole) {
  if (!(whole > 0)) return '0,0 %';
  const percent = (part / whole) * 100;
  if (part > 0 && percent < 0.1) return 'unter 0,1 %';
  return `${comma(percent)} %`;
}

export function formatCount(n) {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

export function formatFiles(n) {
  return n === 1 ? '1 Datei' : `${formatCount(n)} Dateien`;
}

// describeEntry ist der Text beim Zeigen oder Antippen; total ist die Größe
// des Ordners in der Mitte.
export function describeEntry(node, total) {
  const facts = [node.n, formatSize(node.s), formatPercent(node.s, total)];
  if (node.f > 0 && !node.free && (!node.file || node.agg)) facts.push(formatFiles(node.f));
  return facts.join(' · ') + (node.info ? ` – ${node.info}` : '');
}

// pageTitle nennt den offenen Ordner und seine Platte, damit Lesezeichen
// sich unterscheiden.
export function pageTitle(names) {
  const open = names.length > 1 ? [names[names.length - 1]] : [];
  return [...open, names[0], 'Speicher'].join(' – ');
}

// pageQuery ist der Teil der Seitenadresse, der den Ordner nennt.
export function pageQuery(path) {
  return path === '' ? '' : `?pfad=${encodeURIComponent(path)}`;
}
