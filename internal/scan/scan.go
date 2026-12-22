package scan

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

const (
	// DefaultMinFileSize: Kleinere Dateien eines Ordners werden zu einem
	// Eintrag zusammengefasst, damit die gespeicherte Datei klein bleibt.
	DefaultMinFileSize = 50 * 1000 * 1000
	// DefaultProgressInterval: so oft meldet das Einlesen höchstens seinen Fortschritt.
	DefaultProgressInterval = 500 * time.Millisecond

	// Ordner unterhalb dieser Tiefe, die kleiner als smallDirSize sind,
	// werden zusammengefasst. Die Wurzel hat die Tiefe 0.
	aggregateDepth = 6
	smallDirSize   = 1000 * 1000

	topFilesCount  = 100
	maxSample      = 100
	maxReadErrors  = 3    // so viele Lesefehler tief unten gelten noch als einzelner defekter Bereich
	checkEvery     = 1000 // so viele Einträge zwischen zwei Blicken auf ctx
	statBlockBytes = 512  // stat zählt belegte Blöcke immer in 512 Bytes
)

// Options steuern das Einlesen. Der Nullwert nimmt die Standards.
type Options struct {
	MinFileSize      int64                    // Standard: DefaultMinFileSize
	Progress         func(files, bytes int64) // freiwillig
	ProgressInterval time.Duration            // Standard: DefaultProgressInterval
	DiskStarted      func(label string)       // freiwillig: ScanAll beginnt mit einer Platte
	Pause            time.Duration            // Wartezeit je Ordner, nur für die Testfassung

	// readDir ersetzt in Tests os.ReadDir, um Lesefehler der Platte nachzustellen.
	readDir func(string) ([]os.DirEntry, error)
}

func (o Options) withDefaults() Options {
	if o.MinFileSize <= 0 {
		o.MinFileSize = DefaultMinFileSize
	}
	if o.ProgressInterval <= 0 {
		o.ProgressInterval = DefaultProgressInterval
	}
	if o.readDir == nil {
		o.readDir = os.ReadDir
	}
	return o
}

// fileID macht eine Datei auf dem Server eindeutig (Gerät und Inode).
type fileID struct{ dev, ino uint64 }

// Space ist der Füllstand eines Dateisystems.
type Space struct{ Total, Free, Used, Reserved int64 }

// DiskSpace liest den Füllstand wie df: Free ist der nutzbare Platz (avail).
func DiskSpace(dir string) (Space, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return Space{}, fmt.Errorf("Füllstand von %s lesen: %w", dir, err)
	}
	bs := blockSize(&st)
	return Space{
		Total:    int64(st.Blocks) * bs,
		Used:     int64(st.Blocks-st.Bfree) * bs,
		Free:     int64(st.Bavail) * bs,
		Reserved: int64(st.Bfree-st.Bavail) * bs,
	}, nil
}

