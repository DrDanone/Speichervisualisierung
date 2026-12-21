package main

import (
	"bytes"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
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
