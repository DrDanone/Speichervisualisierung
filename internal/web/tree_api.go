package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// maxPathLength begrenzt pfad=; echte Pfade sind weit kürzer.
const maxPathLength = 16 * 1024

// treeJSON ist die Antwort von GET /api/baum.
type treeJSON struct {
	Disk  string    `json:"platte"`
	Path  string    `json:"pfad"`  // Teile mit / getrennt, leer = Wurzel
	Names []string  `json:"namen"` // Namen von der Wurzel bis zum Ordner, für den Pfad oben
	Notes []string  `json:"hinweise,omitempty"`
	Tree  *treeNode `json:"baum"`
}

type treeError struct {
	Message string `json:"fehler"`
	// Bei unbekanntem Pfad: der tiefste vorhandene Teil davon.
	Existing *string `json:"vorhanden,omitempty"`
}

func (s *server) handleTree(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	disk, path := query.Get("platte"), query.Get("pfad")

	depth := maxDepth
	if v := query.Get("tiefe"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxDepth {
			s.writeJSON(w, http.StatusBadRequest, treeError{Message: "tiefe muss eine Zahl von 1 bis 3 sein."})
			return
		}
		depth = n
	}
	if len(path) > maxPathLength {
		s.writeJSON(w, http.StatusBadRequest, treeError{Message: "Der Pfad ist zu lang."})
		return
	}

	var res *scan.Result
	if s.opts.Scanner != nil {
		res = s.opts.Scanner.Status().Current
	}
	var root source
	var notes []string
	switch d := res.Disk(disk); {
	case disk == allDisks:
		root = allSource(res)
		notes = staleNotes(res)
		if len(root.subs) == 0 {
			s.writeJSON(w, http.StatusNotFound, treeError{Message: "Noch keine Daten eingelesen."})
			return
		}
	case d.HasData():
		root = diskSource(res, d)
	default:
		s.writeJSON(w, http.StatusNotFound, treeError{Message: "Diese Platte gibt es nicht (mehr) oder sie wurde noch nicht eingelesen."})
		return
	}

	var parts []string
	if path != "" {
		parts = strings.Split(path, "/")
	}
	current, names, found := lookup(root, parts)
	if found < len(parts) {
		existing := strings.Join(parts[:found], "/")
		s.writeJSON(w, http.StatusNotFound, treeError{Message: "Diesen Ordner gibt es im gespeicherten Stand nicht.", Existing: &existing})
		return
	}
	s.writeJSON(w, http.StatusOK, treeJSON{
		Disk: disk, Path: path, Names: names, Notes: notes,
		Tree: buildTree(current, depth, maxEntries),
	})
}

// staleNotes nennt bei „Alle Platten“ die Platten, deren Zahlen alt sind.
func staleNotes(res *scan.Result) []string {
	if res == nil {
		return nil
	}
	var notes []string
	for _, d := range res.Disks {
		if d.HasData() && d.Error != "" {
			notes = append(notes, d.Label+": Die Zahlen zeigen den Stand vom "+formatTime(d.Finished)+".")
		}
	}
	return notes
}

func (s *server) writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		s.opts.Logger.Warn("Antwort lässt sich nicht senden", "fehler", err)
	}
}
