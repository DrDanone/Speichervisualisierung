package scan

import (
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
