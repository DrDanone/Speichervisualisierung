package web

import (
	"slices"
	"strings"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// Dieser Teil bereitet den gespeicherten Ordnerbaum für die Ringgrafik auf.
// Er öffnet nie etwas auf der Platte und ändert den gespeicherten Stand nicht.

const (
	allDisks   = "alle" // Wert von platte= für alle Platten zusammen
	allLabel   = "Alle Platten"
	maxEntries = 300 // Einträge je Antwort, die Mitte nicht mitgezählt
	maxDepth   = 3   // Ringe nach außen

	// So viele Bytes-Anteile muss ein Eintrag haben, damit die Grafik ihn
	// zeichnet: 0,5 Grad von 360 (ring-math.js).
	minShare = 720

	moreName = "(weitere)"
	restName = "(nicht zuordenbar)"
	restInfo = "Belegt, aber für das Programm nicht lesbar oder nicht zuzuordnen."
)

// treeNode ist ein Eintrag der Antwort von GET /api/baum. Die kurzen Namen
// entsprechen dem gespeicherten Format (scan.Node).
type treeNode struct {
	Name   string `json:"n"`
	Size   int64  `json:"s"`
	Files  int64  `json:"f"`
	IsFile bool   `json:"file,omitempty"`
	Agg    bool   `json:"agg,omitempty"`
	Key    string `json:"k,omitempty"`     // Teil des Pfads, falls er nicht der Name ist
	Color  string `json:"farbe,omitempty"` // wie auf der Startseite, nur bei Platten
	Info   string `json:"info,omitempty"`  // Erklärung beim Zeigen
	// Nur an Ordnern, und nur wenn die Einstellungen etwas Passendes nennen.
	Finder     string      `json:"finder,omitempty"`     // smb://-Adresse
	ServerPath string      `json:"serverpfad,omitempty"` // Pfad auf dem Server
	Children   []*treeNode `json:"c,omitempty"`
}

// source ist ein Eintrag, aus dem ein treeNode entsteht: entweder ein Knoten
// des gespeicherten Baums oder die Wurzel „Alle Platten“.
type source struct {
	out  treeNode
	node *scan.Node
	rest int64    // „(nicht zuordenbar)“ unter diesem Eintrag, nur an der Plattenwurzel
	subs []source // nur bei „Alle Platten“
}

// unassigned ist der belegte Platz einer Platte, der in keinem Ordner steckt
// (zum Beispiel Ordner ohne Leserecht). Teilt sie sich den Platz mit einem
// anderen Eintrag, lässt er sich nicht zuordnen und entfällt bei beiden.
func unassigned(res *scan.Result, d *scan.DiskResult) int64 {
	if sharesSpace(res, d) {
		return 0
	}
	return max(d.Used-d.Tree.Size, 0)
}

// sharesSpace sagt, ob noch ein anderer Eintrag auf derselben Platte liegt.
func sharesSpace(res *scan.Result, d *scan.DiskResult) bool {
	if d.SharesSpaceWith != "" {
		return true
	}
	return slices.ContainsFunc(res.Disks, func(other *scan.DiskResult) bool { return other.SharesSpaceWith == d.Name })
}

// diskSource ist die Wurzel einer Platte mit Daten.
func diskSource(res *scan.Result, d *scan.DiskResult) source {
	rest := unassigned(res, d)
	return source{
		out:  treeNode{Name: d.Label, Size: d.Tree.Size + rest, Files: d.Tree.Files},
		node: d.Tree,
		rest: rest,
	}
}

// diskColorsInTree gibt jeder Platte mit Daten ihre Farbe von der Startseite.
// Teilt sie sich den Platz mit einer früheren, bekommt sie eine noch freie,
// sonst wären beide im Ring nicht zu trennen.
func diskColorsInTree(res *scan.Result) map[string]string {
	colors := diskColors(res)
	free := len(scan.Summarize(res).Parts)
	used := map[string]bool{}
	out := map[string]string{}
	for _, d := range res.Disks {
		if !d.HasData() {
			continue
		}
		color := colors[d.Name]
		if color == "" || used[color] {
			color = colorClass(free)
			free++
		}
		used[color] = true
		out[d.Name] = color
	}
	return out
}

// allSource ist die Wurzel „Alle Platten“. Einträge für denselben Ordner
// (SameAs) haben keine eigenen Daten und zählen so nicht doppelt.
func allSource(res *scan.Result) source {
	root := source{out: treeNode{Name: allLabel}}
	if res == nil {
		return root
	}
	colors := diskColorsInTree(res)
	for _, d := range res.Disks {
		if !d.HasData() {
			continue
		}
		s := diskSource(res, d)
		s.out.Key, s.out.Color = d.Name, colors[d.Name]
		root.out.Size += s.out.Size
		root.out.Files += s.out.Files
		root.subs = append(root.subs, s)
	}
	slices.SortStableFunc(root.subs, bySize)
	return root
}

func bySize(a, b source) int {
	switch {
	case a.out.Size > b.out.Size:
		return -1
	case a.out.Size < b.out.Size:
		return 1
	}
	return strings.Compare(a.out.Name, b.out.Name)
}

// children sind die Einträge unter s, absteigend nach Größe, ohne den Rest.
func (s source) children() []source {
	if s.node == nil {
		return s.subs
	}
	out := make([]source, 0, len(s.node.Children))
	for _, c := range s.node.Children {
		out = append(out, source{
			out:  treeNode{Name: c.Name, Size: c.Size, Files: c.Files, IsFile: c.IsFile, Agg: c.Agg},
			node: c,
		})
	}
	return out
}

// validName ist der Name, wie er beim Browser ankommt: Bytes, die kein
// gültiges UTF-8 sind, ersetzt die JSON-Ausgabe einzeln durch U+FFFD.
func validName(name string) string { return string([]rune(name)) }

// child sucht den Ordner mit diesem Pfadteil. Dateien und zusammengefasste
// Einträge sind keine Ordner und lassen sich nicht öffnen.
func (s source) child(part string) (source, bool) {
	for _, c := range s.children() {
		if c.out.IsFile || c.out.Agg {
			continue
		}
		key := c.out.Key
		if key == "" {
			key = validName(c.out.Name)
		}
		if key == part {
			return c, true
		}
	}
	return source{}, false
}

// lookup folgt dem Pfad Ebene für Ebene, nur im gespeicherten Baum. Es
// liefert den tiefsten gefundenen Eintrag, die Namen auf dem Weg dorthin
// (mit der Wurzel) und wie viele Pfadteile gefunden wurden.
func lookup(root source, parts []string) (source, []string, int) {
	current, names := root, []string{root.out.Name}
	for i, part := range parts {
		next, ok := current.child(part)
		if !ok {
			return current, names, i
		}
		current = next
		names = append(names, current.out.Name)
	}
	return current, names, len(parts)
}

// buildTree baut den Teilbaum ab root bis depth Ebenen tief mit höchstens
// limit Einträgen. Zuerst bekommt die erste Ebene ihre Einträge (sie stehen
// in der Liste), dann die weiter außen liegenden, größte zuerst. Was nicht
// passt oder außen zu klein zum Zeichnen wäre, steckt je Ordner in
// „(weitere)“, damit die Summen stimmen.
func buildTree(root source, depth, limit int) *treeNode {
	type open struct {
		out *treeNode
		src source
	}
	top := root.out
	frontier := []open{{&top, root}}
	remaining := limit
	for level := 1; level <= depth; level++ {
		budget := remaining
		if level < depth && level > 1 {
			budget = remaining * 2 / 3 // für die äußerste Ebene etwas übrig lassen
		}
		slices.SortStableFunc(frontier, func(a, b open) int { return bySize(a.src, b.src) })
		var next []open
		for i, parent := range frontier {
			children := parent.src.children()
			pinned := 0
			if parent.src.rest > 0 {
				pinned = 1
			}
			if len(children)+pinned == 0 {
				continue
			}
			// Außen lohnt sich nur, was die Grafik auch zeichnet.
			keep := len(children)
			if level > 1 {
				minSize := root.out.Size / minShare
				if parent.src.out.Size <= minSize {
					continue
				}
				if i := slices.IndexFunc(children, func(c source) bool { return c.out.Size <= minSize }); i >= 0 {
					keep = i
				}
			}
			share := (budget + len(frontier) - i - 1) / (len(frontier) - i)
			need := keep + pinned
			if keep < len(children) {
				need++ // „(weitere)“
			}
			if need > share {
				// „(weitere)“ allein wäre nur ein grauer Ring ohne Aussage.
				if share < pinned+2 {
					continue
				}
				keep = min(keep, share-pinned-1)
			}
			for _, c := range children[:keep] {
				node := c.out
				parent.out.Children = append(parent.out.Children, &node)
				next = append(next, open{&node, c})
			}
			used := keep + pinned
			if keep < len(children) {
				more := &treeNode{Name: moreName, Agg: true}
				for _, c := range children[keep:] {
					more.Size += c.out.Size
					more.Files += c.out.Files
				}
				parent.out.Children = append(parent.out.Children, more)
				used++
			}
			if pinned == 1 {
				parent.out.Children = append(parent.out.Children,
					&treeNode{Name: restName, Size: parent.src.rest, Agg: true, Info: restInfo})
			}
			slices.SortStableFunc(parent.out.Children, func(a, b *treeNode) int {
				return bySize(source{out: *a}, source{out: *b})
			})
			budget -= used
			remaining -= used
		}
		frontier = next
	}
	return &top
}
