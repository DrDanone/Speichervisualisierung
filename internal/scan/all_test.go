package scan

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

func scanAll(t *testing.T, disks []config.Disk, previous *Result) *Result {
	t.Helper()
	res, err := ScanAll(context.Background(), disks, Options{}, previous)
	if err != nil {
		t.Fatalf("ScanAll: %v", err)
	}
	if res.Format != FormatVersion {
		t.Errorf("Format %d statt %d", res.Format, FormatVersion)
	}
	if len(res.Disks) != len(disks) {
		t.Fatalf("%d Platten statt %d", len(res.Disks), len(disks))
	}
	return res
}

func TestDerselbeOrdnerZweimalWirdNurEinmalGelesen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	res := scanAll(t, []config.Disk{
		{Name: "eins", Label: "Eins", Path: root},
		{Name: "zwei", Label: "Zwei", Path: root + "/."},
	}, nil)
	first, second := res.Disks[0], res.Disks[1]
	if !first.HasData() || first.SameAs != "" {
		t.Errorf("erste Platte nicht gelesen: %+v", first)
	}
	if second.SameAs != "eins" || second.Tree != nil || second.HasData() {
		t.Errorf("zweite Platte: SameAs %q, Baum %v", second.SameAs, second.Tree)
	}
}

func TestVerschiedeneOrdnerImSelbenDateisystem(t *testing.T) {
	base := t.TempDir()
	one, two := filepath.Join(base, "platte1"), filepath.Join(base, "platte2")
	writeFile(t, filepath.Join(one, "a"), 10_000)
	writeFile(t, filepath.Join(two, "b"), 20_000)
	res := scanAll(t, []config.Disk{
		{Name: "test1", Label: "Test 1", Path: one},
		{Name: "test2", Label: "Test 2", Path: two},
	}, nil)
	first, second := res.Disks[0], res.Disks[1]
	if !first.HasData() || !second.HasData() {
		t.Fatal("beide Platten müssen gelesen werden")
	}
	if first.SharesSpaceWith != "" || second.SharesSpaceWith != "test1" {
		t.Errorf("SharesSpaceWith %q/%q statt leer/test1", first.SharesSpaceWith, second.SharesSpaceWith)
	}
	if second.SameAs != "" {
		t.Error("verschiedene Ordner sind nicht dieselbe Platte")
	}
	if second.Tree.Files != 1 {
		t.Errorf("zweite Platte: %d Dateien statt 1", second.Tree.Files)
	}
}

func previousResult(name, root string, total int64) *Result {
	finished := time.Date(2026, 12, 18, 3, 12, 0, 0, time.UTC)
	return &Result{Format: FormatVersion, Disks: []*DiskResult{{
		Name: name, Label: "Alt", Path: root,
		Total: total, Used: total / 2, Free: total / 2,
		Tree:    &Node{Name: "Alt", Size: 42, Files: 1},
		Started: finished.Add(-time.Minute), Finished: finished,
	}}}
}

func TestNichtErreichbarBehaeltLetztenStand(t *testing.T) {
	root := t.TempDir() // leer: Platte nicht eingehängt
	prev := previousResult("hdd1", root, 1_000_000_000)
	res := scanAll(t, []config.Disk{{Name: "hdd1", Label: "HDD 1", Path: root}}, prev)
	got := res.Disks[0]
	if got.Error != ErrorUnreachable {
		t.Errorf("Hinweis %q statt %q", got.Error, ErrorUnreachable)
	}
	if !got.HasData() || got.Tree.Size != 42 || !got.Finished.Equal(prev.Disks[0].Finished) {
		t.Errorf("letzter Stand nicht behalten: %+v", got)
	}
	if got.Label != "HDD 1" {
		t.Errorf("Anzeigename %q statt des aktuellen „HDD 1“", got.Label)
	}

	// Auch beim nächsten Mal bleibt der alte Stand erhalten.
	again := scanAll(t, []config.Disk{{Name: "hdd1", Label: "HDD 1", Path: root}}, res)
	if !again.Disks[0].HasData() || again.Disks[0].Tree.Size != 42 {
		t.Error("alter Stand beim zweiten Fehlschlag verloren")
	}
}

