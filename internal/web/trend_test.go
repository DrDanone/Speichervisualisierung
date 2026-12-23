package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/history"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

var trendNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.Local)

// trendServer hat zwei Platten; der Verlauf nennt Zeitpunkte in Tagen vor jetzt.
func trendServer(t *testing.T, bad int, daysAgo ...int) http.Handler {
	t.Helper()
	res := &scan.Result{Disks: []*scan.DiskResult{
		treeDisk("a", 500, folder("A", 500)),
		treeDisk("b", 100, folder("B", 100)),
	}}
	var entries []history.Entry
	for _, d := range daysAgo {
		grown := int64(100-d) * 1_000_000
		entries = append(entries, history.Entry{Time: trendNow.AddDate(0, 0, -d), Disks: []history.Disk{
			{Name: "a", Used: 400_000_000 + grown, Folders: map[string]int64{"Filme": 200_000_000 + grown, "Filme/Neu": grown, "Rauschen": int64(100 - d)}},
			{Name: "b", Used: 200_000_000 - grown, Folders: map[string]int64{"Fotos": 200_000_000 - grown}},
		}})
	}
	return newTestServer(t, Options{
		Scanner: &fakeScanner{status: scan.Status{Current: res}},
		Now:     func() time.Time { return trendNow },
		History: func(since time.Time) ([]history.Entry, int, int, error) {
			var out []history.Entry
			for _, e := range entries {
				if !e.Time.Before(since) {
					out = append(out, e)
				}
			}
			return out, len(entries), bad, nil
		},
	})
}

func trendAnswer(t *testing.T, handler http.Handler, target string) trendJSON {
	t.Helper()
	rec := get(t, handler, http.MethodGet, target)
	var got trendJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Status %d, %v: %s", rec.Code, err, rec.Body.String())
	}
	return got
}

func TestVerlaufAllerPlatten(t *testing.T) {
	got := trendAnswer(t, trendServer(t, 0, 60, 20, 1), "/api/verlauf?platte=alle&tage=30")
	if len(got.Lines) != 3 || got.Lines[2].Name != "Gesamt" || got.Lines[2].Color != "gesamt" || len(got.Lines[0].Points) != 2 {
		t.Fatalf("Linien: %+v", got.Lines)
	}
	var rows []string
	for _, c := range got.Changes {
		rows = append(rows, c.Folder+" "+c.Text)
	}
	want := "A › Filme +19,0 MB|A › Filme › Neu +19,0 MB|B › Fotos -19,0 MB"
	if strings.Join(rows, "|") != want {
		t.Errorf("Tabelle: %s", strings.Join(rows, "|"))
	}
	if len(got.Notes) != 0 || got.Period == "" {
		t.Errorf("Hinweise %v, Zeitraum %q", got.Notes, got.Period)
	}
}

func TestVerlaufSchaetzungUndEinePlatte(t *testing.T) {
	handler := trendServer(t, 0, 40, 20, 1)
	// Summe bleibt gleich (a wächst, b schrumpft): keine Schätzung.
	if got := trendAnswer(t, handler, "/api/verlauf"); got.Forecast != "" || got.Days != 90 {
		t.Errorf("Schätzung %q bei %d Tagen", got.Forecast, got.Days)
	}
	got := trendAnswer(t, handler, "/api/verlauf?platte=a&tage=365")
	if len(got.Lines) != 1 || got.Lines[0].Name != "A" || len(got.Changes) != 2 {
		t.Errorf("eine Platte: %+v %+v", got.Lines, got.Changes)
	}
}

func TestVerlaufHinweise(t *testing.T) {
	got := trendAnswer(t, trendServer(t, 0, 1), "/api/verlauf")
	if len(got.Lines) != 0 || len(got.Notes) != 1 || got.Notes[0] != firstScanHint {
		t.Errorf("ein Eintrag: %+v", got)
	}
	got = trendAnswer(t, trendServer(t, 0, 80, 70), "/api/verlauf?tage=30")
	if len(got.Lines) != 0 || len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "In diesem Zeitraum") {
		t.Errorf("nichts im Zeitraum: %+v", got)
	}
	got = trendAnswer(t, trendServer(t, 2, 5, 1), "/api/verlauf")
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "2 beschädigte") {
		t.Errorf("beschädigte Zeilen: %+v", got.Notes)
	}
}

func TestVerlaufFehler(t *testing.T) {
	handler := trendServer(t, 0, 5, 1)
	for target, code := range map[string]int{
		"/api/verlauf?tage=0":      http.StatusBadRequest,
		"/api/verlauf?tage=viele":  http.StatusBadRequest,
		"/api/verlauf?platte=gibt": http.StatusNotFound,
	} {
		if rec := get(t, handler, http.MethodGet, target); rec.Code != code {
			t.Errorf("%s: %d statt %d", target, rec.Code, code)
		}
	}
	broken := newTestServer(t, Options{History: func(time.Time) ([]history.Entry, int, int, error) {
		return nil, 0, 0, errors.New("kaputt")
	}})
	if rec := get(t, broken, http.MethodGet, "/api/verlauf"); rec.Code != http.StatusInternalServerError {
		t.Errorf("Lesefehler: %d", rec.Code)
	}
}

func TestSchaetzungstext(t *testing.T) {
	points := []history.Point{{Time: trendNow.AddDate(0, 0, -20), Used: 0}, {Time: trendNow, Used: 200}}
	for free, want := range map[int64]string{
		4262:      "in etwa 14 Monaten",
		100:       "in weniger als einem Monat",
		10_000_00: "",
	} {
		got := forecastText(points, free, trendNow)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("frei %d: %q", free, got)
		}
	}
}
