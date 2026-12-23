package config

import (
	"strings"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestParseDisks(t *testing.T) {
	disks, err := ParseDisks("hdd1=HDD 1=/platten/hdd1;hdd2=HDD 2=/platten/hdd2")
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	want := []Disk{
		{Name: "hdd1", Label: "HDD 1", Path: "/platten/hdd1"},
		{Name: "hdd2", Label: "HDD 2", Path: "/platten/hdd2"},
	}
	if len(disks) != len(want) {
		t.Fatalf("%d Platten statt %d: %+v", len(disks), len(want), disks)
	}
	for i := range want {
		if disks[i] != want[i] {
			t.Errorf("Platte %d: %+v statt %+v", i, disks[i], want[i])
		}
	}
}

func TestParseDisksToleriertLeerraumUndEndSemikolon(t *testing.T) {
	disks, err := ParseDisks("  a = Platte A = /platten/a/ ; ")
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(disks) != 1 || disks[0] != (Disk{Name: "a", Label: "Platte A", Path: "/platten/a"}) {
		t.Errorf("unerwartetes Ergebnis: %+v", disks)
	}
}

func TestParseDisksFehler(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{"leer", "", "PLATTEN ist leer"},
		{"nur Leerraum", "   ", "PLATTEN ist leer"},
		{"nur Semikolon", ";;", "keinen Eintrag"},
		{"fehlendes Gleichheitszeichen", "hdd1=/platten/hdd1", "genau zwei Gleichheitszeichen"},
		{"zu viele Gleichheitszeichen", "a=b=c=/d", "genau zwei Gleichheitszeichen"},
		{"ohne Gleichheitszeichen", "hdd1", "genau zwei Gleichheitszeichen"},
		{"doppelter Name", "a=A=/platten/a;a=B=/platten/b", "„a“ kommt doppelt vor"},
		{"relativer Pfad", "a=A=platten/a", "muss mit / beginnen"},
		{"leerer Pfad", "a=A=", "muss mit / beginnen"},
		{"fehlender Anzeigename", "a= =/platten/a", "Anzeigename fehlt"},
		{"ungültiger Name", "Platte 1=A=/platten/a", "darf nur aus Kleinbuchstaben"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDisks(c.value)
			if err == nil {
				t.Fatalf("Fehler erwartet für %q", c.value)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("Meldung %q enthält nicht %q", err.Error(), c.want)
			}
		})
	}
}

func TestParseDisksBehaeltGueltigeEintraegeBeiFehlern(t *testing.T) {
	disks, err := ParseDisks("a=A=/platten/a;kaputt;b=B=/platten/b")
	if err == nil {
		t.Fatal("Fehler erwartet")
	}
	if len(disks) != 2 {
		t.Errorf("die zwei gültigen Platten sollten bleiben, es sind %d", len(disks))
	}
}

func TestParseShares(t *testing.T) {
	shares, err := ParseShares("/platten/hdd1=smb://server/HDD1;/platten/hdd2=smb://server/HDD2")
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if shares["/platten/hdd1"] != "smb://server/HDD1" || len(shares) != 2 {
		t.Errorf("unerwartetes Ergebnis: %+v", shares)
	}
}

func TestParseSharesLeerIstErlaubt(t *testing.T) {
	shares, err := ParseShares("")
	if err != nil || len(shares) != 0 {
		t.Errorf("leer sollte erlaubt sein: %v %+v", err, shares)
	}
}

func TestParseSharesFehler(t *testing.T) {
	for _, value := range []string{"/platten/a", "platten/a=smb://x/y", "/platten/a=ftp://x/y", "/platten/a=smb://"} {
		if _, err := ParseShares(value); err == nil {
			t.Errorf("Fehler erwartet für %q", value)
		}
	}
}

func TestLoadStandardwerte(t *testing.T) {
	cfg, err := Load(env(map[string]string{"PLATTEN": "a=A=/platten/a"}))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if cfg.Port != 8080 || cfg.DataDir != "/daten" || cfg.ScanAt != "03:00" {
		t.Errorf("Standardwerte stimmen nicht: %+v", cfg)
	}
	if cfg.Location == nil || cfg.Location.String() != "Europe/Berlin" {
		t.Errorf("Zeitzone: %v", cfg.Location)
	}
}