func TestAndereGesamtgroesseHeisstNichtErreichbar(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}

	// Gleiche Gesamtgröße wie beim letzten Mal: wird gelesen.
	res := scanAll(t, []config.Disk{disk(root)}, previousResult("test", root, space.Total))
	if res.Disks[0].Error != "" || res.Disks[0].Tree.Files != 1 {
		t.Errorf("Platte mit gleicher Größe nicht gelesen: %+v", res.Disks[0])
	}

	// Mehr als 1 % Abweichung: vermutlich eine andere Platte eingehängt.
	res = scanAll(t, []config.Disk{disk(root)}, previousResult("test", root, space.Total*2))
	got := res.Disks[0]
	if got.Error != ErrorSwapped || got.Tree.Size != 42 {
		t.Errorf("Abweichung nicht erkannt: Hinweis %q, Baum %+v", got.Error, got.Tree)
	}
}

func TestErgebnisDisk(t *testing.T) {
	var none *Result
	if none.Disk("x") != nil {
		t.Error("nil-Ergebnis muss nil liefern")
	}
	res := previousResult("hdd1", "/x", 1)
	if res.Disk("hdd1") == nil || res.Disk("hdd2") != nil {
		t.Error("Disk findet die Platte nicht oder eine falsche")
	}
}

func TestLeererEinhaengepunktMarkiertKeinePlatteAlsGeteilt(t *testing.T) {
	base := t.TempDir()
	empty, real := filepath.Join(base, "leer"), filepath.Join(base, "system")
	writeFile(t, filepath.Join(real, "datei"), 10_000)
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	res := scanAll(t, []config.Disk{
		{Name: "usb", Label: "USB", Path: empty},
		{Name: "system", Label: "System", Path: real},
	}, nil)
	if res.Disks[0].Error != ErrorUnreachable {
		t.Errorf("leerer Einhängepunkt: Hinweis %q", res.Disks[0].Error)
	}
	if got := res.Disks[1]; !got.HasData() || got.SharesSpaceWith != "" {
		t.Errorf("Systemplatte: gelesen %v, SharesSpaceWith %q", got.HasData(), got.SharesSpaceWith)
	}
}

func TestGetauschtePlatteWirdBeimZweitenMalUebernommen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	disks := []config.Disk{disk(root)}
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}

	// Der letzte Stand stammt von einer halb so großen Platte.
	first := scanAll(t, disks, previousResult("test", root, space.Total/2))
	if got := first.Disks[0]; got.Error != ErrorSwapped || got.Tree.Size != 42 {
		t.Fatalf("erstes Einlesen: Hinweis %q, Baum %+v", got.Error, got.Tree)
	}
	// Dieselbe neue Größe ein zweites Mal: Die Platte gilt als getauscht und wird gelesen.
	second := scanAll(t, disks, first)
	if got := second.Disks[0]; got.Error != "" || got.Tree.Files != 1 || got.Total != space.Total {
		t.Fatalf("zweites Einlesen: Hinweis %q, Baum %+v", got.Error, got.Tree)
	}
	// Danach läuft es normal weiter.
	third := scanAll(t, disks, second)
	if got := third.Disks[0]; got.Error != "" || got.Tree.Files != 1 {
		t.Errorf("drittes Einlesen: Hinweis %q", got.Error)
	}
}

