package scan

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

// writeFile legt eine Datei mit echtem Inhalt an, damit ihr Platz wirklich
// belegt ist (keine Datei mit Lücken).
func writeFile(t *testing.T, name string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i)
	}
	if err := os.WriteFile(name, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// usedBytes rechnet den belegten Platz unabhängig vom Programm nach, wie du:
// alle Einträge unter root, harte Verknüpfungen einmal.
func usedBytes(t *testing.T, root string) int64 {
	t.Helper()
	var total int64
	seen := map[uint64]bool{}
	err := filepath.WalkDir(root, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		var st syscall.Stat_t
		if err := syscall.Lstat(p, &st); err != nil {
			return err
		}
		if st.Nlink > 1 && st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
			if seen[st.Ino] {
				return nil
			}
			seen[st.Ino] = true
		}
		total += st.Blocks * 512
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func disk(root string) config.Disk {
	return config.Disk{Name: "test", Label: "Testplatte", Path: root}
}

func mustScan(t *testing.T, root string, opts Options) *DiskResult {
	t.Helper()
	res, err := Scan(context.Background(), disk(root), opts)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if res.Error != "" {
		t.Fatalf("Scan meldet %q", res.Error)
	}
	return res
}

func child(t *testing.T, n *Node, name string) *Node {
	t.Helper()
	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("%q hat keinen Eintrag %q", n.Name, name)
	return nil
}

// checkSums prüft, dass jeder Ordner genau die Summe seiner Einträge plus
// seinen eigenen Platz hat und dass die Einträge absteigend sortiert sind.
func checkSums(t *testing.T, n *Node) {
	t.Helper()
	var size, files int64
	for i, c := range n.Children {
		size += c.Size
		files += c.Files
		if i > 0 && n.Children[i-1].Size < c.Size {
			t.Errorf("%q: Einträge nicht absteigend sortiert", n.Name)
		}
		checkSums(t, c)
	}
	if n.IsFile || n.Agg {
		return
	}
	if files != n.Files {
		t.Errorf("%q: %d Dateien, die Einträge haben zusammen %d", n.Name, n.Files, files)
	}
	if n.Size < size {
		t.Errorf("%q: Größe %d kleiner als die Summe der Einträge %d", n.Name, n.Size, size)
	}
}

func TestSummenStimmen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "eins"), 100_000)
	writeFile(t, filepath.Join(root, "a", "zwei"), 200_000)
	writeFile(t, filepath.Join(root, "a", "b", "drei"), 300_000)
	writeFile(t, filepath.Join(root, "vier"), 1_000_000)

	res := mustScan(t, root, Options{})
	if got, want := res.Tree.Size, usedBytes(t, root); got != want {
		t.Errorf("Größe %d statt %d", got, want)
	}
	if res.Tree.Files != 4 {
		t.Errorf("%d Dateien statt 4", res.Tree.Files)
	}
	if res.Tree.Name != "Testplatte" {
		t.Errorf("Wurzel heißt %q statt Testplatte", res.Tree.Name)
	}
	a := child(t, res.Tree, "a")
	if got, want := a.Size, usedBytes(t, filepath.Join(root, "a")); got != want {
		t.Errorf("Ordner a: %d statt %d", got, want)
	}
	if a.Files != 3 {
		t.Errorf("Ordner a: %d Dateien statt 3", a.Files)
	}
	if res.ApparentSize != 1_600_000 {
		t.Errorf("scheinbare Größe %d statt 1600000", res.ApparentSize)
	}
	if res.Total <= 0 || res.Used <= 0 || res.Free < 0 || res.Used > res.Total {
		t.Errorf("Füllstand unplausibel: gesamt %d, belegt %d, frei %d", res.Total, res.Used, res.Free)
	}
	if res.Started.IsZero() || res.Finished.Before(res.Started) {
		t.Error("Start- und Endzeit fehlen oder sind vertauscht")
	}
	checkSums(t, res.Tree)
}

func TestSymbolischeVerknuepfungWirdNichtVerfolgt(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "platte")
	writeFile(t, filepath.Join(base, "gross", "datei"), 5_000_000)
	writeFile(t, filepath.Join(root, "daten", "klein"), 10_000)
	if err := os.Symlink(filepath.Join(base, "gross"), filepath.Join(root, "verknuepfung")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("daten", filepath.Join(root, "innen")); err != nil {
		t.Fatal(err)
	}

	res := mustScan(t, root, Options{})
	if got, want := res.Tree.Size, usedBytes(t, root); got != want {
		t.Errorf("Größe %d statt %d", got, want)
	}
	if res.Tree.Size >= 1_000_000 {
		t.Errorf("Der große Ordner hinter der Verknüpfung wurde mitgezählt: %d", res.Tree.Size)
	}
	for _, f := range res.TopFiles {
		if f.Path == "verknuepfung/datei" || f.Path == "innen/klein" {
			t.Errorf("Datei hinter einer Verknüpfung in der Liste: %s", f.Path)
		}
	}
}

