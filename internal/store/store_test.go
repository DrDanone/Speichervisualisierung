package store

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func sample() *scan.Result {
	when := time.Date(2026, 12, 21, 3, 12, 0, 0, time.UTC)
	return &scan.Result{
		Format: scan.FormatVersion,
		Disks: []*scan.DiskResult{{
			Name: "hdd1", Label: "HDD 1", Path: "/platten/hdd1",
			Total: 4_000_000_000_000, Free: 2_800_000_000_000, Used: 1_200_000_000_000, Reserved: 0,
			ApparentSize: 1_100_000_000_000,
			Tree: &scan.Node{Name: "HDD 1", Size: 1_000, Files: 3, Children: []*scan.Node{
				{Name: "Filme", Size: 900, Files: 2, Children: []*scan.Node{
					{Name: "film.mkv", Size: 800, Files: 1, IsFile: true},
					{Name: scan.SmallFilesName, Size: 100, Files: 1, IsFile: true, Agg: true},
				}},
				{Name: scan.SmallDirsName, Size: 100, Files: 1, Agg: true},
			}},
			TopFiles:         []scan.FileEntry{{Path: "Filme/film.mkv", Size: 800, ModTime: when}},
			Unreadable:       1,
			UnreadableSample: []string{"gesperrt"},
			Skipped:          []string{".media"},
			Started:          when, Finished: when.Add(time.Minute),
		}, {
			Name: "hdd2", Label: "HDD 2", Path: "/platten/hdd2", SameAs: "hdd1",
			Started: when, Finished: when,
		}},
		Started:  when,
		Finished: when.Add(time.Minute),
	}
}

func TestSpeichernUndLadenErgibtDasselbe(t *testing.T) {
	dir := t.TempDir()
	want := sample()
	if err := Save(dir, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("geladen:\n%+v\ngespeichert:\n%+v", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName+".tmp")); !os.IsNotExist(err) {
		t.Error("Die Zwischendatei ist liegen geblieben")
	}
}

func TestSpeichernErsetztAltenStand(t *testing.T) {
	dir := t.TempDir()
	first := sample()
	if err := Save(dir, first); err != nil {
		t.Fatal(err)
	}
	second := sample()
	second.Disks = second.Disks[:1]
	if err := Save(dir, second); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Disks) != 1 {
		t.Errorf("%d Platten statt 1: Der neue Stand hat den alten nicht ersetzt", len(got.Disks))
	}
}

func TestLadenOhneDatei(t *testing.T) {
	got, err := Load(t.TempDir())
	if got != nil || err != nil {
		t.Errorf("ohne Datei: %v, %v statt nil, nil", got, err)
	}
}

func TestKaputteDateiErgibtMeldung(t *testing.T) {
	cases := map[string]func(t *testing.T, name string){
		"kein gzip": func(t *testing.T, name string) {
			if err := os.WriteFile(name, []byte("Unsinn"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"abgeschnitten": func(t *testing.T, name string) {
			dir := filepath.Dir(name)
			if err := Save(dir, sample()); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, data[:len(data)/2], 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"unbekanntes Format": func(t *testing.T, name string) {
			f, err := os.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			zw := gzip.NewWriter(f)
			_ = json.NewEncoder(zw).Encode(map[string]int{"format": 99})
			_ = zw.Close()
			_ = f.Close()
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			prepare(t, filepath.Join(dir, FileName))
			got, err := Load(dir)
			if err == nil || got != nil {
				t.Fatalf("keine Meldung: %v, %v", got, err)
			}
			if !strings.Contains(err.Error(), "Gespeichert") {
				t.Errorf("Meldung nicht verständlich: %v", err)
			}
		})
	}
}

func TestSpeichernInFehlendenOrdnerMeldetFehler(t *testing.T) {
	if err := Save(filepath.Join(t.TempDir(), "gibt-es-nicht"), sample()); err == nil {
		t.Error("Speichern in einen fehlenden Ordner muss scheitern")
	}
	if err := Save(t.TempDir(), nil); err == nil {
		t.Error("Speichern ohne Ergebnis muss scheitern")
	}
}
