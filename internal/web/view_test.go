package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func TestFormatSize(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{0, "0 Bytes"},
		{999, "999 Bytes"},
		{1000, "1,0 kB"},
		{1_500_000, "1,5 MB"},
		{123_456_789, "123,5 MB"},
		{999_949_999, "999,9 MB"},
		{999_950_000, "1,0 GB"},
		{1_180_000_000_000, "1,2 TB"},
		{2_815_456_514_048, "2,8 TB"},
		{4_000_786_976_768, "4,0 TB"},
		{10_000_000_000_000, "10,0 TB"},
		{1_000_000_000_000_000, "1,0 PB"},
		{-1_500_000, "-1,5 MB"},
	}
	for _, c := range cases {
		if got := formatSize(c.bytes); got != c.want {
			t.Errorf("formatSize(%d) = %q statt %q", c.bytes, got, c.want)
		}
	}
}

func TestFormatTime(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = berlin
	t.Cleanup(func() { time.Local = old })

	if got := formatTime(time.Date(2026, 12, 21, 2, 12, 0, 0, time.UTC)); got != "21.12.2026, 03:12 Uhr" {
		t.Errorf("Winterzeit: %q", got)
	}
	if got := formatTime(time.Date(2026, 7, 1, 22, 5, 0, 0, time.UTC)); got != "02.07.2026, 00:05 Uhr" {
		t.Errorf("Sommerzeit: %q", got)
	}
	if got := formatTime(time.Time{}); got != missing {
		t.Errorf("ohne Zeit: %q", got)
	}
}

// fakeScanner ersetzt scan.Runner in den Tests.
type fakeScanner struct {
	mu        sync.Mutex
	status    scan.Status
	started   int
	cancelled int
}

func (f *fakeScanner) Start() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started++
	return true
}

func (f *fakeScanner) Cancel() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled++
	return f.status.Running
}

func (f *fakeScanner) Status() scan.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func sampleResult() *scan.Result {
	when := time.Date(2026, 12, 21, 2, 12, 0, 0, time.UTC)
	return &scan.Result{Format: scan.FormatVersion, Disks: []*scan.DiskResult{
		{Name: "hdd1", Label: "HDD 1", Total: 4_000_786_976_768, Used: 1_182_763_479_040, Free: 2_815_456_514_048,
			Tree: &scan.Node{Name: "HDD 1"}, Unreadable: 3, ReadErrors: 2, SkippedCount: 120, Skipped: make([]string, 100), Finished: when},
		{Name: "hdd2", Label: "HDD <2>", SameAs: "hdd1", Finished: when},
		{Name: "hdd3", Label: "HDD 3", Error: scan.ErrorUnreachable, Finished: when},
		{Name: "hdd4", Label: "HDD 4", Total: 2_000_000_000, Used: 1_000_000_000, Free: 1_000_000_000,
			Tree: &scan.Node{Name: "HDD 4"}, SharesSpaceWith: "hdd1", Finished: when},
		{Name: "hdd5", Label: "HDD 5", Total: 3_000_000_000, Used: 1_000_000_000, Free: 2_000_000_000,
			Tree: &scan.Node{Name: "HDD 5"}, Error: scan.ErrorUnreachable, Finished: when},
	}}
}

