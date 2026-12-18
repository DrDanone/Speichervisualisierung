// Package check enthält die zwei kleinen Selbstprüfungen, die das Programm
// ohne Shell im Container erledigt: die Gesundheitsprüfung und die
// Schreibprobe auf den Festplatten.
package check

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Health ruft die Adresse ab und meldet nur dann nil, wenn sie mit 200 antwortet.
func Health(client *http.Client, url string) error {
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("Selbstprüfung: %s ist nicht erreichbar: %w", url, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Selbstprüfung: %s antwortet mit Status %d statt 200", url, resp.StatusCode)
	}
	return nil
}

// HealthClient liefert einen Client mit kurzer Wartezeit für die Selbstprüfung.
func HealthClient() *http.Client {
	return &http.Client{Timeout: 4 * time.Second}
}

// openFunc entspricht os.OpenFile und lässt sich im Test ersetzen.
type openFunc func(name string, flag int, perm os.FileMode) (*os.File, error)

// WriteProbe versucht, im Ordner eine Datei anzulegen. Sie meldet nur dann
// nil, wenn das ausdrücklich an einem schreibgeschützten Dateisystem
// scheitert (EROFS). Gelingt das Anlegen, wird die Datei sofort wieder
// gelöscht und ein Fehler gemeldet. Scheitert es aus einem anderen Grund,
// etwa wegen fehlender Rechte, ist das ebenfalls ein Fehler: Nur ein
// schreibgeschütztes Dateisystem beweist, dass der Container nichts ändern
// kann.
func WriteProbe(dir string) error {
	return writeProbe(dir, os.OpenFile, os.Remove)
}

func writeProbe(dir string, open openFunc, remove func(string) error) error {
	name := filepath.Join(dir, ".schreibprobe")
	file, err := open(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		_ = file.Close()
		if rmErr := remove(name); rmErr != nil {
			return fmt.Errorf("Schreibprobe: In %s konnte eine Datei angelegt werden und sie ließ sich nicht wieder löschen (%v); der Ordner ist NICHT schreibgeschützt", dir, rmErr)
		}
		return fmt.Errorf("Schreibprobe: In %s konnte eine Datei angelegt werden (sofort wieder gelöscht); der Ordner ist NICHT schreibgeschützt", dir)
	}
	if errors.Is(err, syscall.EROFS) {
		return nil
	}
	return fmt.Errorf("Schreibprobe: Das Anlegen einer Datei in %s ist aus einem anderen Grund als „schreibgeschütztes Dateisystem“ gescheitert, die Probe beweist deshalb nichts: %w", dir, err)
}
