package scan

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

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
