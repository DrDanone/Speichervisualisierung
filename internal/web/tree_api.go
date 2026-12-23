package web

import (
	"encoding/json"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/drdanone/speichervisualisierung/internal/finder"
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
	Color string    `json:"farbe"` // Farbe der Platte, für ihre Dateien
	// Freier Platz; nur beim Blick auf eine ganze Platte oder alle Platten.
	Free     *int64 `json:"frei,omitempty"`
	FreeInfo string `json:"freiInfo,omitempty"`
}

// sharedFreeInfo erklärt den freien Platz einer Platte, von der nur einzelne
// Ordner gezeigt werden: Belegtes daneben erscheint nicht.
const (
	sharedFreeInfo = "Frei auf der ganzen Platte. Sie wird von mehreren Einträgen genutzt; was außerhalb dieses Eintrags liegt, ist hier nicht gezeichnet."
	// allSharedFreeInfo ist dasselbe für „Alle Platten“.
	allSharedFreeInfo = "Frei auf den ganzen Platten. Mehrere Einträge liegen auf derselben Platte; was dort außerhalb der gezeigten Ordner liegt, ist hier nicht gezeichnet."
)

type treeError struct {
	Message string `json:"fehler"`
	// Bei unbekanntem Pfad: der tiefste vorhandene Teil davon.
	Existing *string `json:"vorhanden,omitempty"`
}

func (s *server) handleTree(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	disk, folderPath := query.Get("platte"), query.Get("pfad")

	depth := maxDepth
	if v := query.Get("tiefe"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxDepth {
			s.writeJSON(w, http.StatusBadRequest, treeError{Message: "tiefe muss eine Zahl von 1 bis 3 sein."})
			return
		}
		depth = n
	}
	if len(folderPath) > maxPathLength {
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
	if folderPath != "" {
		parts = strings.Split(folderPath, "/")
	}
	current, names, found := lookup(root, parts)
	if found < len(parts) {
		existing := strings.Join(parts[:found], "/")
		s.writeJSON(w, http.StatusNotFound, treeError{Message: "Diesen Ordner gibt es im gespeicherten Stand nicht.", Existing: &existing})
		return
	}
	out := treeJSON{
		Disk: disk, Path: folderPath, Names: names, Notes: notes,
		Tree: buildTree(current, depth, maxEntries),
	}
	// Bei „Alle Platten“ ist der erste Pfadteil die Platte.
	name, inDisk := disk, parts
	if disk == allDisks {
		name, inDisk = "", nil
		if len(parts) > 0 {
			name, inDisk = parts[0], parts[1:]
		}
	}
	s.addFolderLinks(out.Tree, name, names[len(names)-len(inDisk):])
	switch d := res.Disk(name); {
	case d == nil:
		sum := scan.Summarize(res)
		out.Free = &sum.Free // jede Platte zählt darin nur einmal
		if slices.ContainsFunc(res.Disks, func(d *scan.DiskResult) bool { return d.HasData() && d.SharesSpaceWith != "" }) {
			out.FreeInfo = allSharedFreeInfo
		}
	default:
		out.Color = diskColorsInTree(res)[d.Name]
		if len(inDisk) == 0 {
			out.Free = &d.Free
			if sharesSpace(res, d) {
				out.FreeInfo = sharedFreeInfo
			}
		}
	}
	s.writeJSON(w, http.StatusOK, out)
}

// addFolderLinks trägt an jedem Ordner der Antwort die Adresse für den Finder
// und den Pfad auf dem Server ein. below sind die Namen unter der Plattenwurzel,
// so wie sie auf der Platte heißen (nicht die aus der Anfrage). disk ist leer,
// wenn „Alle Platten“ selbst gezeigt wird; das ist kein Ordner.
func (s *server) addFolderLinks(tree *treeNode, disk string, below []string) {
	if disk != "" {
		if dir := s.diskPath(disk); dir != "" {
			s.linkFolder(tree, path.Join(append([]string{dir}, below...)...))
		}
		return
	}
	for _, child := range tree.Children {
		if dir := s.diskPath(child.Key); dir != "" {
			s.linkFolder(child, dir)
		}
	}
}

// diskPath ist der Pfad der Platte im Container, leer wenn unbekannt.
func (s *server) diskPath(name string) string {
	for _, d := range s.opts.Disks {
		if d.Name == name {
			return d.Path
		}
	}
	return ""
}

func (s *server) linkFolder(node *treeNode, dir string) {
	node.Finder, _ = finder.URL(dir, s.opts.Shares)
	node.ServerPath, _ = finder.ServerPath(dir, s.opts.ServerPaths)
	for _, child := range node.Children {
		if !child.IsFile && !child.Agg {
			s.linkFolder(child, dir+"/"+child.Name)
		}
	}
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