// Scan liest eine Platte. Es folgt keinen symbolischen Verknüpfungen, geht
// nicht auf andere Platten über und zählt harte Verknüpfungen nur einmal.
// Nicht lesbare Einträge werden übersprungen und gezählt. Ein Fehler kommt
// nur bei Abbruch über ctx zurück; Probleme mit der Platte selbst stehen in
// DiskResult.Error.
func Scan(ctx context.Context, disk config.Disk, opts Options) (*DiskResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	opts = opts.withDefaults()
	res := &DiskResult{Name: disk.Name, Label: disk.Label, Path: disk.Path, Started: time.Now()}
	finish := func() (*DiskResult, error) {
		res.Finished = time.Now()
		return res, nil
	}

	info, err := os.Stat(disk.Path)
	if err != nil || !info.IsDir() {
		res.Error, res.Cause = rootError(err), cause(err)
		return finish()
	}
	rootStat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		res.Error = errorNotReadable
		return finish()
	}
	entries, err := opts.readDir(disk.Path)
	if err != nil {
		res.Error, res.Cause = rootError(err), cause(err)
		return finish()
	}
	// Ein leerer Ordner ist vermutlich der Einhängepunkt ohne Platte: Sonst
	// erschiene der leere Ordner der Systemplatte als Platte mit 0 Byte.
	if len(entries) == 0 {
		res.Error = ErrorUnreachable
		return finish()
	}
	space, err := DiskSpace(disk.Path)
	if err != nil {
		res.Error, res.Cause = rootError(err), cause(err)
		return finish()
	}
	res.Total, res.Free, res.Used, res.Reserved = space.Total, space.Free, space.Used, space.Reserved

	w := &walker{
		ctx:          ctx,
		opts:         opts,
		res:          res,
		rootDev:      uint64(rootStat.Dev),
		seenLinks:    map[fileID]struct{}{},
		lastProgress: time.Now(),
	}
	root, err := w.walkEntries(disk.Path, "", entries, rootStat, 0)
	if err != nil {
		return nil, err
	}
	// Hat die Platte mit Lesefehlern geantwortet, ist der Baum nicht
	// verlässlich: in einem Hauptordner (dann fehlt womöglich fast alles)
	// oder mehr als ein paar Mal. Ein einzelner defekter Bereich tief unten
	// sperrt eine sonst gesunde Platte dagegen nicht dauerhaft.
	if w.topLevelReadError || res.ReadErrors > maxReadErrors {
		sample := res.ReadErrorSample
		*res = DiskResult{Name: disk.Name, Label: disk.Label, Path: disk.Path, Started: res.Started,
			Error: ErrorReadErrors, ReadErrors: res.ReadErrors, ReadErrorSample: sample, Cause: res.Cause}
		return finish()
	}
	// Ist die Platte während des Einlesens verschwunden (ausgehängt,
	// ausgefallen, getauscht), ist der Baum nur ein halbes Ergebnis.
	if !sameDiskAsBefore(disk.Path, rootStat, space.Total) {
		*res = DiskResult{Name: disk.Name, Label: disk.Label, Path: disk.Path, Started: res.Started, Error: ErrorUnreachable}
		return finish()
	}
	root.Name = disk.Label
	res.Tree = root
	res.TopFiles = w.top.sorted()
	if opts.Progress != nil {
		opts.Progress(w.files, w.bytes)
	}
	return finish()
}

// errorNotReadable steht in DiskResult.Error, wenn der Ordner der Platte
// da ist, aber nicht gelesen werden kann.
const errorNotReadable = "Platte nicht lesbar (fehlendes Leserecht oder Fehler der Platte)"

// rootError beschreibt, warum der Ordner einer Platte nicht zu lesen ist.
// Die genaue Ursache vom System (englisch) gehört nicht auf die Seite.
func rootError(err error) string {
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return ErrorUnreachable // fehlt oder ist kein Ordner
	}
	return errorNotReadable
}

