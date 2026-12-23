package history

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

var trendStart = time.Date(2026, 1, 1, 3, 0, 0, 0, time.UTC)

func at(day int, disks ...Disk) Entry {
	return Entry{Time: trendStart.AddDate(0, 0, day), Disks: disks}
}

func used(name string, bytes int64, folders map[string]int64) Disk {
	return Disk{Name: name, Used: bytes, Folders: folders}
}

func values(points []Point) []int64 {
	var out []int64
	for _, p := range points {
		out = append(out, p.Used)
	}
	return out
}

func TestReihenUndSumme(t *testing.T) {
	entries := []Entry{
		at(0, used("a", 10, nil)),
		at(1, used("a", 11, nil), used("b", 100, nil), used("b2", 100, nil)),
		at(2, used("b2", 110, nil)), // a nicht erreichbar, von der geteilten Platte nur b2
		at(3, used("weg", 5, nil)),  // gibt es nicht mehr
	}
	parts := [][]string{{"a"}, {"b", "b2"}}
	lines := Lines(entries, parts)
	if !reflect.DeepEqual(values(lines[0]), []int64{10, 11}) || !reflect.DeepEqual(values(lines[1]), []int64{100, 110}) {
		t.Errorf("Reihen: %+v", lines)
	}
	all, complete := Total(entries, parts)
	// Die nicht erreichbare Platte zählt mit ihrem letzten Stand weiter.
	if !reflect.DeepEqual(values(all), []int64{10, 111, 121}) {
		t.Errorf("Summe: %v", values(all))
	}
	if !reflect.DeepEqual(values(complete), []int64{111, 121}) {
		t.Errorf("vollständige Summe: %v", values(complete))
	}
}

func TestZuwachsMitNeuenUndVerschwundenenOrdnern(t *testing.T) {
	entries := []Entry{
		at(0, used("a", 0, map[string]int64{"Filme": 100, "Alt": 40, "Gleich": 7, "Fotos": 50})),
		at(1, used("a", 0, map[string]int64{"Filme": 120})),
		at(2, used("a", 0, map[string]int64{"Filme": 300, "Neu": 60, "Gleich": 7, "Fotos": 20})),
		at(3, used("b", 0, map[string]int64{"Nur einmal": 9})),
	}
	got := Changes(entries, []string{"a", "b"})
	want := []Change{{"a", "Filme", 200}, {"a", "Neu", 60}, {"a", "Fotos", -30}, {"a", "Alt", -40}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Zuwachs: %+v", got)
	}
}

func TestSchaetzung(t *testing.T) {
	grow := func(days, perDay int) []Point {
		var out []Point
		for d := 0; d <= days; d++ {
			out = append(out, Point{trendStart.AddDate(0, 0, d), 1000 + int64(d*perDay)})
		}
		return out
	}
	now := trendStart.AddDate(0, 0, 20)
	months, ok := MonthsUntilFull(grow(20, 10), 3044, now)
	if !ok || math.Abs(months-10) > 0.01 {
		t.Errorf("Monate %v, %v statt 10", months, ok)
	}
	if _, ok := MonthsUntilFull(grow(13, 10), 3044, now); ok {
		t.Error("weniger als 14 Tage dürfen keine Schätzung ergeben")
	}
	if _, ok := MonthsUntilFull(grow(20, 0), 3044, now); ok {
		t.Error("ohne Wachstum keine Schätzung")
	}
	if _, ok := MonthsUntilFull(grow(20, -5), 3044, now); ok {
		t.Error("beim Schrumpfen keine Schätzung")
	}
	if _, ok := MonthsUntilFull(grow(20, 10), 3044, now.AddDate(0, 0, 90)); ok {
		t.Error("Einträge älter als 90 Tage zählen nicht")
	}
}

func TestLadenAbZeitpunktMeldetBeschaedigteZeile(t *testing.T) {
	dir := t.TempDir()
	content := `{"zeit":"2026-01-01T03:00:00Z","platten":[]}
kaputt
{"zeit":"2026-02-01T03:00:00Z","platten":[{"name":"a","belegt":5}]}
`
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, total, bad, err := LoadSince(dir, trendStart.AddDate(0, 0, 10))
	if err != nil || total != 2 || bad != 1 || len(entries) != 1 || entries[0].Disks[0].Used != 5 {
		t.Errorf("%+v, gesamt %d, beschädigt %d, %v", entries, total, bad, err)
	}
}

func TestUeberordnerNurOhneBeherrschendenUnterordner(t *testing.T) {
	got := Condense([]Change{
		{"a", "Medien", 25}, {"a", "Medien/Filme", 19},
		{"a", "Fotos", 20}, {"a", "Fotos/2025", 10},
		{"a", "Alt", -30}, {"a", "Alt/Kopie", -30},
		{"b", "Medien", 5},
	})
	want := []Change{{"a", "Medien/Filme", 19}, {"a", "Fotos", 20}, {"a", "Fotos/2025", 10}, {"a", "Alt/Kopie", -30}, {"b", "Medien", 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}
