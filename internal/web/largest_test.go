package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func largestServer(t *testing.T) http.Handler {
	t.Helper()
	when := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	a := treeDisk("a", 100, folder("A", 100, folder("Filme", 80, folder("2024", 60))))
	a.TopFiles = []scan.FileEntry{{Path: "Filme/2024/x.mkv", Size: 60, ModTime: when}, {Path: "oben.txt", Size: 5}}
	b := treeDisk("b", 100, folder("B", 100, folder("Fotos", 70)))
	b.TopFiles = []scan.FileEntry{{Path: "Fotos/y.jpg", Size: 30}}
	b.SharesSpaceWith = "a"
	res := &scan.Result{Disks: []*scan.DiskResult{a, b, {Name: "c", SameAs: "a"}}}
	return newTestServer(t, Options{
		Scanner:     &fakeScanner{status: scan.Status{Current: res}},
		Disks:       []config.Disk{{Name: "a", Path: "/platten/a"}, {Name: "b", Path: "/platten/b"}},
		Shares:      map[string]string{"/platten/a": "smb://server/A"},
		ServerPaths: map[string]string{"/platten/a": "/media/A"},
	})
}

func largestAnswer(t *testing.T, handler http.Handler, target string) largestJSON {
	t.Helper()
	rec := get(t, handler, http.MethodGet, target)
	var got largestJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Status %d, %v: %s", rec.Code, err, rec.Body.String())
	}
	return got
}

func TestGroessteDateienAllePlatten(t *testing.T) {
	got := largestAnswer(t, largestServer(t), "/api/groesste?art=dateien&platte=alle")
	if len(got.Entries) != 3 {
		t.Fatalf("Einträge: %+v", got.Entries)
	}
	first := got.Entries[0]
	want := largestEntry{Name: "x.mkv", Folder: "Filme/2024", Disk: "a", DiskLabel: first.DiskLabel, Size: 60,
		Changed: first.Changed, ChangedText: "04.03.2026, 12:00 Uhr", GraphPath: "Filme/2024",
		Finder: "smb://server/A/Filme/2024", ServerPath: "/media/A/Filme/2024"}
	if first != want || first.Changed == 0 {
		t.Errorf("erster Eintrag: %+v", first)
	}
	if second := got.Entries[1]; second.Disk != "b" || second.Finder != "" {
		t.Errorf("zweiter Eintrag: %+v", second)
	}
	if last := got.Entries[2]; last.Folder != "" || last.GraphPath != "" || last.ChangedText != "" {
		t.Errorf("Datei in der Plattenwurzel: %+v", last)
	}
}

func TestGroessteOrdnerEinerPlatte(t *testing.T) {
	got := largestAnswer(t, largestServer(t), "/api/groesste?art=ordner&platte=a")
	if len(got.Entries) != 1 {
		t.Fatalf("Einträge: %+v", got.Entries)
	}
	e := got.Entries[0]
	if e.Name != "2024" || e.Folder != "Filme" || e.GraphPath != "Filme/2024" || e.Size != 60 ||
		e.Finder != "smb://server/A/Filme/2024" {
		t.Errorf("Eintrag: %+v", e)
	}
}

func TestGroessteFalscheAnfragen(t *testing.T) {
	handler := largestServer(t)
	for target, code := range map[string]int{
		"/api/groesste?art=alles":           http.StatusBadRequest,
		"/api/groesste?platte=gibtsnicht":   http.StatusNotFound,
		"/api/groesste?platte=c":            http.StatusNotFound,
		"/api/groesste":                     http.StatusOK,
		"/api/groesste?art=ordner&platte=b": http.StatusOK,
	} {
		if rec := get(t, handler, http.MethodGet, target); rec.Code != code {
			t.Errorf("%s: Status %d, erwartet %d", target, rec.Code, code)
		}
	}
	empty := newTestServer(t, Options{})
	if rec := get(t, empty, http.MethodGet, "/api/groesste"); rec.Code != http.StatusNotFound {
		t.Errorf("ohne Daten: Status %d", rec.Code)
	}
}

func TestGroessteSeiteUndVerweis(t *testing.T) {
	handler := largestServer(t)
	for target, want := range map[string]string{
		"/groesste": `<option value="a">`,
		"/":         `href="/groesste"`,
	} {
		if body := get(t, handler, http.MethodGet, target).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s enthält %q nicht", target, want)
		}
	}
	body := get(t, newTestServer(t, Options{}), http.MethodGet, "/groesste").Body.String()
	if !strings.Contains(body, "Noch keine Daten eingelesen.") {
		t.Error("ohne Daten fehlt der Hinweis")
	}
}

func TestGroessteNenntStandUndFehlendePlatten(t *testing.T) {
	a := treeDisk("a", 100, folder("A", 100, folder("x", 40)))
	a.Finished = time.Date(2026, 3, 4, 4, 40, 0, 0, time.Local)
	never := &scan.DiskResult{Name: "n", Label: "Neu", Error: scan.ErrorUnreachable}
	handler := newTestServer(t, Options{Scanner: &fakeScanner{status: scan.Status{
		Current: &scan.Result{Disks: []*scan.DiskResult{a, never}}}}})
	for _, kind := range []string{"dateien", "ordner"} {
		got := largestAnswer(t, handler, "/api/groesste?art="+kind)
		if got.Stand != "04.03.2026, 04:40 Uhr" {
			t.Errorf("%s: Stand %q", kind, got.Stand)
		}
		if len(got.Notes) != 1 || !strings.HasPrefix(got.Notes[0], "Neu fehlt") {
			t.Errorf("%s: Hinweise %q", kind, got.Notes)
		}
	}
}
