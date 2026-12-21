package check

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestHealthOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	if err := Health(HealthClient(), srv.URL); err != nil {
		t.Errorf("unerwarteter Fehler: %v", err)
	}
}

func TestHealthFalscherStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "kaputt", http.StatusInternalServerError)
	}))
	defer srv.Close()
	err := Health(HealthClient(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("Fehler mit Status 500 erwartet, bekam %v", err)
	}
}

func TestHealthNichtErreichbar(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	if err := Health(HealthClient(), url); err == nil {
		t.Error("Fehler erwartet, wenn nichts antwortet")
	}
}

func TestWriteProbeSchreibbarerOrdnerIstFehlerUndRaeumtAuf(t *testing.T) {
	dir := t.TempDir()
	err := WriteProbe(dir)
	if err == nil || !strings.Contains(err.Error(), "NICHT schreibgeschützt") {
		t.Fatalf("Fehler „nicht schreibgeschützt“ erwartet, bekam %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("die Probedatei sollte gelöscht sein, übrig: %v", entries)
	}
}

func TestWriteProbeFehlenderOrdnerBeweistNichts(t *testing.T) {
	err := WriteProbe(filepath.Join(t.TempDir(), "gibt-es-nicht"))
	if err == nil || !strings.Contains(err.Error(), "beweist deshalb nichts") {
		t.Errorf("Fehler „beweist nichts“ erwartet, bekam %v", err)
	}
}

func TestWriteProbeSchreibschutzIstErfolg(t *testing.T) {
	open := func(name string, _ int, _ os.FileMode) (*os.File, error) {
		return nil, &os.PathError{Op: "open", Path: name, Err: syscall.EROFS}
	}
	if err := writeProbe("/platten/test", open, os.Remove); err != nil {
		t.Errorf("EROFS sollte als Erfolg zählen: %v", err)
	}
}

func TestWriteProbeFehlendeRechteBeweisenNichts(t *testing.T) {
	open := func(name string, _ int, _ os.FileMode) (*os.File, error) {
		return nil, &os.PathError{Op: "open", Path: name, Err: syscall.EACCES}
	}
	err := writeProbe("/platten/test", open, os.Remove)
	if err == nil || !errors.Is(err, syscall.EACCES) {
		t.Errorf("EACCES sollte ein Fehler sein, bekam %v", err)
	}
}

func TestWriteProbeLoeschenGescheitertIstFehler(t *testing.T) {
	dir := t.TempDir()
	remove := func(string) error { return errors.New("gesperrt") }
	err := writeProbe(dir, os.OpenFile, remove)
	if err == nil || !strings.Contains(err.Error(), "nicht wieder löschen") {
		t.Errorf("Fehler zum Löschen erwartet, bekam %v", err)
	}
}
