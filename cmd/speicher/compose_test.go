package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Die Startbeschreibung für den echten Betrieb muss der Prüfer von ZimaOS
// annehmen, und sie darf das Programm nie auf die Platten schreiben lassen.
func TestStartbeschreibungFuerZimaOS(t *testing.T) {
	raw, err := os.ReadFile("../../docker-compose.zimaos.yml")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines = append(lines, line)
		}
	}
	text := strings.Join(lines, "\n")

	// „Additional property recursive is not allowed“ (ZimaOS, 23.12.2026).
	if strings.Contains(text, "recursive:") {
		t.Error("ZimaOS lehnt die Angabe recursive ab")
	}
	mounts := regexp.MustCompile(`(?m)^ {6}- type:`).Split(text, -1)[1:]
	disks := 0
	for _, m := range mounts {
		if strings.Contains(m, "target: /platten/") {
			disks++
			if !strings.Contains(m, "read_only: true") {
				t.Errorf("Einbindung ohne Schreibschutz: %s", m)
			}
		}
	}
	if disks == 0 {
		t.Fatal("keine Platte gefunden; passt der Test noch zur Datei?")
	}
	// Die Messwerte der Platten darf das Programm nur lesen.
	vitals := 0
	for _, m := range mounts {
		if strings.Contains(m, "target: /vitalwerte\n") {
			vitals++
			if !strings.Contains(m, "read_only: true") {
				t.Errorf("Messwerte ohne Schreibschutz: %s", m)
			}
		}
	}
	if vitals != 1 {
		t.Errorf("Einbindung /vitalwerte: %d statt 1", vitals)
	}
	// Unter der Systemplatte hängen die anderen Platten noch einmal und die
	// Ordner anderer Programme. ZimaOS schützt solche Untereinhängungen nicht
	// vor Änderungen; ein leerer Ordner darüber verdeckt sie.
	for _, dir := range []string{".media", ".docker"} {
		cover := `- type: tmpfs\n +target: /platten/zimaos-hd/` + regexp.QuoteMeta(dir) + `\n +read_only: true`
		if !regexp.MustCompile(cover).MatchString(text) {
			t.Errorf("/platten/zimaos-hd/%s ist nicht verdeckt", dir)
		}
	}
}

// Das Repo ist öffentlich: Die Datei nennt keine echten Plattennamen, die
// setzt erst scripts/server/startbeschreibung.sh ein.
func TestStartbeschreibungNenntNurPlatzhalter(t *testing.T) {
	raw, err := os.ReadFile("../../docker-compose.zimaos.yml")
	if err != nil {
		t.Fatal(err)
	}
	sources := regexp.MustCompile(`source: "?(/media/[^"\n]*)`).FindAllStringSubmatch(string(raw), -1)
	if len(sources) == 0 {
		t.Fatal("kein Platzhalter gefunden; passt der Test noch zur Datei?")
	}
	for _, s := range sources {
		if !regexp.MustCompile(`^/media/Platte[0-9]+$`).MatchString(s[1]) {
			t.Errorf("%q ist kein Platzhalter wie /media/Platte1", s[1])
		}
	}
}

// Alle Startbeschreibungen geben dem Programm genau ein zusätzliches Recht
// (alles lesen) und nie Administratorrechte.
func TestStartbeschreibungenVergebenNurDasLeserecht(t *testing.T) {
	for _, name := range []string{"docker-compose.zimaos.yml", "docker-compose.test.yml", "scripts/server/testfassung/docker-compose.yml"} {
		raw, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(string(raw), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") {
				lines = append(lines, line)
			}
		}
		text := strings.Join(lines, "\n")
		for _, want := range []string{
			"    user: \"999:1000\"\n",
			"    cap_drop:\n      - ALL\n    cap_add:\n      - DAC_READ_SEARCH\n    ",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: erwartet %q", name, want)
			}
		}
		if strings.Count(text, "cap_add:") != 1 || regexp.MustCompile(`cap_add:\n      - .*\n      - `).MatchString(text) {
			t.Errorf("%s: mehr als ein zusätzliches Recht", name)
		}
		for _, bad := range []string{"privileged", "devices:", "seccomp", "no-new-privileges"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s: %q hat hier nichts zu suchen", name, bad)
			}
		}
	}
}
