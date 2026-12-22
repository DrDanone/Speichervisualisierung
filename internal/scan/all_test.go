package scan

import (
	"context"
	"os"
	"path/filepath"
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

func TestPlattenausfallMittenImEinlesenBehaeltAltenStand(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("Als Administrator ist jeder Ordner lesbar")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "klein", "datei"), 10_000)
	writeFile(t, filepath.Join(root, "gross", "datei"), 3_000_000)
	disks := []config.Disk{disk(root)}
	good := scanAll(t, disks, nil)
	if good.Disks[0].Error != "" {
		t.Fatalf("gutes Einlesen: %q", good.Disks[0].Error)
	}

	// Der große Ordner ist plötzlich nicht mehr lesbar, wie bei einer
	// Platte, die mitten im Einlesen ausfällt.
	locked := filepath.Join(root, "gross")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	broken := scanAll(t, disks, good)
	got := broken.Disks[0]
	if got.Error != ErrorIncomplete {
		t.Errorf("Hinweis %q statt %q", got.Error, ErrorIncomplete)
	}
	if !got.HasData() || got.Tree.Size != good.Disks[0].Tree.Size {
		t.Error("Der letzte gute Stand wurde ersetzt")
	}

	// Bleibt es beim nächsten Mal so, gilt der neue Stand.
	accepted := scanAll(t, disks, broken)
	if got := accepted.Disks[0]; got.Error != "" || got.Tree.Size >= good.Disks[0].Tree.Size || got.Unreadable != 1 {
		t.Errorf("zweites Einlesen nicht übernommen: Hinweis %q, nicht lesbar %d", got.Error, got.Unreadable)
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