func TestGetauschteKleinerePlatteMitGesperrtemOrdnerWirdUebernommen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	locked := filepath.Join(root, "lost+found")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	disks := []config.Disk{disk(root)}
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}
	// Die alte Platte war halb so groß, aber viel voller, ohne gesperrte Ordner.
	prev := previousResult("test", root, space.Total/2)
	prev.Disks[0].Tree.Size = 1_000_000_000_000

	res := prev
	for run := 1; run <= 4; run++ {
		res = scanAll(t, disks, res)
		got := res.Disks[0]
		switch {
		case run == 1 && got.Error != ErrorSwapped:
			t.Fatalf("Einlesen 1: Hinweis %q statt „getauscht“", got.Error)
		case run > 1 && (got.Error != "" || got.Total != space.Total):
			t.Fatalf("Einlesen %d: Hinweis %q, gesamt %d: neue Platte nicht übernommen", run, got.Error, got.Total)
		}
	}
}

// failingReadDir lässt das Lesen der genannten Ordner (relativ zu root) mit
// err scheitern, wie bei einer Platte, die nicht mehr antwortet.
func failingReadDir(root string, err error, rels ...string) func(string) ([]os.DirEntry, error) {
	fail := map[string]bool{}
	for _, rel := range rels {
		fail[filepath.Join(root, rel)] = true
	}
	return func(dir string) ([]os.DirEntry, error) {
		if fail[dir] {
			return nil, &os.PathError{Op: "open", Path: dir, Err: err}
		}
		return os.ReadDir(dir)
	}
}

func scanAllWith(t *testing.T, disks []config.Disk, opts Options, previous *Result) *DiskResult {
	t.Helper()
	res, err := ScanAll(context.Background(), disks, opts, previous)
	if err != nil {
		t.Fatal(err)
	}
	return res.Disks[0]
}

// diskWithGoodScan legt eine Platte mit zwei Hauptordnern an und
// liest sie einmal fehlerfrei; vorher waren schon drei Ordner gesperrt.
func diskWithGoodScan(t *testing.T) (string, []config.Disk, *Result) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Filme", "a", "datei"), 3_000_000)
	writeFile(t, filepath.Join(root, "Fotos", "b", "c", "datei"), 2_000_000)
	writeFile(t, filepath.Join(root, "klein"), 1_000)
	disks := []config.Disk{disk(root)}
	good := scanAll(t, disks, nil)
	good.Disks[0].Unreadable = 3 // gesperrte Ordner sind auf der Systemplatte normal
	return root, disks, good
}

func TestLesefehlerInHauptordnernBehaltenAltenStand(t *testing.T) {
	root, disks, good := diskWithGoodScan(t)
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Filme", "Fotos")}

	first := scanAllWith(t, disks, opts, good)
	if first.Error != ErrorReadErrors {
		t.Fatalf("Hinweis %q statt %q", first.Error, ErrorReadErrors)
	}
	if first.Tree.Size != good.Disks[0].Tree.Size {
		t.Error("Der gute Stand wurde ersetzt")
	}
	if len(first.ReadErrorSample) != 2 {
		t.Errorf("Pfade mit Lesefehlern %v", first.ReadErrorSample)
	}
	// Dauert der Ausfall an, bleibt der gute Stand auch beim zweiten Mal.
	second := scanAllWith(t, disks, opts, &Result{Format: FormatVersion, Disks: []*DiskResult{first}})
	if second.Error != ErrorReadErrors || second.Tree.Size != good.Disks[0].Tree.Size {
		t.Errorf("zweites Einlesen: Hinweis %q, Größe %d", second.Error, second.Tree.Size)
	}
}

func TestLesefehlerNachDemGroesstenTeilBehaltenAltenStand(t *testing.T) {
	root, disks, good := diskWithGoodScan(t)
	// Tief unten, aber mehr als die kleine feste Grenze.
	writeFile(t, filepath.Join(root, "Fotos", "b", "d1", "x"), 10)
	writeFile(t, filepath.Join(root, "Fotos", "b", "d2", "x"), 10)
	writeFile(t, filepath.Join(root, "Fotos", "b", "d3", "x"), 10)
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Fotos/b/c", "Fotos/b/d1", "Fotos/b/d2", "Fotos/b/d3")}
	if got := scanAllWith(t, disks, opts, good); got.Error != ErrorReadErrors {
		t.Errorf("Hinweis %q statt %q", got.Error, ErrorReadErrors)
	}
}

