package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func readDisk(name string, total, used int64) *scan.DiskResult {
	return &scan.DiskResult{Name: name, Label: strings.ToUpper(name), Total: total, Used: used, Free: total - used,
		Tree: &scan.Node{Name: name}}
}

func page(t *testing.T, path string, disks ...*scan.DiskResult) string {
	t.Helper()
	fake := &fakeScanner{status: scan.Status{Current: &scan.Result{Disks: disks}}}
	return get(t, newTestServer(t, Options{Scanner: fake}), http.MethodGet, path).Body.String()
}

func contains(t *testing.T, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("Die Seite enthält %q nicht", want)
		}
	}
}

func TestGesamtbalken(t *testing.T) {
	const tb = 1_000_000_000_000
	body := page(t, "/", readDisk("a", 10*tb, 9*tb), readDisk("b", 8*tb, 3*tb+300_000_000_000))
	contains(t, body, "12,3 TB von 18,0 TB belegt · 5,7 TB frei (32 %)",
		"A: 9,0 TB belegt", "B: 3,3 TB belegt",
		`class="farbe0" x="0.000%" y="0" width="50.000%"`, `class="farbe1" x="50.000%"`, `role="meter"`)
	if strings.Contains(body, "style=") {
		t.Error("Eingebettete Gestaltung blockiert die Content-Security-Policy")
	}
}

func TestFastVollAbNeunzigProzent(t *testing.T) {
	for used, want := range map[int64]struct{ level, text string }{
		899: {"normal", "89 % belegt"},
		900: {"warnung", "90 % belegt, fast voll"},
		949: {"warnung", "94 % belegt, fast voll"},
		950: {"kritisch", "95 % belegt, fast voll"},
	} {
		body := page(t, "/", readDisk("a", 1000, used))
		contains(t, body, `class="`+want.level+`"`, want.text)
		if used < 900 && strings.Contains(body, "fast voll") {
			t.Error("Unter 90 % darf nicht „fast voll“ stehen")
		}
	}
}

func TestHinweisNurBeiNichtErreichbarerPlatte(t *testing.T) {
	for reason, unreachable := range map[string]bool{
		"": false, scan.ErrorReadErrors: false, scan.ErrorUnreachable: true, scan.ErrorSwapped: true,
	} {
		disk := readDisk("a", 1000, 500)
		disk.Error = reason
		body := page(t, "/", disk)
		for _, hint := range []string{"Platte war beim letzten Einlesen nicht erreichbar", restartHint} {
			if got := strings.Contains(body, hint); got != unreachable {
				t.Errorf("Fehler %q: Hinweis %q vorhanden = %v", reason, hint, got)
			}
		}
	}
}

func TestSeiteEinerPlatte(t *testing.T) {
	disk := readDisk("hdd1", 4_000_000_000_000, 1_000_000_000_000)
	disk.Label = "HDD <1>"
	contains(t, page(t, "/platte/hdd1", disk), "HDD &lt;1&gt;", "1,0 TB von 4,0 TB belegt · 3,0 TB frei", `href="/"`)

	handler := newTestServer(t, Options{Scanner: &fakeScanner{}})
	if code := get(t, handler, http.MethodGet, "/platte/hdd1").Code; code != http.StatusNotFound {
		t.Errorf("unbekannte Platte: %d statt 404", code)
	}
}

func overview(t *testing.T, res *scan.Result) (overviewJSON, string) {
	t.Helper()
	handler := newTestServer(t, Options{Scanner: &fakeScanner{status: scan.Status{Current: res}}})
	body := get(t, handler, http.MethodGet, "/api/uebersicht").Body.String()
	var got overviewJSON
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	return got, body
}

func TestUebersichtOhneDaten(t *testing.T) {
	_, body := overview(t, nil)
	if want := `{"gesamt":0,"belegt":0,"frei":0,"platten":[]}`; strings.TrimSpace(body) != want {
		t.Errorf("Antwort %q statt %q", body, want)
	}
}

func TestUebersichtZaehltDoppelteNurEinmal(t *testing.T) {
	shared := readDisk("b", 1000, 400)
	shared.SharesSpaceWith = "a"
	got, body := overview(t, &scan.Result{Disks: []*scan.DiskResult{
		readDisk("a", 1000, 400), shared, {Name: "c", Label: "C", SameAs: "a"},
	}})
	if got.Total != 1000 || got.Used != 400 || got.Free != 600 || len(got.Disks) != 3 {
		t.Errorf("Antwort %+v", got)
	}
	contains(t, body, `"name":"c","label":"C","gesamt":0,"belegt":0,"frei":0,"nichtLesbar":0,"gleichWie":"a"`)
}
