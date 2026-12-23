// Das Programm „Speicher“ zeigt, wie voll die Festplatten des Servers sind.
// Es liest nur und ändert nichts.
//
// Aufruf:
//
//	speicher                       startet den Webserver
//	speicher healthcheck           Selbstprüfung für Docker (Ende 0 = gesund)
//	speicher schreibprobe <Pfad>   prüft, ob ein Ordner schreibgeschützt ist
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
	_ "time/tzdata" // Zeitzonen ins Programm einbauen: das Grundbild des Containers hat keine

	"github.com/drdanone/speichervisualisierung/internal/check"
	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/history"
	"github.com/drdanone/speichervisualisierung/internal/rights"
	"github.com/drdanone/speichervisualisierung/internal/scan"
	"github.com/drdanone/speichervisualisierung/internal/scheduler"
	"github.com/drdanone/speichervisualisierung/internal/store"
	"github.com/drdanone/speichervisualisierung/internal/vitals"
	"github.com/drdanone/speichervisualisierung/internal/web"
)

// version wird beim Bau gesetzt (-ldflags "-X main.version=pr-12").
var version = "entwicklung"

const shutdownTimeout = 10 * time.Second

func main() {
	args := os.Args[1:]
	// Nur der Webserver liest die Platten; die Hilfsbefehle brauchen keine
	// zusätzlichen Rechte.
	if len(args) == 0 {
		logRights(slog.New(slog.NewTextHandler(os.Stdout, nil)), rights.Restrict)
	}
	os.Exit(run(args, os.Getenv, os.Stdout, os.Stderr))
}

// logRights richtet die Rechte ein und sagt im Protokoll, was gilt.
func logRights(logger *slog.Logger, restrict func() (bool, error)) {
	readAll, err := restrict()
	switch {
	case err != nil:
		logger.Error("Gesperrte Ordner werden nicht mitgelesen", "fehler", err)
	case readAll:
		logger.Info("Gesperrte Ordner werden mitgelesen (nur Lesen)")
	default:
		logger.Info("Gesperrte Ordner werden nicht mitgelesen: Die Startbeschreibung vergibt das Leserecht nicht")
	}
}

func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "healthcheck":
			return healthcheck(getenv, stdout, stderr)
		case "schreibprobe":
			return schreibprobe(args[1:], stdout, stderr)
		default:
			fmt.Fprintf(stderr, "Unbekannter Befehl „%s“. Möglich sind: healthcheck, schreibprobe <Pfad>\n", args[0])
			return 2
		}
	}
	return serve(getenv, stdout)
}

func healthcheck(getenv func(string) string, stdout, stderr io.Writer) int {
	// Der Port kommt aus derselben Einstellung wie beim Start; ein
	// fehlerhafter Wert fällt wie dort auf 8080 zurück.
	cfg, _ := config.Load(getenv)
	url := "http://127.0.0.1:" + strconv.Itoa(cfg.Port) + "/healthz"
	if err := check.Health(check.HealthClient(), url); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "gesund")
	return 0
}

func schreibprobe(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Aufruf: speicher schreibprobe <Pfad>")
		return 2
	}
	if err := check.WriteProbe(args[0]); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "%s ist schreibgeschützt (schreibgeschütztes Dateisystem)\n", args[0])
	return 0
}

