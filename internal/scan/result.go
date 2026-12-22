// Package scan liest Festplatten ein: Es zählt, wie viel Platz jeder Ordner
// belegt, und merkt sich die größten Dateien. Es liest nur und ändert nichts.
package scan

import "time"

// FormatVersion ist die Fassung des gespeicherten Datenformats. Ändert sich
// das Format so, dass ältere Programme es falsch lesen würden, wird sie
// erhöht (CONTRIBUTING.md, Abschnitt 3: Warnung im Pull Request).
const FormatVersion = 1

// Namen der zusammengefassten Einträge im Ordnerbaum.
const (
	SmallFilesName = "(kleinere Dateien)"
	SmallDirsName  = "(kleinere Ordner)"
)

// ErrorUnreachable steht in DiskResult.Error, wenn die Platte vermutlich
// nicht eingehängt ist.
const ErrorUnreachable = "Platte nicht erreichbar"

// ErrorSwapped steht in DiskResult.Error, wenn die Platte eine andere
// Gesamtgröße hat als beim letzten fertigen Stand.
const ErrorSwapped = "Platte nicht erreichbar oder getauscht (andere Größe als beim letzten Mal); bleibt die Größe beim nächsten Einlesen gleich, wird sie übernommen"

// ErrorReadErrors steht in DiskResult.Error, wenn die Platte beim Einlesen
// mit Lesefehlern geantwortet hat (Gerät antwortet nicht, Lesefehler).
const ErrorReadErrors = "Die Platte hatte beim Einlesen Lesefehler (vielleicht kurz ausgefallen oder defekt); die Platte sollte geprüft werden"

// Node ist ein Ordner oder eine Datei im Ordnerbaum. Die kurzen JSON-Namen
// halten die gespeicherte Datei bei Millionen Einträgen klein.
type Node struct {
	Name     string  `json:"n"`              // Name des Ordners oder der Datei
	Size     int64   `json:"s"`              // belegter Platz in Bytes, inklusive Unterordner
	Files    int64   `json:"f"`              // Anzahl Dateien darunter
	IsFile   bool    `json:"file,omitempty"` // Datei statt Ordner
	Agg      bool    `json:"agg,omitempty"`  // zusammengefasster Eintrag, kein echter Pfad
	Children []*Node `json:"c,omitempty"`    // absteigend nach Size sortiert
}

// FileEntry ist eine der größten Dateien einer Platte.
type FileEntry struct {
	Path    string    `json:"path"` // relativ zur Plattenwurzel, mit / getrennt
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
}

// DiskResult ist das Ergebnis für eine Platte.
type DiskResult struct {
	Name  string `json:"name"`  // aus den Einstellungen
	Label string `json:"label"` // Anzeigename
	Path  string `json:"path"`  // Pfad im Container

	// Füllstand wie df: Free ist der wirklich nutzbare Platz (avail),
	// Reserved der für den Administrator zurückgehaltene.
	Total    int64 `json:"total"`
	Free     int64 `json:"free"`
	Used     int64 `json:"used"`
	Reserved int64 `json:"reserved"`

	// ApparentSize ist die Summe der scheinbaren Dateigrößen; sie weicht vom
	// belegten Platz ab, etwa bei Dateien mit Lücken.
	ApparentSize int64 `json:"apparentSize"`

	Tree     *Node       `json:"tree,omitempty"` // Wurzel = Platte; fehlt, wenn die Platte nicht gelesen wurde
	TopFiles []FileEntry `json:"topFiles,omitempty"`

	Unreadable       int64    `json:"unreadable"`
	UnreadableSample []string `json:"unreadableSample,omitempty"`
	ReadErrors       int64    `json:"readErrors"`
	ReadErrorSample  []string `json:"readErrorSample,omitempty"`
	Skipped          []string `json:"skipped,omitempty"` // die ersten übersprungenen Ordner
	SkippedCount     int64    `json:"skippedCount"`      // Ordner auf einer anderen Platte oder doppelt eingebunden

	SameAs          string `json:"sameAs,omitempty"`          // derselbe Ordner wie diese Platte, nicht erneut gelesen
	SharesSpaceWith string `json:"sharesSpaceWith,omitempty"` // gleiches Dateisystem, anderer Ordner
	Error           string `json:"error,omitempty"`           // zum Beispiel ErrorUnreachable

	// Gesamtgröße, die beim letzten Einlesen gesehen, aber nicht übernommen
	// wurde (ErrorSwapped). Sieht das nächste Einlesen dieselbe Größe, gilt sie.
	SeenTotal int64 `json:"seenTotal,omitempty"`

	// Cause ist die Meldung des Systems zum ersten Fehler dieses Einlesens.
	// Sie ist englisch und steht nur im Protokoll, nie auf der Seite.
	Cause string `json:"-"`

	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
}

// Unreachable sagt, ob die Platte beim letzten Einlesen nicht erreichbar war
// (nicht eingehängt, getauscht oder gar nicht zu öffnen).
func (d *DiskResult) Unreachable() bool {
	switch d.Error {
	case ErrorUnreachable, ErrorSwapped, errorNotReadable:
		return true
	}
	return false
}

// Result ist ein vollständiges Einlesen aller Platten.
type Result struct {
	Format   int           `json:"format"`
	Disks    []*DiskResult `json:"disks"`
	Started  time.Time     `json:"started"`
	Finished time.Time     `json:"finished"`
}

// Disk liefert das Ergebnis der Platte mit diesem Namen oder nil.
func (r *Result) Disk(name string) *DiskResult {
	if r == nil {
		return nil
	}
	for _, d := range r.Disks {
		if d.Name == name {
			return d
		}
	}
	return nil
}

// HasData sagt, ob es für die Platte einen fertig gelesenen Ordnerbaum
// gibt. Ist sie diesmal nicht erreichbar, kann das ein älterer Stand sein
// (Error ist dann gesetzt, Finished nennt seinen Zeitpunkt).
func (d *DiskResult) HasData() bool {
	return d != nil && d.SameAs == "" && d.Tree != nil
}