func TestEinzelnerLesefehlerTiefUntenWirdGemeldetAberUebernommen(t *testing.T) {
	root, disks, good := diskWithGoodScan(t)
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Fotos/b/c")}
	got := scanAllWith(t, disks, opts, good)
	if got.Error != "" {
		t.Fatalf("Hinweis %q: Ein einzelner defekter Bereich darf die Platte nicht dauerhaft sperren", got.Error)
	}
	if got.ReadErrors != 1 || got.Unreadable != 0 {
		t.Errorf("Lesefehler %d, nicht lesbar %d statt 1 und 0", got.ReadErrors, got.Unreadable)
	}
}

func TestGesperrteOrdnerSindKeinAusfall(t *testing.T) {
	root, disks, good := diskWithGoodScan(t)
	opts := Options{readDir: failingReadDir(root, syscall.EACCES, "Filme", "Fotos")}
	got := scanAllWith(t, disks, opts, good)
	if got.Error != "" || got.Unreadable != 2 || got.ReadErrors != 0 {
		t.Errorf("Hinweis %q, nicht lesbar %d, Lesefehler %d", got.Error, got.Unreadable, got.ReadErrors)
	}
}

func TestGeradeGeloeschterOrdnerZaehltNichtAlsNichtLesbar(t *testing.T) {
	root, disks, _ := diskWithGoodScan(t)
	opts := Options{readDir: failingReadDir(root, syscall.ENOENT, "Fotos")}
	got := scanAllWith(t, disks, opts, nil)
	if got.Error != "" || got.Unreadable != 0 || got.ReadErrors != 0 {
		t.Errorf("Hinweis %q, nicht lesbar %d, Lesefehler %d", got.Error, got.Unreadable, got.ReadErrors)
	}
}

func TestGeloeschteDatenGeltenNichtAlsAusfall(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "klein", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "gross", "datei"), 3_000_000)
	disks := []config.Disk{disk(root)}
	good := scanAll(t, disks, nil)
	if err := os.RemoveAll(filepath.Join(root, "gross")); err != nil {
		t.Fatal(err)
	}
	after := scanAll(t, disks, good)
	if got := after.Disks[0]; got.Error != "" || got.Tree.Size >= good.Disks[0].Tree.Size {
		t.Errorf("Gelöschte Daten wurden als Ausfall gewertet: %q", got.Error)
	}
}

// Wenige Lesefehler, hinter denen aber fast alles liegt.
func TestWenigeLesefehlerMitFastLeeremBaumBehaltenAltenStand(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		writeFile(t, filepath.Join(root, "Daten", name, "datei"), 3_000_000)
	}
	disks := []config.Disk{disk(root)}
	good := scanAll(t, disks, nil)
	// Der belegte Platz ist nicht gesunken; fest gesetzt, weil andere Tests
	// nebenher auf demselben Dateisystem schreiben und löschen.
	good.Disks[0].Used = 0
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Daten/a", "Daten/b", "Daten/c")}
	got := scanAllWith(t, disks, opts, good)
	if got.Error != ErrorReadErrors || got.Tree.Size != good.Disks[0].Tree.Size {
		t.Errorf("Hinweis %q, Größe %d: der gute Stand wurde ersetzt", got.Error, got.Tree.Size)
	}
	if got.Cause == "" {
		t.Error("Ursache für das Protokoll fehlt")
	}
}

func TestGetauschtePlatteMitLesefehlernBehaeltHinweis(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Filme", "datei"), 10_000)
	disks := []config.Disk{disk(root)}
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Filme")}
	res := scanAll(t, disks, previousResult("test", root, space.Total/2))
	for run := 2; run <= 4; run++ {
		var err error
		res, err = ScanAll(context.Background(), disks, opts, res)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.Disks[0]; got.Error != ErrorReadErrors || got.Tree.Size != 42 {
			t.Fatalf("Einlesen %d: Hinweis %q", run, got.Error)
		}
	}
}

