package main

import (
	"bytes"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func noEnv(string) string { return "" }

func TestUnbekannterBefehl(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"quatsch"}, noEnv, &out, &errOut); code != 2 {
		t.Errorf("Ende %d statt 2", code)
	}
	if !strings.Contains(errOut.String(), "Unbekannter Befehl") {
		t.Errorf("deutsche Meldung fehlt: %q", errOut.String())
	}
}

func TestSchreibprobeOhnePfad(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"schreibprobe"}, noEnv, &out, &errOut); code != 2 {
		t.Errorf("Ende %d statt 2", code)
	}
}

func TestSchreibprobeSchreibbarerOrdnerScheitert(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"schreibprobe", t.TempDir()}, noEnv, &out, &errOut); code != 1 {
		t.Errorf("Ende %d statt 1", code)
	}
	if !strings.Contains(errOut.String(), "NICHT schreibgeschützt") {
		t.Errorf("Meldung fehlt: %q", errOut.String())
	}
}

func TestHealthcheckGesundUndUngesund(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	env := func(key string) string {
		if key == "PORT" {
			return strconv.Itoa(port)
		}
		return ""
	}

	var out, errOut bytes.Buffer
	if code := run([]string{"healthcheck"}, env, &out, &errOut); code != 0 {
		t.Errorf("gesunder Server: Ende %d statt 0 (%s)", code, errOut.String())
	}

	srv.Close()
	errOut.Reset()
	if code := run([]string{"healthcheck"}, env, &out, &errOut); code != 1 {
		t.Errorf("Server aus: Ende %d statt 1", code)
	}
}

func TestSplitLines(t *testing.T) {
	err := errors.Join(errors.New("a"), errors.Join(errors.New("b"), errors.New("c")))
	got := splitLines(err)
	if strings.Join(got, ",") != "a,b,c" {
		t.Errorf("unerwartet: %v", got)
	}
}

func TestGespeicherterStandGehtAnDenZeitplan(t *testing.T) {
	finished := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	cfg := config.Config{ScanAt: "03:00", Location: time.UTC}
	start := func() bool { return true }
	got := scheduleOptions(cfg, &scan.Result{Finished: finished}, start, slog.Default())
	if !got.LastScan.Equal(finished) || got.At != "03:00" {
		t.Errorf("Zeitplan: letzter Stand %v, Uhrzeit %q", got.LastScan, got.At)
	}
	if got := scheduleOptions(cfg, nil, start, slog.Default()); !got.LastScan.IsZero() {
		t.Errorf("ohne Stand: %v", got.LastScan)
	}
}

func TestBremseStehtImProtokoll(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	logScanPause(logger, 0)
	if out.Len() != 0 {
		t.Errorf("ohne Bremse keine Meldung: %q", out.String())
	}
	logScanPause(logger, 50*time.Millisecond)
	if !strings.Contains(out.String(), "EINLESEN_PAUSE_MS") {
		t.Errorf("Meldung fehlt: %q", out.String())
	}
}
