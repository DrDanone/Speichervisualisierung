// Package store speichert das letzte fertige Einlesen im Datenordner und
// lädt es beim Programmstart wieder.
package store

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// FileName ist der Name der Datei mit dem letzten fertigen Stand.
const FileName = "aktuell.json.gz"

// Save schreibt das Ergebnis erst in eine Zwischendatei und benennt sie
// dann um. So liegt nie eine halb geschriebene Datei da, auch wenn der
// Container mitten im Schreiben beendet wird.
func Save(dir string, res *scan.Result) error {
	if res == nil {
		return errors.New("Stand speichern: kein Ergebnis")
	}
	target := filepath.Join(dir, FileName)
	tmp := target + ".tmp"
	if err := writeFile(tmp, res); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("Stand speichern: %w", err)
	}
	return nil
}

func writeFile(name string, res *scan.Result) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("Stand speichern: %w", err)
	}
	zw := gzip.NewWriter(f)
	encodeErr := json.NewEncoder(zw).Encode(res)
	zipErr := zw.Close()
	syncErr := f.Sync()
	closeErr := f.Close()
	if err := errors.Join(encodeErr, zipErr, syncErr, closeErr); err != nil {
		return fmt.Errorf("Stand speichern: %w", err)
	}
	return nil
}

// Load lädt den gespeicherten Stand. Gibt es noch keinen, kommt (nil, nil)
// zurück. Eine kaputte oder unbekannte Datei ergibt einen Fehler.
func Load(dir string) (*scan.Result, error) {
	name := filepath.Join(dir, FileName)
	f, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Gespeicherten Stand lesen: %w", err)
	}
	defer f.Close()

	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("Gespeicherter Stand %s ist beschädigt: %w", name, err)
	}
	defer zr.Close()
	var res scan.Result
	if err := json.NewDecoder(zr).Decode(&res); err != nil {
		return nil, fmt.Errorf("Gespeicherter Stand %s ist beschädigt: %w", name, err)
	}
	if res.Format != scan.FormatVersion {
		return nil, fmt.Errorf("Gespeicherter Stand %s hat das Format %d, dieses Programm kennt nur %d; bitte neu einlesen", name, res.Format, scan.FormatVersion)
	}
	return &res, nil
}
