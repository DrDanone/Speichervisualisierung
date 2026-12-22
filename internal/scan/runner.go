package scan

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

// Status ist der Zustand für die Oberfläche.
type Status struct {
	Running   bool
	Current   *Result // letzter fertiger Stand oder nil
	LastError string  // Problem beim letzten Einlesen oder Speichern

	// Nur während eines Einlesens gefüllt.
	Disk    string    // Anzeigename der Platte, die gerade gelesen wird
	Files   int64     // bisher gezählte Dateien dieser Platte
	Bytes   int64     // bisher gezählte Bytes dieser Platte
	Started time.Time // Beginn des Einlesens
}

// Runner startet das Einlesen im Hintergrund, immer nur eines zugleich, und
// hält den letzten fertigen Stand. Ein abgebrochenes Einlesen überschreibt
// ihn nicht.
type Runner struct {
	ctx    context.Context // endet beim Herunterfahren und bricht das Einlesen ab
	disks  []config.Disk
	opts   Options
	save   func(*Result) error
	logger *slog.Logger

	mu      sync.Mutex
	running bool
	current *Result
	lastErr string
	wg      sync.WaitGroup

	cancel context.CancelFunc // bricht das laufende Einlesen ab
	// cancelled: Abbrechen wurde angenommen. saving: Das Ergebnis wird schon
	// gespeichert, Abbrechen käme zu spät.
	cancelled, saving bool
	disk              string
	files             int64
	bytes             int64
	started           time.Time
}

// NewRunner baut einen Runner. initial ist der beim Start geladene Stand
// (oder nil), loadErr ein Problem beim Laden, das die Seite zeigen soll.
func NewRunner(ctx context.Context, disks []config.Disk, opts Options, save func(*Result) error, logger *slog.Logger, initial *Result, loadErr error) *Runner {
	if logger == nil {
		logger = slog.Default()
	}
	r := &Runner{ctx: ctx, disks: disks, opts: opts, save: save, logger: logger, current: initial}
	if loadErr != nil {
		// Die genaue Ursache steht im Protokoll; auf der Seite ein deutscher Satz.
		r.lastErr = "Der gespeicherte Stand ließ sich nicht lesen. Bitte neu einlesen; Einzelheiten stehen im Protokoll."
	}
	return r
}

// Start beginnt ein Einlesen im Hintergrund. false heißt: Es läuft schon eines.
func (r *Runner) Start() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		return false
	}
	r.running = true
	r.cancelled, r.saving = false, false
	r.disk, r.files, r.bytes, r.started = "", 0, 0, time.Now()
	ctx, cancel := context.WithCancel(r.ctx)
	r.cancel = cancel
	r.wg.Add(1)
	go r.run(ctx, cancel, r.current)
	return true
}

// Cancel bricht das laufende Einlesen ab. false heißt: Es läuft keines, oder
// das fertige Ergebnis wird schon gespeichert.
func (r *Runner) Cancel() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running || r.saving {
		return false
	}
	r.cancelled = true
	r.cancel()
	return true
}

func (r *Runner) run(ctx context.Context, cancel context.CancelFunc, previous *Result) {
	defer r.wg.Done()
	defer cancel()
	opts := r.opts
	opts.DiskStarted = func(label string) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.disk, r.files, r.bytes = label, 0, 0
	}
	opts.Progress = func(files, bytes int64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.files, r.bytes = files, bytes
	}
	r.logger.Info("Einlesen beginnt", "platten", len(r.disks))
	res, err := ScanAll(ctx, r.disks, opts, previous)

	err = r.commit(err)

	var problem string
	switch {
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		r.logger.Info("Einlesen abgebrochen; der letzte fertige Stand bleibt")
		problem = "Das letzte Einlesen wurde abgebrochen."
	case err != nil:
		r.logger.Error("Einlesen gescheitert", "fehler", err)
		problem = "Das letzte Einlesen ist gescheitert. Einzelheiten stehen im Protokoll."
	default:
		for _, d := range res.Disks {
			r.logger.Info("Platte eingelesen", "name", d.Name, "belegt", d.Used, "frei", d.Free,
				"nicht_lesbar", d.Unreadable, "uebersprungen", d.SkippedCount, "hinweis", d.Error,
				"dauer", d.Finished.Sub(d.Started).String())
			if d.Cause != "" {
				r.logger.Warn("Ursache laut System", "name", d.Name, "fehler", d.Cause)
			}
			// Welche Ordner fehlen, hilft beim Abgleich mit ZimaOS.
			if len(d.UnreadableSample) > 0 {
				r.logger.Info("Nicht lesbar (Auswahl)", "name", d.Name, "pfade", d.UnreadableSample)
			}
			if len(d.ReadErrorSample) > 0 {
				r.logger.Warn("Lesefehler der Platte (Auswahl)", "name", d.Name, "anzahl", d.ReadErrors, "pfade", d.ReadErrorSample)
			}
			if len(d.Skipped) > 0 {
				r.logger.Info("Übersprungen, andere Platte oder doppelt eingebunden (Auswahl)", "name", d.Name, "pfade", d.Skipped)
			}
		}
		if saveErr := r.save(res); saveErr != nil {
			r.logger.Error("Stand lässt sich nicht speichern", "fehler", saveErr)
			problem = "Das Ergebnis ließ sich nicht speichern. Einzelheiten stehen im Protokoll."
		}
		r.logger.Info("Einlesen fertig", "dauer", res.Finished.Sub(res.Started).String())
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		r.current = res
	}
	r.lastErr = problem
	r.running = false
}

// commit entscheidet unter der Sperre, ob das Ergebnis gilt: Ein angenommener
// Abbruch verwirft es, ein späterer wird abgelehnt.
func (r *Runner) commit(err error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil && r.cancelled {
		err = context.Canceled
	}
	r.saving = err == nil
	return err
}

// Status liefert den aktuellen Zustand.
func (r *Runner) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	status := Status{Running: r.running, Current: r.current, LastError: r.lastErr}
	if r.running {
		status.Disk, status.Files, status.Bytes, status.Started = r.disk, r.files, r.bytes, r.started
	}
	return status
}

// Wait wartet, bis ein laufendes Einlesen zu Ende ist.
func (r *Runner) Wait() {
	r.wg.Wait()
}
