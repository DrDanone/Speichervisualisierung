package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

var now = time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC) // ein Mittwoch

func result(when time.Time) *scan.Result {
	tree := &scan.Node{Children: []*scan.Node{
		{Name: "Filme", Size: 30, Children: []*scan.Node{
			{Name: "2020", Size: 20, Children: []*scan.Node{{Name: "zu tief", Size: 1}}},
			{Name: "film.mkv", Size: 10, IsFile: true},
		}},
		{Name: scan.SmallDirsName, Size: 5, Agg: true},
	}}
	return &scan.Result{Finished: when, Disks: []*scan.DiskResult{
		{Name: "hdd1", Total: 100, Used: 40, Free: 60, Tree: tree},
		{Name: "weg", Total: 100, Used: 40, Free: 60, Tree: tree, Error: scan.ErrorUnreachable},
		{Name: "doppelt", SameAs: "hdd1"},
	}}
}

func times(t *testing.T, dir string) []time.Time {
	t.Helper()
	entries, bad, err := Load(dir)
	if err != nil || bad != 0 {
		t.Fatalf("Load: %v, %d beschädigt", err, bad)
	}
	var out []time.Time
	for _, e := range entries {
		out = append(out, e.Time)
	}
	return out
}

func TestEintragNurErreichbarePlattenUndZweiEbenen(t *testing.T) {
	dir := t.TempDir()
	if _, err := Append(dir, result(now), now); err != nil {
		t.Fatal(err)
	}
	entries, _, err := Load(dir)
	if err != nil || len(entries) != 1 || len(entries[0].Disks) != 1 {
		t.Fatalf("Einträge %+v, %v", entries, err)
	}
	d := entries[0].Disks[0]
	if d.Name != "hdd1" || d.Total != 100 || d.Used != 40 || d.Free != 60 {
		t.Errorf("Platte %+v", d)
	}
	if len(d.Folders) != 2 || d.Folders["Filme"] != 30 || d.Folders["Filme/2020"] != 20 {
		t.Errorf("Ordner %v", d.Folders)
	}
}

func TestOhneErreichbarePlatteKeineZeile(t *testing.T) {
	dir := t.TempDir()
	res := &scan.Result{Finished: now, Disks: []*scan.DiskResult{{Name: "weg", Error: scan.ErrorUnreachable}}}
	if _, err := Append(dir, res, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); !os.IsNotExist(err) {
		t.Errorf("Datei angelegt: %v", err)
	}
}

func TestAufbewahrung(t *testing.T) {
	dir := t.TempDir()
	day := func(n int) time.Time { return now.AddDate(0, 0, -n) }
	// 1200 Tage: zu alt. 401/400: dieselbe Woche, nur der spätere bleibt.
	// 92/91: dieselbe Woche. 89/88: jünger als 90 Tage, beide bleiben.
	for _, n := range []int{1200, 401, 400, 92, 91, 89, 88} {
		when := day(n)
		if _, err := Append(dir, result(when), when); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Append(dir, result(now), now); err != nil {
		t.Fatal(err)
	}
	want := []time.Time{day(400), day(91), day(89), day(88), now}
	got := times(t, dir)
	if len(got) != len(want) {
		t.Fatalf("Zeiten %v statt %v", got, want)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("Eintrag %d: %v statt %v", i, got[i], want[i])
		}
	}
}

func TestDefekteZeileWirdUebersprungenUndGemeldet(t *testing.T) {
	dir := t.TempDir()
	if _, err := Append(dir, result(now.AddDate(0, 0, -1)), now); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, FileName)
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	content = append([]byte("kein JSON\n{\"zeit\":\n"), content...)
	if err := os.WriteFile(file, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if entries, bad, err := Load(dir); err != nil || bad != 2 || len(entries) != 1 {
		t.Fatalf("Load: %d Einträge, %d beschädigt, %v", len(entries), bad, err)
	}
	if bad, err := Append(dir, result(now), now); err != nil || bad != 2 {
		t.Fatalf("Append: %d beschädigt, %v", bad, err)
	}
	if got := times(t, dir); len(got) != 2 {
		t.Errorf("%d Einträge statt 2", len(got))
	}
	if _, err := os.Stat(file + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("Zwischendatei blieb liegen: %v", err)
	}
}