func TestHarteVerknuepfungZaehltEinmal(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "original"), 2_000_000)
	if err := os.Link(filepath.Join(root, "original"), filepath.Join(root, "zweiter name")); err != nil {
		t.Fatal(err)
	}
	res := mustScan(t, root, Options{})
	if res.Tree.Files != 1 {
		t.Errorf("%d Dateien statt 1", res.Tree.Files)
	}
	if got, want := res.Tree.Size, usedBytes(t, root); got != want {
		t.Errorf("Größe %d statt %d", got, want)
	}
	if len(res.TopFiles) != 1 {
		t.Errorf("%d Einträge in der Liste der größten Dateien statt 1", len(res.TopFiles))
	}
}

func TestNichtLesbarerOrdnerWirdUebersprungen(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("Als Administrator ist jeder Ordner lesbar")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "offen", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "gesperrt", "geheim"), 3_000_000)
	locked := filepath.Join(root, "gesperrt")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	res := mustScan(t, root, Options{})
	if res.Unreadable != 1 {
		t.Errorf("%d nicht lesbare Einträge statt 1", res.Unreadable)
	}
	if len(res.UnreadableSample) != 1 || res.UnreadableSample[0] != "gesperrt" {
		t.Errorf("Beispiele %v statt [gesperrt]", res.UnreadableSample)
	}
	if res.Tree.Files != 1 {
		t.Errorf("%d Dateien statt 1", res.Tree.Files)
	}
	for _, c := range res.Tree.Children {
		if c.Name == "gesperrt" {
			t.Error("Der gesperrte Ordner steht im Baum")
		}
	}
}

func TestKleineDateienWerdenZusammengefasst(t *testing.T) {
	root := t.TempDir()
	for i := range 50 {
		writeFile(t, filepath.Join(root, "ordner", "klein"+strconv.Itoa(i)), 5_000)
	}
	writeFile(t, filepath.Join(root, "ordner", "gross"), 2_000_000)

	everything := mustScan(t, root, Options{MinFileSize: 1})
	summarized := mustScan(t, root, Options{MinFileSize: 1_000_000})

	if everything.Tree.Size != summarized.Tree.Size || everything.Tree.Files != summarized.Tree.Files {
		t.Errorf("Summen weichen ab: %d/%d gegen %d/%d", everything.Tree.Size, everything.Tree.Files, summarized.Tree.Size, summarized.Tree.Files)
	}
	dir := child(t, summarized.Tree, "ordner")
	if len(dir.Children) != 2 {
		t.Fatalf("%d Einträge statt 2 (große Datei und Zusammenfassung)", len(dir.Children))
	}
	if n := len(child(t, everything.Tree, "ordner").Children); n != 51 {
		t.Errorf("ohne Zusammenfassen %d Einträge statt 51", n)
	}
	small := child(t, dir, SmallFilesName)
	if !small.Agg || !small.IsFile || small.Files != 50 {
		t.Errorf("Zusammenfassung falsch: %+v", small)
	}
	if big := child(t, dir, "gross"); big.Agg || !big.IsFile || big.Files != 1 {
		t.Errorf("große Datei falsch: %+v", big)
	}
	checkSums(t, summarized.Tree)
}

func TestKleineTiefeOrdnerWerdenZusammengefasst(t *testing.T) {
	root := t.TempDir()
	deep := root
	for i := 1; i <= 6; i++ {
		deep = filepath.Join(deep, "e"+strconv.Itoa(i))
	}
	// Tiefe 7: drei kleine Ordner und ein großer.
	for i := range 3 {
		writeFile(t, filepath.Join(deep, "klein"+strconv.Itoa(i), "datei"), 10_000)
	}
	writeFile(t, filepath.Join(deep, "gross", "datei"), 1_500_000)
	// Tiefe 2: ein kleiner Ordner, der bleiben muss.
	writeFile(t, filepath.Join(root, "e1", "flach", "datei"), 10_000)

	res := mustScan(t, root, Options{})
	if got, want := res.Tree.Size, usedBytes(t, root); got != want {
		t.Errorf("Größe %d statt %d", got, want)
	}
	if res.Tree.Files != 5 {
		t.Errorf("%d Dateien statt 5", res.Tree.Files)
	}
	n := res.Tree
	for i := 1; i <= 6; i++ {
		n = child(t, n, "e"+strconv.Itoa(i))
	}
	if len(n.Children) != 2 { // gross und (kleinere Ordner)
		t.Fatalf("Tiefe 6 hat %d Einträge statt 2: %+v", len(n.Children), n.Children)
	}
	child(t, n, "gross")
	if agg := child(t, n, SmallDirsName); !agg.Agg || agg.IsFile || agg.Files != 3 {
		t.Errorf("Zusammenfassung falsch: %+v", agg)
	}
	child(t, child(t, res.Tree, "e1"), "flach")
	checkSums(t, res.Tree)
}

