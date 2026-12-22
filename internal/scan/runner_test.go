package scan

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestRunnerLiestEinUndSpeichert(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	var saved *Result
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, Options{},
		func(res *Result) error { saved = res; return nil }, quietLogger(), nil, nil)

	if st := r.Status(); st.Running || st.Current != nil {
		t.Fatalf("vor dem Start: %+v", st)
	}
	if !r.Start() {
		t.Fatal("Start abgelehnt")
	}
	r.Wait()
	st := r.Status()
	if st.Running || st.Current == nil || st.Current != saved || st.LastError != "" {
		t.Fatalf("nach dem Einlesen: %+v", st)
	}
	if st.Current.Disks[0].Tree.Files != 1 {
		t.Errorf("%d Dateien statt 1", st.Current.Disks[0].Tree.Files)
	}
}

func TestZweiterStartWirdAbgelehnt(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10)
	release := make(chan struct{})
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, Options{},
		func(*Result) error { <-release; return nil }, quietLogger(), nil, nil)
	if !r.Start() {
		t.Fatal("erster Start abgelehnt")
	}
	if r.Start() {
		t.Error("zweiter Start während eines laufenden angenommen")
	}
	if !r.Status().Running {
		t.Error("Status sagt nicht, dass das Einlesen läuft")
	}
	close(release)
	r.Wait()
	if !r.Start() {
		t.Error("nach dem Ende lässt sich kein neues Einlesen starten")
	}
	r.Wait()
}

func TestAbgebrochenesEinlesenBehaeltAltenStand(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "datei"), 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	old := previousResult("test", root, 1)
	saves := 0
	r := NewRunner(ctx, []config.Disk{disk(root)}, Options{},
		func(*Result) error { saves++; return nil }, quietLogger(), old, nil)
	r.Start()
	r.Wait()
	st := r.Status()
	if st.Current != old {
		t.Error("Der alte Stand wurde ersetzt")
	}
	if saves != 0 {
		t.Error("Ein abgebrochenes Einlesen wurde gespeichert")
	}
	if !strings.Contains(st.LastError, "abgebrochen") {
		t.Errorf("Meldung %q", st.LastError)
	}
}

func TestSpeicherfehlerWirdGemeldet(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10)
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, Options{},
		func(*Result) error { return errors.New("Platte voll") }, quietLogger(), nil, errors.New("alter Stand kaputt"))
	if st := r.Status(); !strings.Contains(st.LastError, "gespeicherte Stand ließ sich nicht lesen") || strings.Contains(st.LastError, "kaputt") {
		t.Errorf("Ladefehler nicht im Status: %q", st.LastError)
	}
	r.Start()
	r.Wait()
	st := r.Status()
	if !strings.Contains(st.LastError, "ließ sich nicht speichern") || strings.Contains(st.LastError, "Platte voll") {
		t.Errorf("Meldung %q", st.LastError)
	}
	if st.Current == nil {
		t.Error("Das Ergebnis soll trotzdem angezeigt werden")
	}
}

func TestAbbrechenBehaeltAltenStandUndMeldetFortschritt(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "datei"), 10)
	old := previousResult("test", root, 1)
	old.Disks[0].Total = 0 // ohne Größenvergleich, die Platte wird gelesen
	reading, release := make(chan struct{}), make(chan struct{})
	opts := Options{readDir: func(dir string) ([]os.DirEntry, error) {
		if dir == filepath.Join(root, "a") {
			close(reading)
			<-release
		}
		return os.ReadDir(dir)
	}}
	saves := 0
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, opts,
		func(*Result) error { saves++; return nil }, quietLogger(), old, nil)
	if r.Cancel() {
		t.Error("Abbrechen ohne laufendes Einlesen angenommen")
	}
	r.Start()
	<-reading
	if st := r.Status(); !st.Running || st.Disk != disk(root).Label || st.Started.IsZero() {
		t.Errorf("während des Einlesens: %+v", st)
	}
	if !r.Cancel() {
		t.Error("Abbrechen abgelehnt")
	}
	close(release)
	r.Wait()
	st := r.Status()
	if st.Running || st.Disk != "" || !st.Started.IsZero() || st.Current != old || saves != 0 {
		t.Errorf("nach dem Abbrechen: %+v, %d mal gespeichert", st, saves)
	}
	if !strings.Contains(st.LastError, "abgebrochen") {
		t.Errorf("Meldung %q", st.LastError)
	}
}

func TestPauseBremstUndLaesstSichAbbrechen(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "datei"), 10)
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, Options{Pause: time.Hour},
		func(*Result) error { return nil }, quietLogger(), nil, nil)
	r.Start()
	r.Cancel()
	r.Wait()
	if st := r.Status(); st.Current != nil || !strings.Contains(st.LastError, "abgebrochen") {
		t.Errorf("Status %+v", st)
	}
}

func TestAbbrechenWaehrendDesSpeichernsWirdAbgelehnt(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "datei"), 10_000)
	saving, release := make(chan struct{}), make(chan struct{})
	r := NewRunner(context.Background(), []config.Disk{disk(root)}, Options{}, func(*Result) error {
		close(saving)
		<-release
		return nil
	}, nil, nil, nil)
	r.Start()
	<-saving
	if r.Cancel() {
		t.Error("Abbrechen wurde angenommen, obwohl schon gespeichert wird")
	}
	close(release)
	r.Wait()
	if st := r.Status(); st.Current == nil || st.LastError != "" {
		t.Errorf("Ergebnis fehlt: %+v", st)
	}
}

// Abbrechen kommt, nachdem das Einlesen fertig ist, aber vor dem Speichern.
func TestAbbrechenKurzVorDemSpeichernVerwirftDasErgebnis(t *testing.T) {
	r := &Runner{running: true, cancel: func() {}}
	if !r.Cancel() {
		t.Fatal("Abbrechen wurde abgelehnt")
	}
	if err := r.commit(nil); !errors.Is(err, context.Canceled) || r.saving {
		t.Errorf("Ergebnis nicht verworfen: %v", err)
	}
}
