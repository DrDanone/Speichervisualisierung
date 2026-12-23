// Der Rechenteil der Listen: filtern, sortieren und die Seitenadresse.
// Ohne Zugriff auf die Seite, damit er sich mit Node prüfen lässt.

export const KINDS = {
  dateien: {
    columns: ['Name', 'Ordner', 'Platte', 'Größe', 'Zuletzt geändert'],
    orders: [['groesse', 'Größe'], ['geaendert', 'Zuletzt geändert']],
    explain: 'Die 100 größten Dateien. Sortieren und Suchen gelten für diese 100.',
  },
  ordner: {
    columns: ['Name', 'Liegt in', 'Platte', 'Größe', 'Dateien'],
    orders: [['groesse', 'Größe'], ['dateien', 'Anzahl Dateien']],
    explain: 'Die 100 größten Ordner. Ein Ordner fehlt, wenn mehr als die Hälfte von ihm in einem einzigen ' +
      'Unterordner steckt; dann steht der Unterordner da. Ein Ordner und seine Unterordner können beide ' +
      'vorkommen, die Größen also nicht zusammenzählen. Sortieren und Suchen gelten für diese 100.',
  },
};

// readQuery liest Art und Platte aus der Seitenadresse.
export function readQuery(search) {
  const query = new URLSearchParams(search);
  return {
    art: query.get('art') === 'ordner' ? 'ordner' : 'dateien',
    platte: query.get('platte') || 'alle',
  };
}

export const writeQuery = ({ art, platte }) => `?${new URLSearchParams({ art, platte })}`;

// visibleEntries filtert nach dem Namen (Groß und klein egal) und sortiert
// absteigend; bei Gleichstand bleibt die Reihenfolge nach Größe.
export function visibleEntries(entries, filter, order) {
  const needle = filter.trim().toLocaleLowerCase('de').normalize();
  return entries
    .filter((e) => e.name.toLocaleLowerCase('de').normalize().includes(needle))
    .sort((a, b) => (b[order] ?? 0) - (a[order] ?? 0));
}

// graphHref ist die Adresse der Ringgrafik mit dem geöffneten Ordner.
export function graphHref(entry) {
  const base = `/platte/${encodeURIComponent(entry.platte)}`;
  return entry.pfad === '' ? base : `${base}?pfad=${encodeURIComponent(entry.pfad)}`;
}
