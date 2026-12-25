// Package web liefert die Seiten des Programms aus.
package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/history"
	"github.com/drdanone/speichervisualisierung/internal/scan"
	"github.com/drdanone/speichervisualisierung/internal/vitals"
	siteFiles "github.com/drdanone/speichervisualisierung/web"
)

// Scanner startet und beendet das Einlesen und kennt den letzten fertigen Stand
// (scan.Runner).
type Scanner interface {
	Start() bool
	Cancel() bool
	Status() scan.Status
}

// Options sind die Angaben, die die Seiten brauchen.
type Options struct {
	Version  string   // laufende Fassung, zum Beispiel pr-12 oder v0.1.0
	Problems []string // Probleme mit den Einstellungen, für die Startseite
	Scanner  Scanner  // freiwillig; ohne ihn gibt es keine Daten und keinen Knopf
	// Für „Im Finder öffnen“ und „Pfad kopieren“, alle freiwillig.
	Disks       []config.Disk
	Shares      map[string]string // Containerpfad -> smb://-Adresse
	ServerPaths map[string]string // Containerpfad -> Ordner auf dem Server
	Logger      *slog.Logger
	// Vitals liest die Vitaldaten der Platte unter einem Pfad; freiwillig.
	Vitals   func(path string) vitals.Info
	NextScan func() time.Time // freiwillig: nächstes Einlesen nach Zeitplan
	Now      func() time.Time // Standard: time.Now
	// History liest den Verlauf ab since (history.LoadSince); freiwillig.
	History func(since time.Time) (entries []history.Entry, total, bad int, err error)
}

type server struct {
	opts  Options
	pages *template.Template
	files fs.FS
}