func TestStartseiteZeigtPlatten(t *testing.T) {
	berlin, _ := time.LoadLocation("Europe/Berlin")
	old := time.Local
	time.Local = berlin
	t.Cleanup(func() { time.Local = old })

	fake := &fakeScanner{status: scan.Status{Current: sampleResult()}}
	handler := newTestServer(t, Options{Version: "pr-1", Scanner: fake})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	for _, want := range []string{
		"HDD 1", "1,2 TB", "2,8 TB", "4,0 TB", "21.12.2026, 03:12 Uhr",
		"In 3 Ordnern durfte das Programm nicht lesen",
		"120 Ordner übersprungen",
		"2 Lesefehler beim Einlesen",
		"HDD &lt;2&gt;", "liegt auf derselben Platte wie HDD 1",
		"HDD 3", `href="/platte/hdd3"`,
		"teilt sich den Platz mit HDD 1",
		"Platte war beim letzten Einlesen nicht erreichbar", "Die Zahlen zeigen den Stand vom 21.12.2026, 03:12 Uhr.",
		`action="/api/einlesen"`, "Jetzt neu einlesen",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Die Startseite enthält %q nicht", want)
		}
	}
	if strings.Contains(body, "Noch keine Daten eingelesen.") {
		t.Error("Mit Daten soll nicht „Noch keine Daten“ stehen")
	}
	if strings.Contains(body, "HDD <2>") {
		t.Error("Anzeigename wurde nicht entschärft")
	}
	if strings.Contains(body, `http-equiv="refresh"`) {
		t.Error("Ohne laufendes Einlesen soll die Seite sich nicht neu laden")
	}
}

func TestStartseiteOhneDatenMitKnopf(t *testing.T) {
	handler := newTestServer(t, Options{Scanner: &fakeScanner{}})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	for _, want := range []string{"Noch keine Daten eingelesen.", "Jetzt neu einlesen"} {
		if !strings.Contains(body, want) {
			t.Errorf("Die Startseite enthält %q nicht", want)
		}
	}
}

func TestStartseiteWaehrendDesEinlesens(t *testing.T) {
	fake := &fakeScanner{status: scan.Status{Running: true, LastError: "Das letzte Einlesen wurde abgebrochen."}}
	body := get(t, newTestServer(t, Options{Scanner: fake}), http.MethodGet, "/").Body.String()
	for _, want := range []string{"Es wird gerade eingelesen.", `action="/api/abbrechen"`, `<noscript><meta http-equiv="refresh"`, "Das letzte Einlesen wurde abgebrochen."} {
		if !strings.Contains(body, want) {
			t.Errorf("Die Startseite enthält %q nicht", want)
		}
	}
	if strings.Contains(body, "Jetzt neu einlesen") {
		t.Error("Während des Einlesens soll kein Knopf zum Starten da sein")
	}
}

func post(handler http.Handler, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://speicher.local:9101/api/einlesen", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestEinlesenStarten(t *testing.T) {
	cases := map[string]map[string]string{
		"ohne Kopfzeilen (wget auf dem Server)": nil,
		"aus der eigenen Seite":                 {"Sec-Fetch-Site": "same-origin", "Origin": "http://speicher.local:9101"},
		"eigene Adresse ohne Sec-Fetch-Site":    {"Origin": "http://speicher.local:9101"},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeScanner{}
			browser := map[string]string{"Accept": "text/html,*/*"}
			for k, v := range headers {
				browser[k] = v
			}
			rec := post(newTestServer(t, Options{Scanner: fake}), browser)
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
				t.Errorf("Antwort %d nach %q statt 303 nach /", rec.Code, rec.Header().Get("Location"))
			}
			if fake.started != 1 {
				t.Errorf("%d Starts statt 1", fake.started)
			}
		})
	}
}

func TestEinlesenVonFremderSeiteAbgelehnt(t *testing.T) {
	cases := map[string]map[string]string{
		"fremder Origin":         {"Origin": "http://boese.example"},
		"Sec-Fetch-Site fremd":   {"Sec-Fetch-Site": "cross-site", "Origin": "http://boese.example"},
		"Sec-Fetch-Site nebenan": {"Sec-Fetch-Site": "same-site"},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeScanner{}
			rec := post(newTestServer(t, Options{Scanner: fake}), headers)
			if rec.Code != http.StatusForbidden {
				t.Errorf("Antwort %d statt 403", rec.Code)
			}
			if fake.started != 0 {
				t.Error("Das Einlesen wurde trotzdem gestartet")
			}
		})
	}
}

func TestEinlesenOhneScanner(t *testing.T) {
	if rec := post(newTestServer(t, Options{}), nil); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("Antwort %d statt 503", rec.Code)
	}
}
