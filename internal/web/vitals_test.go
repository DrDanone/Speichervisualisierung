package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/scan"
	"github.com/drdanone/speichervisualisierung/internal/vitals"
)

func vitalsPage(t *testing.T, info vitals.Info, target string) string {
	t.Helper()
	handler := newTestServer(t, Options{
		Scanner: &fakeScanner{status: scan.Status{Current: &scan.Result{Disks: []*scan.DiskResult{sample()}}}},
		Disks:   []config.Disk{{Name: "a", Path: "/platten/a"}},
		Now:     func() time.Time { return time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC) },
		Vitals: func(path string) vitals.Info {
			if path != "/platten/a" {
				t.Errorf("Pfad %q", path)
			}
			return info
		},
	})
	rec := get(t, handler, http.MethodGet, target)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d", rec.Code)
	}
	return rec.Body.String()
}

func ptr[T any](v T) *T { return &v }

func TestKarteZeigtVitaldaten(t *testing.T) {
	info := vitals.Info{
		Connection: vitals.USB, SpeedMbit: 10000,
		Temperature: ptr(36), Healthy: ptr(true), Hours: ptr(int64(12345)), WearPercent: ptr(7),
		Measured: time.Date(2026, 12, 23, 11, 58, 0, 0, time.UTC),
	}
	for _, target := range []string{"/", "/platte/a"} {
		page := vitalsPage(t, info, target)
		for _, want := range []string{"<dd>USB (10 Gbit/s)</dd>", "<dd>36 °C</dd>", "<dd>gesund</dd>", "<dd>noch 93 %</dd>", "<dd>12.345</dd>"} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: %q fehlt", target, want)
			}
		}
		for _, bad := range []string{"Messwerte vom", `class="alert health"`} {
			if strings.Contains(page, bad) {
				t.Errorf("%s: %q zu viel", target, bad)
			}
		}
	}
}

func TestKarteWarntBeiFehlernUndAltenWerten(t *testing.T) {
	page := vitalsPage(t, vitals.Info{
		Healthy: ptr(false), WearPercent: ptr(104), Temperature: ptr(30), Reallocated: 8, Pending: 2,
		Measured: time.Date(2026, 12, 22, 3, 0, 0, 0, time.UTC),
	}, "/platte/a")
	for _, want := range []string{"meldet selbst einen Fehler", "noch 0 %", "fast aufgebraucht",
		"ersetzt hat: 8", "nicht lesen ließen: 2", "Messwerte vom 22.12.2026"} {
		if !strings.Contains(page, want) {
			t.Errorf("%q fehlt", want)
		}
	}
}

func TestKarteOhneVitaldaten(t *testing.T) {
	if page := vitalsPage(t, vitals.Info{}, "/"); strings.Contains(page, `class="facts"`) {
		t.Error("leere Vitaldaten werden angezeigt")
	}
}

func TestKarteBeiUnlesbarenStellen(t *testing.T) {
	page := vitalsPage(t, vitals.Info{Healthy: ptr(true), Pending: 24,
		Measured: time.Date(2026, 12, 23, 11, 58, 0, 0, time.UTC)}, "/platte/a")
	for _, want := range []string{"<dd>meldet keinen Ausfall</dd>", "Daten sichern und die Platte beobachten"} {
		if !strings.Contains(page, want) {
			t.Errorf("%q fehlt", want)
		}
	}
	if strings.Contains(page, "<dd>gesund</dd>") {
		t.Error("„gesund“ trotz unlesbarer Stellen")
	}
}

func TestKarteBeiGescheiterterUndFehlenderMessung(t *testing.T) {
	failed := vitalsPage(t, vitals.Info{Connection: vitals.USB, Failed: true}, "/platte/a")
	if !strings.Contains(failed, "nicht geantwortet") || strings.Contains(failed, "Keine Messwerte") {
		t.Error("gescheiterte Messung falsch angezeigt")
	}
	missing := vitalsPage(t, vitals.Info{Connection: vitals.USB}, "/platte/a")
	if !strings.Contains(missing, "Keine Messwerte") {
		t.Error("Hinweis auf fehlende Messwerte fehlt")
	}
}
