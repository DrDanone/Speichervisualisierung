// Package web liefert die Seiten des Programms aus.
package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	siteFiles "github.com/drdanone/speichervisualisierung/web"
)

// Options sind die Angaben, die die Seiten brauchen.
type Options struct {
	Version  string   // laufende Fassung, zum Beispiel pr-12 oder v0.1.0
	Problems []string // Probleme mit den Einstellungen, für die Startseite
	Logger   *slog.Logger
}

type server struct {
	opts  Options
	index *template.Template
	files fs.FS
}

// New baut den Webserver. Fehler entstehen nur, wenn die eingebetteten
// Dateien unbrauchbar sind (also nur bei einem Fehler im Bau).
func New(opts Options) (http.Handler, error) {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	tmpl, err := template.ParseFS(siteFiles.Files, "index.html")
	if err != nil {
		return nil, fmt.Errorf("Seite index.html laden: %w", err)
	}
	s := &server{opts: opts, index: tmpl, files: siteFiles.Files}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", handleHealth)
	for path, contentType := range map[string]string{
		"/logo.svg":  "image/svg+xml",
		"/style.css": "text/css; charset=utf-8",
		"/app.js":    "text/javascript; charset=utf-8",
	} {
		if err := s.addStatic(mux, path, contentType); err != nil {
			return nil, err
		}
	}
	return secure(mux), nil
}

// secure setzt auf jede Antwort die Schutz-Kopfzeilen: Die Seite lädt nichts
// von außen und führt keinen eingeschleusten Code aus, und der Browser
// rät nicht selbst, was eine Datei ist.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	var buf bytes.Buffer
	data := struct {
		Version  string
		Problems []string
	}{s.opts.Version, s.opts.Problems}
	if err := s.index.Execute(&buf, data); err != nil {
		s.opts.Logger.Error("Die Startseite lässt sich nicht erzeugen", "fehler", err)
		http.Error(w, "Interner Fehler", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

// addStatic liest eine eingebettete Datei einmal ein und liefert sie aus.
func (s *server) addStatic(mux *http.ServeMux, urlPath, contentType string) error {
	content, err := fs.ReadFile(s.files, urlPath[1:])
	if err != nil {
		return fmt.Errorf("eingebettete Datei %s laden: %w", urlPath, err)
	}
	mux.HandleFunc("GET "+urlPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(content)
	})
	return nil
}