// cause ist die Meldung des Systems zu einem Fehler, für das Protokoll.
func cause(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// sameDiskAsBefore prüft nach dem Durchlauf, ob unter dem Pfad noch
// dieselbe Platte hängt: gleiches Gerät, nicht leer, gleiche Gesamtgröße.
func sameDiskAsBefore(dir string, before *syscall.Stat_t, total int64) bool {
	info, err := os.Stat(dir)
	if err != nil {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Dev != before.Dev || st.Ino != before.Ino || emptyDir(dir) {
		return false
	}
	space, err := DiskSpace(dir)
	return err == nil && !deviates(space.Total, total)
}

type walker struct {
	ctx          context.Context
	opts         Options
	res          *DiskResult
	rootDev      uint64
	seenLinks    map[fileID]struct{} // harte Verknüpfungen, die schon gezählt sind
	ancestors    []fileID            // Ordner über dem aktuellen, gegen Schleifen
	top          topFiles
	files, bytes int64
	counter      int
	// Lesefehler in der Wurzel oder einem Hauptordner (Tiefe 1).
	topLevelReadError bool
	lastProgress      time.Time
}

// walkDir liest einen Ordner. ok ist false, wenn er nicht lesbar war.
func (w *walker) walkDir(abs, rel string, st *syscall.Stat_t, depth int) (node *Node, ok bool, err error) {
	if err := w.ctx.Err(); err != nil {
		return nil, false, err
	}
	if w.opts.Pause > 0 {
		select {
		case <-w.ctx.Done():
			return nil, false, w.ctx.Err()
		case <-time.After(w.opts.Pause):
		}
	}
	entries, readErr := w.opts.readDir(abs)
	if readErr != nil {
		w.readFailed(rel, depth, readErr)
		if len(entries) == 0 {
			return nil, false, nil
		}
		// Teilweise gelesen: das Gelesene zählt trotzdem.
	}
	node, err = w.walkEntries(abs, rel, entries, st, depth)
	return node, err == nil, err
}

func (w *walker) walkEntries(abs, rel string, entries []os.DirEntry, st *syscall.Stat_t, depth int) (*Node, error) {
	w.ancestors = append(w.ancestors, fileID{uint64(st.Dev), uint64(st.Ino)})
	defer func() { w.ancestors = w.ancestors[:len(w.ancestors)-1] }()

	// Der Ordner selbst belegt auch Platz.
	ownSize := int64(st.Blocks) * statBlockBytes
	node := &Node{Name: path.Base(rel), Size: ownSize}
	w.bytes += ownSize
	smallFiles := &Node{Name: SmallFilesName, IsFile: true, Agg: true}
	smallDirs := &Node{Name: SmallDirsName, Agg: true}

	for _, entry := range entries {
		w.counter++
		if w.counter%checkEvery == 0 {
			if err := w.ctx.Err(); err != nil {
				return nil, err
			}
			// Auch in einem riesigen Ordner soll der Fortschritt weiterlaufen.
			w.progress()
		}
		childAbs := filepath.Join(abs, entry.Name())
		childRel := path.Join(rel, entry.Name())

		// Info liest die Angaben der Verknüpfung selbst, nicht ihres Ziels.
		info, err := entry.Info()
		if err != nil {
			w.readFailed(childRel, depth+1, err)
			continue
		}
		cst, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			w.unreadable(childRel)
			continue
		}
		if uint64(cst.Dev) != w.rootDev {
			w.skip(childRel)
			continue
		}

		if info.IsDir() {
			if w.isAncestor(fileID{uint64(cst.Dev), uint64(cst.Ino)}) {
				w.skip(childRel) // ein Ordner, der in sich selbst eingebunden ist
				continue
			}
			child, ok, err := w.walkDir(childAbs, childRel, cst, depth+1)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			node.Size += child.Size
			node.Files += child.Files
			if depth+1 > aggregateDepth && child.Size < smallDirSize {
				smallDirs.Size += child.Size
				smallDirs.Files += child.Files
			} else {
				node.Children = append(node.Children, child)
			}
			continue
		}

		// Dateien, symbolische Verknüpfungen und Sonderdateien: Es zählt
		// der Platz, den der Eintrag selbst belegt.
		if cst.Nlink > 1 {
			id := fileID{uint64(cst.Dev), uint64(cst.Ino)}
			if _, seen := w.seenLinks[id]; seen {
				continue
			}
			w.seenLinks[id] = struct{}{}
		}
		size := int64(cst.Blocks) * statBlockBytes
		w.files++
		w.bytes += size
		w.res.ApparentSize += info.Size()
		node.Size += size
		node.Files++
		if info.Mode().IsRegular() {
			w.top.add(FileEntry{Path: childRel, Size: size, ModTime: info.ModTime()})
		}
		if size >= w.opts.MinFileSize {
			node.Children = append(node.Children, &Node{Name: entry.Name(), Size: size, Files: 1, IsFile: true})
		} else {
			smallFiles.Size += size
			smallFiles.Files++
		}
	}

	if smallFiles.Files > 0 {
		node.Children = append(node.Children, smallFiles)
	}
	if smallDirs.Size > 0 || smallDirs.Files > 0 {
		node.Children = append(node.Children, smallDirs)
	}
	sortChildren(node.Children)
	w.progress()
	return node, nil
}

func (w *walker) isAncestor(id fileID) bool {
	for _, a := range w.ancestors {
		if a == id {
			return true
		}
	}
	return false
}

// readFailed ordnet einen Fehler beim Lesen ein. Die Fehlerart entscheidet,
// nicht die Menge: Ein fehlendes Leserecht ist normal (zum Beispiel Ordner
// des Administrators auf der Systemplatte), ein Lesefehler der Platte nicht.
func (w *walker) readFailed(rel string, depth int, err error) {
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
		// Inzwischen gelöscht oder ersetzt: kein Problem.
	case errors.Is(err, fs.ErrPermission):
		w.unreadable(rel)
	default:
		// EIO, ENODEV, ENXIO, ESTALE und alles Unerwartete: Die Platte
		// antwortet nicht richtig.
		w.res.ReadErrors++
		if w.res.Cause == "" {
			w.res.Cause = err.Error()
		}
		if len(w.res.ReadErrorSample) < maxSample {
			w.res.ReadErrorSample = append(w.res.ReadErrorSample, rel)
		}
		if depth <= 1 {
			w.topLevelReadError = true
		}
	}
}

