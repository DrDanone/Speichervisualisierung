package web

import (
	"net/http"
	"path"

	"github.com/drdanone/speichervisualisierung/internal/finder"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

const (
	largestCount   = 100 // Einträge je Liste
	artFiles       = "dateien"
	artFolders     = "ordner"
	noLargestData  = "Noch keine Daten eingelesen."
	unknownDiskMsg = "Diese Platte gibt es nicht (mehr) oder sie wurde noch nicht eingelesen."
)

// largestData sind die Angaben für die Seite „Größte Dateien und Ordner“.
type largestData struct {
	Version string
	Disks   []largestDisk // nur Platten mit Daten; leer ohne Daten
}

type largestDisk struct{ Name, Label string }

// largestJSON ist die Antwort von GET /api/groesste.
type largestJSON struct {
	Kind    string         `json:"art"`
	Disk    string         `json:"platte"`
	Stand   string         `json:"stand"` // wann die Liste eingelesen wurde
	Notes   []string       `json:"hinweise,omitempty"`
	Entries []largestEntry `json:"eintraege"`
}

type largestEntry struct {
	Name      string `json:"name"`
	Folder    string `json:"ordner"` // der Ordner darüber bzw. der Datei, leer = Plattenwurzel
	Disk      string `json:"platte"`
	DiskLabel string `json:"plattenName"`
	Size      int64  `json:"groesse"`
	Files     int64  `json:"dateien,omitempty"` // nur Ordner
	// Nur Dateien: zum Sortieren und fertig geschrieben in der Zeitzone des Servers.
	Changed     int64  `json:"geaendert,omitempty"`
	ChangedText string `json:"geaendertText,omitempty"`
	// GraphPath ist der Ordner, den „In der Grafik zeigen“ öffnet.
	GraphPath  string `json:"pfad"`
	Finder     string `json:"finder,omitempty"`
	ServerPath string `json:"serverpfad,omitempty"`
}

func (s *server) current() *scan.Result {
	if s.opts.Scanner == nil {
		return nil
	}
	return s.opts.Scanner.Status().Current
}

func (s *server) handleLargestPage(w http.ResponseWriter, _ *http.Request) {
	data := largestData{Version: s.opts.Version}
	if res := s.current(); res != nil {
		for _, d := range res.Disks {
			if d.HasData() {
				data.Disks = append(data.Disks, largestDisk{Name: d.Name, Label: d.Label})
			}
		}
	}
	s.render(w, http.StatusOK, "groesste.html", data)
}

func (s *server) handleLargest(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	kind, disk := query.Get("art"), query.Get("platte")
	if kind == "" {
		kind = artFiles
	}
	if disk == "" {
		disk = allDisks
	}
	if kind != artFiles && kind != artFolders {
		s.writeJSON(w, http.StatusBadRequest, treeError{Message: "art muss dateien oder ordner sein."})
		return
	}

	res := s.current()
	var disks []*scan.DiskResult
	switch d := res.Disk(disk); {
	case disk == allDisks:
		if res != nil {
			disks = res.Disks
		}
		if len(allSource(res).subs) == 0 {
			s.writeJSON(w, http.StatusNotFound, treeError{Message: noLargestData})
			return
		}
	case d.HasData():
		disks = []*scan.DiskResult{d}
	default:
		s.writeJSON(w, http.StatusNotFound, treeError{Message: unknownDiskMsg})
		return
	}

	shown := &scan.Result{Disks: disks}
	out := largestJSON{Kind: kind, Disk: disk, Stand: formatTime(lastStand(shown)),
		Notes: append(staleNotes(shown), neverReadNotes(shown)...), Entries: []largestEntry{}}
	if kind == artFiles {
		for _, f := range scan.LargestFiles(disks, largestCount) {
			folder := parentFolder(f.Path)
			entry := s.largestEntry(res, f.Disk, path.Base(f.Path), folder, folder)
			entry.Size = f.Size
			if !f.ModTime.IsZero() {
				entry.Changed, entry.ChangedText = f.ModTime.Unix(), formatTime(f.ModTime)
			}
			out.Entries = append(out.Entries, entry)
		}
	} else {
		for _, f := range scan.MergeFolders(disks, largestCount) {
			entry := s.largestEntry(res, f.Disk, path.Base(f.Path), parentFolder(f.Path), f.Path)
			entry.Size, entry.Files = f.Size, f.Files
			out.Entries = append(out.Entries, entry)
		}
	}
	s.writeJSON(w, http.StatusOK, out)
}

// neverReadNotes nennt die Platten, die in der Liste fehlen, weil sie noch
// nie eingelesen wurden.
func neverReadNotes(res *scan.Result) []string {
	var notes []string
	for _, d := range res.Disks {
		if d.SameAs == "" && !d.HasData() {
			notes = append(notes, d.Label+" fehlt in der Liste: Die Platte wurde noch nie eingelesen.")
		}
	}
	return notes
}

// parentFolder ist der Ordner über rel; leer für die Plattenwurzel.
func parentFolder(rel string) string {
	if dir := path.Dir(rel); dir != "." {
		return dir
	}
	return ""
}

// largestEntry füllt die gemeinsamen Angaben. open ist der Ordner, den Finder
// und Grafik öffnen: bei Dateien der, in dem sie liegen.
func (s *server) largestEntry(res *scan.Result, disk, name, folder, open string) largestEntry {
	entry := largestEntry{Name: name, Folder: folder, Disk: disk, DiskLabel: labelOf(res, disk), GraphPath: open}
	if dir := s.diskPath(disk); dir != "" {
		full := path.Join(dir, open)
		entry.Finder, _ = finder.URL(full, s.opts.Shares)
		entry.ServerPath, _ = finder.ServerPath(full, s.opts.ServerPaths)
	}
	return entry
}
