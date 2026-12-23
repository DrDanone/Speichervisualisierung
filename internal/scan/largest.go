package scan

import (
	"cmp"
	"path"
	"slices"
)

// FolderEntry ist ein Eintrag der Liste „Größte Ordner“ einer Platte.
type FolderEntry struct {
	Disk  string // Name der Platte; leer, solange nur ein Baum ausgewertet ist
	Path  string // relativ zur Plattenwurzel, mit / getrennt
	Size  int64
	Files int64
}

// DiskFile ist eine der größten Dateien mit ihrer Platte.
type DiskFile struct {
	Disk string
	FileEntry
}

// LargestFolders liefert die n größten Ordner unter tree. Ein Ordner zählt
// nur, wenn keiner seiner Unterordner mehr als die Hälfte seiner Größe
// ausmacht; sonst stünden vor allem Ordner oben, in denen nichts zu finden
// ist außer dem nächsten Ordner. Die Wurzel (die Platte selbst) und
// zusammengefasste Einträge zählen nie.
func LargestFolders(tree *Node, n int) []FolderEntry {
	if tree == nil {
		return nil
	}
	if n <= 0 {
		return nil
	}
	order := func(a, b FolderEntry) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Path, b.Path))
	}
	var found []FolderEntry // die bisher größten, höchstens n, sortiert
	var walk func(node *Node, at string)
	walk = func(node *Node, at string) {
		// Kein Unterordner ist größer als sein Ordner: Ist schon dieser zu
		// klein für die Liste, kann darunter nichts mehr hineinkommen. Ohne
		// das dauert es bei Millionen Ordnern Sekunden.
		if len(found) == n && node.Size < found[n-1].Size {
			return
		}
		dominated := false
		for _, c := range node.Children {
			if c.IsFile || c.Agg {
				continue
			}
			dominated = dominated || c.Size > node.Size/2
			walk(c, path.Join(at, c.Name))
		}
		if at == "" || dominated {
			return
		}
		entry := FolderEntry{Path: at, Size: node.Size, Files: node.Files}
		i, _ := slices.BinarySearchFunc(found, entry, order)
		found = slices.Insert(found, i, entry)
		found = found[:min(len(found), n)]
	}
	walk(tree, "")
	return found
}

// MergeFolders führt die Ordnerlisten mehrerer Platten zusammen.
func MergeFolders(disks []*DiskResult, n int) []FolderEntry {
	var all []FolderEntry
	for _, d := range disks {
		if !d.HasData() {
			continue
		}
		for _, f := range LargestFolders(d.Tree, n) {
			f.Disk = d.Name
			all = append(all, f)
		}
	}
	return largest(all, n, func(a, b FolderEntry) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Disk, b.Disk), cmp.Compare(a.Path, b.Path))
	})
}

// LargestFiles führt die größten Dateien mehrerer Platten zusammen. Einträge
// ohne eigene Daten (SameAs) zählen nicht, sonst stünde jede Datei doppelt da.
func LargestFiles(disks []*DiskResult, n int) []DiskFile {
	var all []DiskFile
	for _, d := range disks {
		if !d.HasData() {
			continue
		}
		for _, f := range d.TopFiles {
			all = append(all, DiskFile{Disk: d.Name, FileEntry: f})
		}
	}
	return largest(all, n, func(a, b DiskFile) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Disk, b.Disk), cmp.Compare(a.Path, b.Path))
	})
}

func largest[T any](entries []T, n int, order func(a, b T) int) []T {
	slices.SortFunc(entries, order)
	return entries[:min(len(entries), max(n, 0))]
}