func TestGroessteDateienInRichtigerReihenfolge(t *testing.T) {
	root := t.TempDir()
	// 105 Dateien, jede 8 kB größer als die vorige, damit die Blöcke sie
	// sicher unterscheiden.
	for i := 1; i <= 105; i++ {
		writeFile(t, filepath.Join(root, "d"+strconv.Itoa(i%7), "f"+strconv.Itoa(i)), i*8192)
	}
	res := mustScan(t, root, Options{})
	if len(res.TopFiles) != 100 {
		t.Fatalf("%d Einträge statt 100", len(res.TopFiles))
	}
	if res.TopFiles[0].Path != "d0/f105" {
		t.Errorf("größte Datei ist %s statt d0/f105", res.TopFiles[0].Path)
	}
	for i := 1; i < len(res.TopFiles); i++ {
		if res.TopFiles[i-1].Size < res.TopFiles[i].Size {
			t.Fatalf("nicht absteigend bei Eintrag %d", i)
		}
	}
	for _, f := range res.TopFiles {
		if f.Path == "d1/f1" || f.Path == "d5/f5" {
			t.Errorf("zu kleine Datei %s in der Liste", f.Path)
		}
		if f.ModTime.IsZero() {
			t.Errorf("%s ohne Änderungsdatum", f.Path)
		}
	}
}

func TestAbbruchUeberContext(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "b", "datei"), 1000)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, disk(root), Options{}); !errors.Is(err, context.Canceled) {
		t.Errorf("Fehler %v statt context.Canceled", err)
	}
	if _, err := ScanAll(ctx, []config.Disk{disk(root)}, Options{}, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("ScanAll: Fehler %v statt context.Canceled", err)
	}
}

func TestAbbruchMittenImEinlesen(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		writeFile(t, filepath.Join(root, "o"+strconv.Itoa(i), "datei"), 100)
	}
	ctx, cancel := context.WithCancel(context.Background())
	opts := Options{ProgressInterval: 1, Progress: func(int64, int64) { cancel() }}
	if _, err := Scan(ctx, disk(root), opts); !errors.Is(err, context.Canceled) {
		t.Errorf("Fehler %v statt context.Canceled", err)
	}
}

func TestFortschrittWirdGemeldet(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "b"), 10_000)
	var lastFiles, lastBytes int64
	calls := 0
	res := mustScan(t, root, Options{Progress: func(files, bytes int64) {
		calls++
		lastFiles, lastBytes = files, bytes
	}})
	if calls == 0 {
		t.Fatal("Fortschritt nie gemeldet")
	}
	if lastFiles != 2 || lastBytes != res.Tree.Size {
		t.Errorf("letzte Meldung %d Dateien, %d Bytes statt 2, %d", lastFiles, lastBytes, res.Tree.Size)
	}
}

func TestLeererOderFehlenderOrdnerIstNichtErreichbar(t *testing.T) {
	for name, root := range map[string]string{
		"leer":  t.TempDir(),
		"fehlt": filepath.Join(t.TempDir(), "gibt-es-nicht"),
	} {
		t.Run(name, func(t *testing.T) {
			res, err := Scan(context.Background(), disk(root), Options{})
			if err != nil {
				t.Fatal(err)
			}
			if res.Error != ErrorUnreachable {
				t.Errorf("Hinweis %q statt %q", res.Error, ErrorUnreachable)
			}
			if res.Tree != nil || res.HasData() {
				t.Error("Ein leerer Ordner darf nicht als gelesene Platte gelten")
			}
			if res.Total != 0 || res.Used != 0 {
				t.Error("Der Füllstand der Systemplatte darf nicht als Füllstand dieser Platte erscheinen")
			}
		})
	}
}

func TestPlatteVerschwindetWaehrendDesEinlesens(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "platte")
	writeFile(t, filepath.Join(root, "a", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "b", "datei"), 10_000)
	gone := false
	opts := Options{ProgressInterval: 1, Progress: func(int64, int64) {
		if !gone {
			gone = true
			if err := os.Rename(root, root+"-weg"); err != nil {
				t.Error(err)
			}
		}
	}}
	res, err := Scan(context.Background(), disk(root), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Error != ErrorUnreachable || res.Tree != nil || res.Total != 0 {
		t.Errorf("Hinweis %q, Baum %v, gesamt %d: Ein halbes Ergebnis gilt als gültig", res.Error, res.Tree, res.Total)
	}
}
