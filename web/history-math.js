// Der Rechenteil der Verlaufsgrafik: aus Zeitpunkten und Größen werden Orte
// im Bild. Ohne Zugriff auf die Seite, damit er sich mit Node prüfen lässt.

export const BOX = { width: 640, height: 260, left: 70, right: 12, top: 10, bottom: 24 };

// niceMax rundet die Obergrenze der Größenachse auf 1, 2, 2,5 oder 5 mal eine
// Zehnerpotenz, damit die Hilfslinien glatte Werte tragen.
export function niceMax(value) {
  if (!(value > 0)) return 1;
  const power = 10 ** Math.floor(Math.log10(value));
  return [1, 2, 2.5, 5, 10].map((step) => step * power).find((max) => max >= value);
}

// scales liefert die Umrechnung für alle Linien zusammen. Die Größenachse
// beginnt bei null, damit kleine Schwankungen nicht groß aussehen; die
// Zeitachse reicht vom ersten bis zum letzten Punkt.
export function scales(lines, box = BOX) {
  const points = lines.flatMap((line) => line.punkte);
  const first = Math.min(...points.map((p) => p.t));
  const last = Math.max(...points.map((p) => p.t));
  const max = niceMax(Math.max(...points.map((p) => p.belegt)));
  const width = box.width - box.left - box.right;
  const height = box.height - box.top - box.bottom;
  return {
    first,
    last,
    max,
    x: (t) => box.left + (last > first ? (t - first) / (last - first) : 0.5) * width,
    y: (value) => box.top + (1 - value / max) * height,
    ticks: [0, 0.25, 0.5, 0.75, 1].map((share) => share * max),
  };
}

export function polyline(points, { x, y }) {
  return points.map((p) => `${x(p.t).toFixed(1)},${y(p.belegt).toFixed(1)}`).join(' ');
}

// allTimes sind alle Zeitpunkte, an denen irgendeine Linie einen Punkt hat.
export function allTimes(lines) {
  return [...new Set(lines.flatMap((line) => line.punkte.map((p) => p.t)))].sort((a, b) => a - b);
}

export function nearest(times, t) {
  return times.reduce((best, time) => (Math.abs(time - t) < Math.abs(best - t) ? time : best), times[0]);
}

// timeAt ist die Umkehrung von x, für den Zeiger.
export function timeAt(x, { first, last }, box = BOX) {
  const share = (x - box.left) / (box.width - box.left - box.right);
  return first + Math.min(1, Math.max(0, share)) * (last - first);
}

// valuesAt nennt Datum und Werte aller Linien zu einem Zeitpunkt.
export function valuesAt(lines, t, format) {
  let date = '';
  const values = [];
  for (const line of lines) {
    const point = line.punkte.find((p) => p.t === t);
    if (!point) continue;
    date = point.datum;
    values.push(`${line.name}: ${format(point.belegt)}`);
  }
  return `${date} · ${values.join(' · ')}`;
}