func serve(getenv func(string) string, logOut io.Writer) int {
	logger := slog.New(slog.NewTextHandler(logOut, nil))

	cfg, cfgErr := config.Load(getenv)
	var problems []string
	if cfgErr != nil {
		// Der Fehler fasst alle Probleme zusammen; jedes steht in einer Zeile.
		for _, p := range splitLines(cfgErr) {
			problems = append(problems, p)
			logger.Error("Einstellung fehlerhaft", "meldung", p)
		}
	}
	time.Local = cfg.Location

	logger.Info("Speicher startet",
		"fassung", version,
		"port", cfg.Port,
		"datenordner", cfg.DataDir,
		"platten", len(cfg.Disks),
		"freigaben", len(cfg.Shares),
		"einlesen_um", cfg.ScanAt,
		"zeitzone", cfg.Location.String(),
	)
	for _, d := range cfg.Disks {
		logger.Info("Platte eingetragen", "name", d.Name, "anzeigename", d.Label, "pfad", d.Path)
	}
	logScanPause(logger, cfg.ScanPause)

	// Endet bei SIGTERM (Herunterfahren des Containers); ein laufendes
	// Einlesen bricht dann ab.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Der letzte Stand ist nach einem Neustart sofort wieder zu sehen.
	initial, loadErr := store.Load(cfg.DataDir)
	switch {
	case loadErr != nil:
		logger.Error("Gespeicherter Stand nicht lesbar; bitte neu einlesen", "fehler", loadErr)
	case initial != nil:
		logger.Info("Gespeicherten Stand geladen", "stand", initial.Finished)
	}
	runner := scan.NewRunner(ctx, cfg.Disks, scan.Options{Pause: cfg.ScanPause},
		func(res *scan.Result) error { return saveResult(cfg.DataDir, res, logger) },
		logger, initial, loadErr)

	schedule := scheduleOptions(cfg, initial, runner.Start, logger)
	nextScan := func() time.Time {
		next, err := scheduler.NextRun(time.Now(), cfg.ScanAt, cfg.Location)
		if err != nil {
			return time.Time{} // nicht möglich: config prüft die Uhrzeit
		}
		return next
	}

	reader := vitals.Reader{Sys: "/sys", MountInfo: "/proc/self/mountinfo", Dir: cfg.VitalsDir}
	handler, err := web.New(web.Options{Version: version, Problems: problems, Scanner: runner, Logger: logger, NextScan: nextScan,
		Disks: cfg.Disks, Shares: cfg.Shares, ServerPaths: cfg.ServerPaths,
		Vitals:  reader.Read,
		History: func(since time.Time) ([]history.Entry, int, int, error) { return history.LoadSince(cfg.DataDir, since) }})
	if err != nil {
		logger.Error("Der Webserver lässt sich nicht aufbauen", "fehler", err)
		return 1
	}
	srv := &http.Server{
		Addr:              net.JoinHostPort("", strconv.Itoa(cfg.Port)),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	scheduled := make(chan struct{})
	go func() {
		defer close(scheduled)
		if err := scheduler.Run(ctx, schedule); err != nil {
			logger.Error("Der Zeitplan läuft nicht", "fehler", err)
		}
	}()

	failed := make(chan error, 1)
	go func() {
		logger.Info("Der Webserver hört zu", "adresse", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()

	select {
	case err := <-failed:
		logger.Error("Der Webserver ist ausgefallen", "fehler", err)
		return 1
	case <-ctx.Done():
	}

	logger.Info("Beenden angefordert: laufende Anfragen werden noch fertig bedient", "hoechstens", shutdownTimeout.String())
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Sauberes Beenden hat nicht geklappt", "fehler", err)
		return 1
	}
	<-scheduled // erst danach kann kein neues Einlesen mehr beginnen
	runner.Wait()
	logger.Info("Speicher beendet")
	return 0
}

// logScanPause meldet die Bremse, damit eine versehentlich im echten Betrieb
// gesetzte sofort auffällt.
func logScanPause(logger *slog.Logger, pause time.Duration) {
	if pause > 0 {
		logger.Warn("Das Einlesen wird gebremst (EINLESEN_PAUSE_MS); gedacht nur für die Testfassung", "pause_je_ordner", pause.String())
	}
}

// scheduleOptions baut den Zeitplan. Der gespeicherte Stand geht mit, damit
// ein verpasstes Einlesen nachgeholt wird.
func scheduleOptions(cfg config.Config, initial *scan.Result, start func() bool, logger *slog.Logger) scheduler.Options {
	opts := scheduler.Options{At: cfg.ScanAt, Location: cfg.Location, Start: start, Logger: logger}
	if initial != nil {
		opts.LastScan = initial.Finished
	}
	return opts
}

// saveResult speichert den Stand und hängt ihn an den Verlauf an. Ein Fehler
// beim Verlauf steht nur im Protokoll: Der Stand selbst ist dann gesichert.
func saveResult(dir string, res *scan.Result, logger *slog.Logger) error {
	if err := store.Save(dir, res); err != nil {
		return err
	}
	bad, err := history.Append(dir, res, time.Now())
	if err != nil {
		logger.Error("Verlauf lässt sich nicht speichern", "fehler", err)
	}
	if bad > 0 {
		logger.Warn("Verlauf: beschädigte Zeilen übersprungen", "anzahl", bad)
	}
	return nil
}

// splitLines zerlegt einen mit errors.Join gebildeten Fehler in seine Teile.
func splitLines(err error) []string {
	var parts []string
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			parts = append(parts, splitLines(e)...)
		}
		return parts
	}
	return []string{err.Error()}
}
