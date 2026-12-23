// Der Rechenteil der Listen: filtern, sortieren und die Seitenadresse.
// Ohne Zugriff auf die Seite, damit er sich mit Node prüfen lässt.

const TRASH = '„.trash“ ist der Papierkorb von ZimaOS; dort lässt sich oft schnell Platz gewinnen.';

export const KINDS = {
  dateien: {
    columns: ['Name', 'Ordner', 'Platte', 'Größe', 'Zuletzt geändert'],
    orders: [['groesse', 'Größe'], ['neu', 'Neueste zuerst'], ['alt', 'Älteste zuerst']],
    explain: 'Die 100 größten Dateien. Sortieren und Suchen gelten für diese 100. ' +
      '„Im Finder öffnen“ und „In der Grafik zeigen“ öffnen den Ordner, in dem die Datei liegt. ' + TRASH,
  },
  ordner: {
    columns: ['Name', 'Liegt in', 'Platte', 'Größe', 'Dateien'],
    orders: [['groesse', 'Größe'], ['dateien', 'Anzahl Dateien']],
    explain: 'Die 100 größten Ordner. Ein Ordner fehlt, wenn mehr als die Hälfte von ihm in einem einzigen ' +
      'Unterordner steckt; dann steht der Unterordner da. Ein Ordner und seine Unterordner können beide ' +
      'vorkommen, die Größen also nicht zusammenzählen. Sortieren und Suchen gelten für diese 100. ' + TRASH,
  },
};

// readQuery liest Art, Platte, Sortierung und Suche aus der Seitenadresse,
// damit „Zurück“ dieselbe Liste zeigt.
export function readQuery(search) {
  const query = new URLSearchParams(search);
  const art = query.get('art') === 'ordner' ? 'ordner' : 'dateien';
  const sortierung = query.get('sortierung');
  return {
    art,
    platte: query.get('platte') || 'alle',
    sortierung: KINDS[art].orders.some(([value]) => value === sortierung) ? sortierung : 'groesse',
    suche: query.get('suche') ?? '',
  };
}

export function writeQuery({ art, platte, sortierung = 'groesse', suche = '' }) {
  const query = new URLSearchParams({ art, platte });
  if (sortierung !== 'groesse') query.set('sortierung', sortierung);
  if (suche !== '') query.set('suche', suche);
  return `?${query}`;
}

// Einträge ohne Datum stehen beim Sortieren nach Datum immer am Ende.
const ORDERS = {
  groesse: (a, b) => b.groesse - a.groesse,
  dateien: (a, b) => (b.dateien ?? 0) - (a.dateien ?? 0),
  neu: (a, b) => (b.geaendert ?? -Infinity) - (a.geaendert ?? -Infinity) || 0,
  alt: (a, b) => (a.geaendert ?? Infinity) - (b.geaendert ?? Infinity) || 0,
};

// visibleEntries filtert nach dem Namen (Groß und klein egal) und sortiert;
// bei Gleichstand bleibt die Reihenfolge nach Größe.
export function visibleEntries(entries, filter, order) {
  const fold = (text) => text.normalize().toLocaleLowerCase('de');
  const needle = fold(filter.trim());
  return entries.filter((e) => fold(e.name).includes(needle)).sort(ORDERS[order]);
}

// graphHref ist die Adresse der Ringgrafik mit dem geöffneten Ordner.
export function graphHref(entry) {
  const base = `/platte/${encodeURIComponent(entry.platte)}`;
  return entry.pfad === '' ? base : `${base}?pfad=${encodeURIComponent(entry.pfad)}`;
}
