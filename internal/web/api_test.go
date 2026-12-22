package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func call(handler http.Handler, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://speicher.local:9101"+path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// busyScanner lehnt jeden Start ab, weil schon ein Einlesen läuft.
type busyScanner struct{ fakeScanner }

func (*busyScanner) Start() bool { return false }

// wget in grundstand.sh darf keine Weiterleitung bekommen: Es würde ihr mit
// POST folgen und an „405“ scheitern.
func TestAufrufOhneBrowserBekommtKeineWeiterleitung(t *testing.T) {
	rec := call(newTestServer(t, Options{Scanner: &fakeScanner{}}), "/api/einlesen", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Location") != "" {
		t.Errorf("Antwort %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestZweiterStartWirdMitMeldungAbgelehnt(t *testing.T) {
	handler := newTestServer(t, Options{Scanner: &busyScanner{}})
	rec := call(handler, "/api/einlesen", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Es wird gerade eingelesen.") {
		t.Errorf("Antwort %d %q", rec.Code, rec.Body.String())
	}
}

func TestAbbrechen(t *testing.T) {
	fake := &fakeScanner{status: scan.Status{Running: true}}
	handler := newTestServer(t, Options{Scanner: fake})
	rec := call(handler, "/api/abbrechen", map[string]string{"Accept": "text/html", "Origin": "http://speicher.local:9101"})
	if rec.Code != http.StatusSeeOther || fake.cancelled != 1 {
		t.Errorf("Antwort %d, %d Abbrüche", rec.Code, fake.cancelled)
	}
	idle := newTestServer(t, Options{Scanner: &fakeScanner{}})
	if rec := call(idle, "/api/abbrechen", nil); rec.Code != http.StatusConflict {
		t.Errorf("ohne laufendes Einlesen: %d", rec.Code)
	}
}

func TestAbbrechenVonFremderSeiteAbgelehnt(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"fremder Origin":       {"Origin": "http://boese.example"},
		"Sec-Fetch-Site fremd": {"Sec-Fetch-Site": "cross-site"},
	} {
		fake := &fakeScanner{status: scan.Status{Running: true}}
		rec := call(newTestServer(t, Options{Scanner: fake}), "/api/abbrechen", headers)
		if rec.Code != http.StatusForbidden || fake.cancelled != 0 {
			t.Errorf("%s: Antwort %d, %d Abbrüche", name, rec.Code, fake.cancelled)
		}
	}
}

func status(t *testing.T, st scan.Status) map[string]any {
	t.Helper()
	rec := get(t, newTestServer(t, Options{Scanner: &fakeScanner{status: st}}), http.MethodGet, "/api/status")
	if rec.Code != http.StatusOK {
		t.Fatalf("Antwort %d", rec.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestStatusWaehrendDesEinlesens(t *testing.T) {
	got := status(t, scan.Status{Running: true, Disk: "HDD 1", Files: 1_234_000, Bytes: 3_400_000_000_000,
		Started: time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC), Current: sampleResult()})
	for key, want := range map[string]any{
		"laeuft": true, "platte": "HDD 1", "dateien": float64(1_234_000), "bytes": float64(3_400_000_000_000),
		"gestartet": "2026-12-21T02:00:00Z", "letzterStand": "2026-12-21T02:12:00Z", "letzterFehler": "",
		"fortschritt": "HDD 1: 1,2 Mio. Dateien, 3,4 TB gelesen",
	} {
		if got[key] != want {
			t.Errorf("%s = %v statt %v", key, got[key], want)
		}
	}
}

func TestStatusOhneDaten(t *testing.T) {
	got := status(t, scan.Status{})
	if got["laeuft"] != false || got["gestartet"] != "" || got["letzterStand"] != "" {
		t.Errorf("unerwartet: %v", got)
	}
}

func TestStandUndNaechstesEinlesen(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = berlin
	t.Cleanup(func() { time.Local = old })

	now := time.Date(2026, 12, 21, 10, 0, 0, 0, berlin)
	handler := newTestServer(t, Options{
		Scanner:  &fakeScanner{status: scan.Status{Current: sampleResult()}},
		Now:      func() time.Time { return now },
		NextScan: func() time.Time { return time.Date(2026, 12, 22, 3, 0, 0, 0, berlin) },
	})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	for _, want := range []string{"Stand: Montag, 21.12.2026, 03:12 Uhr", "Nächstes Einlesen: morgen, 03:00 Uhr"} {
		if !strings.Contains(body, want) {
			t.Errorf("Die Startseite enthält %q nicht", want)
		}
	}
	if got := formatNext(now.Add(time.Hour), now); got != "heute, 11:00 Uhr" {
		t.Errorf("heute: %q", got)
	}
}

func TestFormatCount(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1.000", 123_456: "123.456", 1_200_000: "1,2 Mio."} {
		if got := formatCount(n); got != want {
			t.Errorf("formatCount(%d) = %q statt %q", n, got, want)
		}
	}
}
