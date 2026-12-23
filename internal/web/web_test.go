package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	siteFiles "github.com/drdanone/speichervisualisierung/web"
)

func newTestServer(t *testing.T, opts Options) http.Handler {
	t.Helper()
	handler, err := New(opts)
	if err != nil {
		t.Fatalf("Server lässt sich nicht bauen: %v", err)
	}
	return handler
}

func get(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestSeitenAntworten(t *testing.T) {
	handler := newTestServer(t, Options{Version: "pr-12"})
	cases := []struct {
		path        string
		contentType string
	}{
		{"/", "text/html; charset=utf-8"},
		{"/logo.svg", "image/svg+xml"},
		{"/api/uebersicht", "application/json; charset=utf-8"},
		{"/healthz", "text/plain; charset=utf-8"},
		{"/style.css", "text/css; charset=utf-8"},
		{"/app.js", "text/javascript; charset=utf-8"},
		{"/history.js", "text/javascript; charset=utf-8"},
		{"/history-math.js", "text/javascript; charset=utf-8"},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			rec := get(t, handler, http.MethodGet, c.path)
			if rec.Code != http.StatusOK {
				t.Errorf("Status %d statt 200", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != c.contentType {
				t.Errorf("Inhaltstyp %q statt %q", got, c.contentType)
			}
		})
	}
}

func TestStartseiteInhalt(t *testing.T) {
	handler := newTestServer(t, Options{Version: "pr-12"})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	for _, want := range []string{"Speicher", "Noch keine Daten eingelesen.", "Fassung pr-12", `src="/logo.svg"`} {
		if !strings.Contains(body, want) {
			t.Errorf("Die Startseite enthält %q nicht", want)
		}
	}
}

func TestHealthzAntwort(t *testing.T) {
	handler := newTestServer(t, Options{})
	if body := get(t, handler, http.MethodGet, "/healthz").Body.String(); body != "ok" {
		t.Errorf("/healthz antwortet %q statt ok", body)
	}
}

func TestStartseiteZeigtProblemeUndEntschaerftSie(t *testing.T) {
	handler := newTestServer(t, Options{
		Version:  "lokal",
		Problems: []string{"PLATTEN ist leer", "<script>alert(1)</script>"},
	})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	if !strings.Contains(body, "PLATTEN ist leer") {
		t.Error("Das Problem steht nicht auf der Seite")
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("Text aus den Einstellungen wurde nicht entschärft")
	}
	if strings.Contains(body, "Noch keine Daten eingelesen.") {
		t.Error("Bei Problemen soll nicht „Noch keine Daten“ stehen")
	}
}

func TestSchutzKopfzeilenAufJederAntwort(t *testing.T) {
	handler := newTestServer(t, Options{})
	for _, path := range []string{"/", "/logo.svg", "/healthz", "/style.css", "/app.js", "/gibt-es-nicht"} {
		rec := get(t, handler, http.MethodGet, path)
		if got := rec.Header().Get("Content-Security-Policy"); got != "default-src 'self'" {
			t.Errorf("%s: Content-Security-Policy ist %q", path, got)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options ist %q", path, got)
		}
	}
}

func TestUnbekannteSeiteUndFalscheMethode(t *testing.T) {
	handler := newTestServer(t, Options{})
	if code := get(t, handler, http.MethodGet, "/gibt-es-nicht").Code; code != http.StatusNotFound {
		t.Errorf("unbekannte Seite: %d statt 404", code)
	}
	if code := get(t, handler, http.MethodPost, "/").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("POST auf /: %d statt 405", code)
	}
}

func TestStartseiteLaedtNichtsVonAussen(t *testing.T) {
	// Die Content-Security-Policy erlaubt nur die eigene Quelle; die Seite
	// darf deshalb weder eingebettete Skripte noch fremde Adressen enthalten.
	handler := newTestServer(t, Options{})
	body := get(t, handler, http.MethodGet, "/").Body.String()
	if strings.Contains(body, "http://") || strings.Contains(body, "https://") {
		t.Error("Die Startseite verweist auf eine fremde Adresse")
	}
	if strings.Contains(body, "<script>") || strings.Contains(body, "style=") {
		t.Error("Die Startseite enthält eingebetteten Code, den die Policy blockiert")
	}
}

func TestLogoIstKopieDerDateiImHauptordner(t *testing.T) {
	want, err := os.ReadFile("../../logo.svg")
	if err != nil {
		t.Fatalf("logo.svg im Hauptordner nicht lesbar: %v", err)
	}
	f, err := siteFiles.Files.Open("logo.svg")
	if err != nil {
		t.Fatalf("eingebettetes Logo nicht lesbar: %v", err)
	}
	defer f.Close()
	got, _ := io.ReadAll(f)
	if string(got) != string(want) {
		t.Error("web/logo.svg weicht von logo.svg ab: Beim Ändern des Logos beide Dateien aktualisieren")
	}
}