// New baut den Webserver. Fehler entstehen nur, wenn die eingebetteten
// Dateien unbrauchbar sind (also nur bei einem Fehler im Bau).
func New(opts Options) (http.Handler, error) {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	tmpl, err := template.ParseFS(siteFiles.Files, "index.html", "platte.html", "alle.html", "groesste.html", "teile.html")
	if err != nil {
		return nil, fmt.Errorf("Seiten laden: %w", err)
	}
	s := &server{opts: opts, pages: tmpl, files: siteFiles.Files}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /platte/{name}", s.handleDisk)
	mux.HandleFunc("GET /alle", s.handleAll)
	mux.HandleFunc("GET /api/uebersicht", s.handleOverview)
	mux.HandleFunc("GET /api/baum", s.handleTree)
	mux.HandleFunc("GET /api/verlauf", s.handleTrend)
	mux.HandleFunc("GET /groesste", s.handleLargestPage)
	mux.HandleFunc("GET /api/groesste", s.handleLargest)
	// Fremde Seiten dürfen das Einlesen nicht auslösen: Der Browser schickt
	// bei solchen Anfragen Sec-Fetch-Site bzw. Origin mit, dann gibt es 403.
	// Anfragen ohne diese Kopfzeilen (zum Beispiel wget auf dem Server) gehen durch.
	protection := http.NewCrossOriginProtection()
	mux.Handle("POST /api/einlesen", protection.Handler(http.HandlerFunc(s.handleScan)))
	mux.Handle("POST /api/abbrechen", protection.Handler(http.HandlerFunc(s.handleCancel)))
	mux.HandleFunc("GET /api/status", s.handleStatus)
	for path, contentType := range map[string]string{
		"/logo.svg":     "image/svg+xml",
		"/style.css":    "text/css; charset=utf-8",
		"/app.js":       "text/javascript; charset=utf-8",
		"/ring.js":      "text/javascript; charset=utf-8",
		"/ring-math.js": "text/javascript; charset=utf-8",
		"/buttons.js":   "text/javascript; charset=utf-8",
		"/list.js":      "text/javascript; charset=utf-8",
		"/list-math.js": "text/javascript; charset=utf-8",
		"/history.js":   "text/javascript; charset=utf-8",
		// Rechenteil der Verlaufsgrafik
		"/history-math.js": "text/javascript; charset=utf-8",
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
	data := indexData{Version: s.opts.Version, Problems: s.opts.Problems}
	if s.opts.Scanner != nil {
		status := s.opts.Scanner.Status()
		data.CanScan = true
		data.Running = status.Running
		data.Progress = formatProgress(status)
		data.Stand = formatStand(lastStand(status.Current))
		if s.opts.NextScan != nil {
			data.NextScan = formatNext(s.opts.NextScan(), s.opts.Now())
		}
		data.LastError = status.LastError
		data.Total = totalView(status.Current)
		data.Disks = diskCards(status.Current)
		s.addVitals(data.Disks)
	}
	s.render(w, http.StatusOK, "index.html", data)
}

// handleDisk zeigt die Seite einer einzelnen Platte.
func (s *server) handleDisk(w http.ResponseWriter, r *http.Request) {
	var cards []diskCard
	if s.opts.Scanner != nil {
		cards = diskCards(s.opts.Scanner.Status().Current)
		s.addVitals(cards)
	}
	for _, card := range cards {
		if card.Name == r.PathValue("name") {
			card.Link = "" // die Karte zeigt nicht auf sich selbst
			s.render(w, http.StatusOK, "platte.html", diskData{Version: s.opts.Version, Disk: card})
			return
		}
	}
	s.render(w, http.StatusNotFound, "platte.html", diskData{Version: s.opts.Version, Missing: true})
}

// handleAll zeigt die Ringgrafik über alle Platten.
func (s *server) handleAll(w http.ResponseWriter, _ *http.Request) {
	data := allData{Version: s.opts.Version}
	if s.opts.Scanner != nil {
		data.HasData = len(allSource(s.opts.Scanner.Status().Current).subs) > 0
	}
	s.render(w, http.StatusOK, "alle.html", data)
}

// render erzeugt die Seite erst vollständig, damit ein Fehler keine halbe
// Seite hinterlässt.
func (s *server) render(w http.ResponseWriter, code int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages.ExecuteTemplate(&buf, page, data); err != nil {
		s.opts.Logger.Error("Die Seite lässt sich nicht erzeugen", "seite", page, "fehler", err)
		http.Error(w, "Interner Fehler", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(buf.Bytes())
}

// handleScan startet ein Einlesen. Läuft schon eines, wird das zweite
// abgelehnt.
func (s *server) handleScan(w http.ResponseWriter, r *http.Request) {
	if s.opts.Scanner == nil {
		http.Error(w, "Einlesen ist nicht eingerichtet", http.StatusServiceUnavailable)
		return
	}
	if !s.opts.Scanner.Start() {
		s.opts.Logger.Info("Einlesen läuft schon; kein zweites gestartet")
		answer(w, r, http.StatusConflict, "Es wird gerade eingelesen.")
		return
	}
	s.opts.Logger.Info("Einlesen von Hand gestartet")
	answer(w, r, http.StatusOK, "Das Einlesen hat begonnen.")
}

// handleCancel bricht das laufende Einlesen ab.
func (s *server) handleCancel(w http.ResponseWriter, r *http.Request) {
	if s.opts.Scanner == nil {
		http.Error(w, "Einlesen ist nicht eingerichtet", http.StatusServiceUnavailable)
		return
	}
	if !s.opts.Scanner.Cancel() {
		answer(w, r, http.StatusConflict, "Es läuft kein Einlesen.")
		return
	}
	s.opts.Logger.Info("Einlesen von Hand abgebrochen")
	answer(w, r, http.StatusOK, "Das Einlesen wird abgebrochen.")
}

// answer schickt den Browser zurück zur Startseite, die den Zustand zeigt.
// Andere Aufrufer (wget in grundstand.sh) bekommen eine kurze Antwort: wget
// würde der Weiterleitung mit POST folgen und an „405“ scheitern.
func answer(w http.ResponseWriter, r *http.Request, code int, message string) {
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	_, _ = fmt.Fprintln(w, message)
}

// statusJSON ist die Antwort von GET /api/status.
type statusJSON struct {
	Running   bool   `json:"laeuft"`
	Disk      string `json:"platte"`
	Files     int64  `json:"dateien"`
	Bytes     int64  `json:"bytes"`
	Started   string `json:"gestartet"`
	LastStand string `json:"letzterStand"`
	LastError string `json:"letzterFehler"`
	Progress  string `json:"fortschritt"` // fertiger Satz für die Seite
}

func (s *server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	var status scan.Status
	if s.opts.Scanner != nil {
		status = s.opts.Scanner.Status()
	}
	stamp := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format(time.RFC3339)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	err := json.NewEncoder(w).Encode(statusJSON{
		Running: status.Running, Disk: status.Disk, Files: status.Files, Bytes: status.Bytes,
		Started: stamp(status.Started), LastStand: stamp(lastStand(status.Current)),
		LastError: status.LastError, Progress: formatProgress(status),
	})
	if err != nil {
		s.opts.Logger.Warn("Zustand lässt sich nicht senden", "fehler", err)
	}
}

// overviewJSON ist die Antwort von GET /api/uebersicht; Größen in Bytes.
type overviewJSON struct {
	Total int64          `json:"gesamt"`
	Used  int64          `json:"belegt"`
	Free  int64          `json:"frei"`
	Disks []overviewDisk `json:"platten"`
}

type overviewDisk struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Total      int64  `json:"gesamt"`
	Used       int64  `json:"belegt"`
	Free       int64  `json:"frei"`
	Unreadable int64  `json:"nichtLesbar"`
	SameAs     string `json:"gleichWie"`
	// Ohne die beiden ergäben die Einzelwerte scheinbar mehr als die Summe,
	// und ein alter Stand sähe aktuell aus.
	SharesSpaceWith string `json:"teiltPlatzMit"`
	Unreachable     bool   `json:"nichtErreichbar"`
}

func (s *server) handleOverview(w http.ResponseWriter, _ *http.Request) {
	var res *scan.Result
	if s.opts.Scanner != nil {
		res = s.opts.Scanner.Status().Current
	}
	sum := scan.Summarize(res)
	out := overviewJSON{Total: sum.Total, Used: sum.Used, Free: sum.Free, Disks: []overviewDisk{}}
	if res != nil {
		for _, d := range res.Disks {
			out.Disks = append(out.Disks, overviewDisk{Name: d.Name, Label: d.Label, Total: d.Total,
				Used: d.Used, Free: d.Free, Unreadable: d.Unreadable, SameAs: d.SameAs,
				SharesSpaceWith: d.SharesSpaceWith, Unreachable: d.Unreachable()})
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		s.opts.Logger.Warn("Übersicht lässt sich nicht senden", "fehler", err)
	}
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