func TestLoadAlleAngaben(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"PORT":         "9000",
		"DATEN_ORDNER": "/mein/ordner/",
		"PLATTEN":      "a=A=/platten/a",
		"FREIGABEN":    "/platten/a=smb://server/A",
		"EINLESEN_UM":  "03:30",
		"TZ":           "UTC",
	}))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if cfg.Port != 9000 || cfg.DataDir != "/mein/ordner" || cfg.ScanAt != "03:30" || cfg.Location.String() != "UTC" {
		t.Errorf("Angaben nicht übernommen: %+v", cfg)
	}
	if cfg.Shares["/platten/a"] != "smb://server/A" {
		t.Errorf("Freigaben: %+v", cfg.Shares)
	}
}

func TestLoadFehlendePlattenIstFehlerAberKeinAbsturz(t *testing.T) {
	cfg, err := Load(env(nil))
	if err == nil || !strings.Contains(err.Error(), "PLATTEN") {
		t.Fatalf("Fehler zu PLATTEN erwartet, bekam %v", err)
	}
	if cfg.Port != 8080 || cfg.Location == nil {
		t.Errorf("die übrigen Angaben sollten Standardwerte haben: %+v", cfg)
	}
}

func TestLoadSammeltAlleFehler(t *testing.T) {
	_, err := Load(env(map[string]string{
		"PORT":         "abc",
		"DATEN_ORDNER": "relativ",
		"PLATTEN":      "kaputt",
		"FREIGABEN":    "kaputt",
		"EINLESEN_UM":  "25:99",
		"TZ":           "Nirgendwo/Land",
	}))
	if err == nil {
		t.Fatal("Fehler erwartet")
	}
	for _, name := range []string{"PORT", "DATEN_ORDNER", "PLATTEN", "FREIGABEN", "EINLESEN_UM", "TZ"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("die Meldung nennt %s nicht: %v", name, err)
		}
	}
}

func TestLoadPortGrenzen(t *testing.T) {
	for _, port := range []string{"0", "65536", "-1", "80x"} {
		cfg, err := Load(env(map[string]string{"PLATTEN": "a=A=/a", "PORT": port}))
		if err == nil {
			t.Errorf("Port %q sollte abgelehnt werden", port)
		}
		if cfg.Port != 8080 {
			t.Errorf("Port %q: es sollte 8080 gelten, es gilt %d", port, cfg.Port)
		}
	}
}

func TestEinlesenPause(t *testing.T) {
	for value, want := range map[string]time.Duration{"": 0, "50": 50 * time.Millisecond, "-1": 0, "abc": 0, "5000": 0} {
		cfg, err := Load(func(key string) string {
			switch key {
			case "PLATTEN":
				return "a=A=/a"
			case "EINLESEN_PAUSE_MS":
				return value
			}
			return ""
		})
		if cfg.ScanPause != want {
			t.Errorf("%q: %v statt %v", value, cfg.ScanPause, want)
		}
		if invalid := value == "-1" || value == "abc" || value == "5000"; invalid != (err != nil) {
			t.Errorf("%q: Fehler %v", value, err)
		}
	}
}

// „alle“ steht in der Adresse für alle Platten zusammen.
func TestParseDisksLehntNamenAlleAb(t *testing.T) {
	disks, err := ParseDisks("alle=Alles=/platten/a;b=B=/platten/b")
	if err == nil || len(disks) != 1 || disks[0].Name != "b" {
		t.Errorf("Platten %v, Fehler %v", disks, err)
	}
}

func TestParseServerPaths(t *testing.T) {
	paths, err := ParseServerPaths("/platten/a/=/media/A;")
	if err != nil || paths["/platten/a"] != "/media/A" {
		t.Errorf("%v, %v", paths, err)
	}
	for _, value := range []string{"/platten/a", "platten=/media/A", "/platten/a=media"} {
		if got, err := ParseServerPaths(value); err == nil || len(got) != 0 {
			t.Errorf("%q: %v, %v", value, got, err)
		}
	}
	cfg, _ := Load(func(name string) string { return map[string]string{"SERVERPFADE": "/a=/b"}[name] })
	if cfg.ServerPaths["/a"] != "/b" {
		t.Errorf("Load: %v", cfg.ServerPaths)
	}
}
