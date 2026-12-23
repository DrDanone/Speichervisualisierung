package scan

import (
	"math/rand/v2"
	"path"
	"slices"
	"strconv"
	"testing"
	"time"
)

func dirNode(name string, size int64, children ...*Node) *Node {
	return &Node{Name: name, Size: size, Files: 1, Children: children}
}

func paths(entries []FolderEntry) []string {
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Path)
	}
	return out
}

func TestGroessteOrdner(t *testing.T) {
	ten := &Node{Name: "Platte", Size: 1000}
	for i := range 10 {
		ten.Children = append(ten.Children, dirNode(strconv.Itoa(i), 100))
	}
	tests := []struct {
		name string
		tree *Node
		n    int
		want []string
	}{
		{"einfacher Baum, größte zuerst", dirNode("Platte", 30, dirNode("b", 10), dirNode("a", 20)), 100,
			[]string{"a", "b"}},
		{"Elternordner fehlt, wenn ein Unterordner über der Hälfte liegt",
			dirNode("Platte", 100, dirNode("Filme", 80, dirNode("2024", 60))), 100, []string{"Filme/2024"}},
		{"genau die Hälfte reicht nicht zum Weglassen",
			dirNode("Platte", 100, dirNode("Filme", 80, dirNode("2024", 40))), 100, []string{"Filme", "Filme/2024"}},
		{"Dateien und zusammengefasste Einträge sind keine Unterordner",
			dirNode("Platte", 100, dirNode("Filme", 80,
				&Node{Name: "a.mkv", Size: 70, IsFile: true},
				&Node{Name: SmallDirsName, Size: 70, Agg: true})), 100, []string{"Filme"}},
		{"Anzahl begrenzt", dirNode("Platte", 60, dirNode("c", 10), dirNode("b", 20), dirNode("a", 30)), 2,
			[]string{"a", "b"}},
		{"zehn gleich große Ordner: die Wurzel erscheint nicht", ten, 100,
			[]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}},
		{"leerer Baum", &Node{Name: "Platte"}, 100, []string{}},
		{"kein Baum", nil, 100, []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := paths(LargestFolders(tc.tree, tc.n)); !slices.Equal(got, tc.want) {
				t.Errorf("bekommen %v, erwartet %v", got, tc.want)
			}
		})
	}
}

func TestGroessteDateienZusammenfuehren(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	disk := func(name string, files ...FileEntry) *DiskResult {
		return &DiskResult{Name: name, Tree: &Node{}, TopFiles: files}
	}
	disks := []*DiskResult{
		disk("a", FileEntry{Path: "gross", Size: 90, ModTime: when}, FileEntry{Path: "klein", Size: 10}),
		disk("b", FileEntry{Path: "mittel", Size: 50}, FileEntry{Path: "winzig", Size: 1}),
		{Name: "doppelt", SameAs: "a"},
	}
	got := []string{}
	for _, f := range LargestFiles(disks, 3) {
		got = append(got, f.Disk+":"+f.Path)
	}
	if want := []string{"a:gross", "b:mittel", "a:klein"}; !slices.Equal(got, want) {
		t.Errorf("bekommen %v, erwartet %v", got, want)
	}
}

// Das Überspringen zu kleiner Äste darf nichts am Ergebnis ändern.
func TestGroessteOrdnerWieOhneAbkuerzung(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var build func(name string, depth int) *Node
	build = func(name string, depth int) *Node {
		node := dirNode(name, int64(r.IntN(4)))
		if depth < 4 {
			for i := range r.IntN(5) {
				child := build(strconv.Itoa(i), depth+1)
				node.Size += child.Size
				node.Children = append(node.Children, child)
			}
		}
		return node
	}
	for range 300 {
		tree := build("Platte", 0)
		all := LargestFolders(tree, 10_000) // groß genug, um nie abzukürzen
		n := 1 + r.IntN(8)
		if got, want := LargestFolders(tree, n), all[:min(n, len(all))]; !slices.Equal(got, want) {
			t.Fatalf("n=%d: bekommen %v, erwartet %v", n, got, want)
		}
	}
}

func TestGroessteOrdnerZusammenfuehren(t *testing.T) {
	disk := func(name string, folders ...*Node) *DiskResult {
		return &DiskResult{Name: name, Tree: dirNode(name, 1000, folders...)}
	}
	disks := []*DiskResult{
		disk("a", dirNode("gross", 90), dirNode("klein", 10)),
		disk("b", dirNode("mittel", 50)),
		{Name: "doppelt", SameAs: "a"},
	}
	got := []string{}
	for _, f := range MergeFolders(disks, 2) {
		got = append(got, path.Join(f.Disk, f.Path))
	}
	if want := []string{"a/gross", "b/mittel"}; !slices.Equal(got, want) {
		t.Errorf("bekommen %v, erwartet %v", got, want)
	}
}