func (w *walker) unreadable(rel string) {
	w.res.Unreadable++
	if len(w.res.UnreadableSample) < maxSample {
		w.res.UnreadableSample = append(w.res.UnreadableSample, rel)
	}
}

func (w *walker) skip(rel string) {
	w.res.SkippedCount++
	if len(w.res.Skipped) < maxSample {
		w.res.Skipped = append(w.res.Skipped, rel)
	}
}

func (w *walker) progress() {
	if w.opts.Progress == nil || time.Since(w.lastProgress) < w.opts.ProgressInterval {
		return
	}
	w.lastProgress = time.Now()
	w.opts.Progress(w.files, w.bytes)
}

// sortChildren sortiert absteigend nach Größe, bei gleicher Größe nach Name.
func sortChildren(children []*Node) {
	sort.Slice(children, func(i, j int) bool {
		if children[i].Size != children[j].Size {
			return children[i].Size > children[j].Size
		}
		return children[i].Name < children[j].Name
	})
}

// topFiles sammelt die größten Dateien in einem Min-Heap: Oben liegt die
// kleinste der bisher größten, die bei einer größeren Datei herausfällt.
type topFiles []FileEntry

func (t topFiles) Len() int { return len(t) }
func (t topFiles) Less(i, j int) bool {
	if t[i].Size != t[j].Size {
		return t[i].Size < t[j].Size
	}
	return t[i].Path > t[j].Path
}
func (t topFiles) Swap(i, j int) { t[i], t[j] = t[j], t[i] }
func (t *topFiles) Push(x any)   { *t = append(*t, x.(FileEntry)) }
func (t *topFiles) Pop() any {
	old := *t
	last := old[len(old)-1]
	*t = old[:len(old)-1]
	return last
}

func (t *topFiles) add(f FileEntry) {
	if t.Len() < topFilesCount {
		heap.Push(t, f)
		return
	}
	smallest := (*t)[0]
	if f.Size > smallest.Size || (f.Size == smallest.Size && f.Path < smallest.Path) {
		(*t)[0] = f
		heap.Fix(t, 0)
	}
}

// sorted liefert die Dateien absteigend nach Größe.
func (t topFiles) sorted() []FileEntry {
	out := append([]FileEntry(nil), t...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].Path < out[j].Path
	})
	return out
}
