package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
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
	want := "A › Filme › Neu +19,0 MB|B › Fotos -19,0 MB"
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
	if len(got.Lines) != 1 || got.Lines[0].Name != "A" || len(got.Changes) != 1 {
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

// historyServer liefert die Einträge wie history.LoadSince.
func historyServer(t *testing.T, entries []history.Entry, disks ...*scan.DiskResult) http.Handler {
	t.Helper()
	return newTestServer(t, Options{
		Scanner: &fakeScanner{status: scan.Status{Current: &scan.Result{Disks: disks}}},
		Now:     func() time.Time { return trendNow },
		History: func(since time.Time) ([]history.Entry, int, int, error) {
			var out []history.Entry
			for _, e := range entries {
				if !e.Time.Before(since) {
					out = append(out, e)
				}
			}
			return out, len(entries), 0, nil
		},
	})
}

func dayEntry(daysAgo int, disks ...history.Disk) history.Entry {
	return history.Entry{Time: trendNow.AddDate(0, 0, -daysAgo), Disks: disks}
}

func sums(line trendLine) []int64 {
	var out []int64
	for _, p := range line.Points {
		out = append(out, p.Used)
	}
	return out
}

func TestGesamtSpringtNichtWennPlatteAmAnfangFehlt(t *testing.T) {
	a := history.Disk{Name: "a", Used: 3_500_000_000}
	b := history.Disk{Name: "b", Used: 6_200_000_000}
	disks := []*scan.DiskResult{treeDisk("a", 1, folder("A", 1)), treeDisk("b", 1, folder("B", 1))}

	// b fehlt am Anfang der 30 Tage, war davor aber da: zählt mit.
	handler := historyServer(t, []history.Entry{dayEntry(40, a, b), dayEntry(25, a), dayEntry(1, a, b)}, disks...)
	got := trendAnswer(t, handler, "/api/verlauf?tage=30")
	if total := got.Lines[len(got.Lines)-1]; total.Name != "Gesamt" || !slices.Equal(sums(total), []int64{9_700_000_000, 9_700_000_000}) {
		t.Errorf("Gesamt: %+v", total)
	}
	if got.Since == "" || !strings.HasSuffix(got.Since, "kaum verändert.") {
		t.Errorf("Satz: %q", got.Since)
	}

	// b kommt neu dazu: Gesamt beginnt erst dann.
	handler = historyServer(t, []history.Entry{dayEntry(20, a), dayEntry(10, a, b), dayEntry(1, a, b)}, disks...)
	got = trendAnswer(t, handler, "/api/verlauf?tage=30")
	total := got.Lines[len(got.Lines)-1]
	if !slices.Equal(sums(total), []int64{9_700_000_000, 9_700_000_000}) || len(got.Notes) != 1 {
		t.Errorf("neue Platte: %+v, %v", total, got.Notes)
	}
}

func TestPlattentauschVerfaelschtTabelleUndSchaetzungNicht(t *testing.T) {
	disk := func(total, used int64, folders map[string]int64) history.Disk {
		return history.Disk{Name: "a", Total: total, Used: used, Folders: folders}
	}
	old := map[string]int64{"Alt": 3_700_000_000}
	var entries []history.Entry
	for d := 40; d > 10; d -= 5 {
		entries = append(entries, dayEntry(d, disk(4_000_000_000, 3_700_000_000, old)))
	}
	entries = append(entries,
		dayEntry(9, disk(10_000_000_000, 5_000_000_000, map[string]int64{"Medien": 5_000_000_000})),
		dayEntry(1, disk(10_000_000_000, 5_010_000_000, map[string]int64{"Medien": 5_010_000_000})))
	got := trendAnswer(t, historyServer(t, entries, treeDisk("a", 1, folder("A", 1))), "/api/verlauf")
	if len(got.Changes) != 1 || got.Changes[0].Folder != "A › Medien" || got.Changes[0].Text != "+10,0 MB" {
		t.Errorf("Tabelle: %+v", got.Changes)
	}
	if got.Forecast != "" { // erst 8 Tage seit dem Tausch
		t.Errorf("Schätzung: %q", got.Forecast)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "getauscht") {
		t.Errorf("Hinweis: %v", got.Notes)
	}
}
