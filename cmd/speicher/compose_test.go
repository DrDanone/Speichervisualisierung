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