func TestEineAusgefallenePlatteLaesstDieAnderenGueltig(t *testing.T) {
	one, two := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(one, "a"), 10_000)
	writeFile(t, filepath.Join(two, "b"), 10_000)
	disks := []config.Disk{{Name: "eins", Label: "Eins", Path: one}, {Name: "zwei", Label: "Zwei", Path: two}}
	good := scanAll(t, disks, nil)
	if err := os.Remove(filepath.Join(one, "a")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(two, "c"), 10_000)
	res := scanAll(t, disks, good)
	if got := res.Disks[0]; got.Error != ErrorUnreachable || !got.Finished.Equal(good.Disks[0].Finished) {
		t.Errorf("ausgefallene Platte: %q, %v", got.Error, got.Finished)
	}
	if got := res.Disks[1]; got.Error != "" || got.Tree.Files != 2 {
		t.Errorf("andere Platte: %q, %d Dateien", got.Error, got.Tree.Files)
	}
}

// Eine Platte mit dauerhaft defekter Stelle, von der viel gelöscht wurde.
func TestDefekteStelleUndVielGeloeschtWirdUebernommen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Daten", "defekt", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "Filme", "datei"), 20_000_000)
	disks := []config.Disk{disk(root)}
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Daten/defekt")}
	before := scanAll(t, disks, nil)
	if err := os.RemoveAll(filepath.Join(root, "Filme")); err != nil {
		t.Fatal(err)
	}
	// Laut System ist der belegte Platz mit gesunken. Vorgegeben, weil das
	// Dateisystem der Tests auch von anderen benutzt wird.
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}
	before.Disks[0].Used = space.Used + 20_000_000
	got := scanAllWith(t, disks, opts, before)
	if got.Error != "" || got.ReadErrors != 1 || got.Tree.Size >= before.Disks[0].Tree.Size/2 {
		t.Errorf("neuer Stand nicht übernommen: Hinweis %q, Größe %d", got.Error, got.Tree.Size)
	}
}

// Die neue, leerere Platte darf trotz einzelner Lesefehler übernommen werden,
// auch wenn ihr belegter Platz nicht niedriger ist als der der alten.
func TestGetauschtePlatteMitEinzelnemLesefehlerWirdUebernommen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Daten", "defekt", "datei"), 10_000)
	disks := []config.Disk{disk(root)}
	space, err := DiskSpace(root)
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{readDir: failingReadDir(root, syscall.EIO, "Daten/defekt")}
	prev := previousResult("test", root, space.Total/2)
	prev.Disks[0].Used, prev.Disks[0].Tree.Size = 0, 1_000_000_000_000
	first := scanAll(t, disks, prev)
	got := scanAllWith(t, disks, opts, first)
	if got.Error != "" || got.Total != space.Total {
		t.Errorf("neue Platte nicht übernommen: Hinweis %q", got.Error)
	}
}

func TestGemeinsamerPlatzBleibtBekanntWennDieErsteScheitert(t *testing.T) {
	base := t.TempDir()
	one, two := filepath.Join(base, "platte1"), filepath.Join(base, "platte2")
	writeFile(t, filepath.Join(one, "a"), 10_000)
	writeFile(t, filepath.Join(two, "b"), 10_000)
	disks := []config.Disk{{Name: "eins", Label: "Eins", Path: one}, {Name: "zwei", Label: "Zwei", Path: two}}
	good := scanAll(t, disks, nil)
	if err := os.Remove(filepath.Join(one, "a")); err != nil {
		t.Fatal(err)
	}
	res := scanAll(t, disks, good)
	if got := res.Disks[1].SharesSpaceWith; got != "eins" {
		t.Errorf("SharesSpaceWith %q statt eins: Die Summe zählte doppelt", got)
	}
}
