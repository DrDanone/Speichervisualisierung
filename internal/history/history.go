// Package history führt den Verlauf: nach jedem Einlesen eine Zeile in
// verlauf.jsonl mit dem Füllstand und den Größen der oberen Ordner.
package history

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// FileName ist der Name der Verlaufsdatei im Datenordner.
const FileName = "verlauf.jsonl"

const (
	dailyDays  = 90 // so lange bleibt jeder Eintrag
	keepYears  = 3  // älter als das wird gelöscht
	folderDeep = 2  // bis zu dieser Ebene werden Ordnergrößen festgehalten
)

// Entry ist eine Zeile des Verlaufs.
type Entry struct {
	Time  time.Time `json:"zeit"`
	Disks []Disk    `json:"platten"`
}

// Disk ist der Stand einer Platte zu diesem Zeitpunkt.
type Disk struct {
	Name  string `json:"name"`
	Total int64  `json:"gesamt"`
	Used  int64  `json:"belegt"`
	Free  int64  `json:"frei"`
	// SharesSpaceWith: Füllstand zählt in Summen nur einmal.
	SharesSpaceWith string           `json:"teilt,omitempty"`
	Folders         map[string]int64 `json:"ordner"` // Pfad -> Größe
}

// NewEntry fasst ein Einlesen zusammen. Nur jetzt wirklich gelesene Platten
// zählen: Sonst sähe eine nicht erreichbare Platte aus wie über Nacht geleert.
func NewEntry(res *scan.Result) Entry {
	entry := Entry{Time: res.Finished}
	for _, d := range res.Disks {
		if !d.HasData() || d.Error != "" {
			continue
		}
		disk := Disk{Name: d.Name, Total: d.Total, Used: d.Used, Free: d.Free,
			SharesSpaceWith: d.SharesSpaceWith, Folders: map[string]int64{}}
		addFolders(disk.Folders, d.Tree, "", 1)
		entry.Disks = append(entry.Disks, disk)
	}
	return entry
}

func addFolders(folders map[string]int64, node *scan.Node, parent string, depth int) {
	for _, child := range node.Children {
		if child.IsFile || child.Agg {
			continue
		}
		name := path.Join(parent, child.Name)
		folders[name] = child.Size
		if depth < folderDeep {
			addFolders(folders, child, name, depth+1)
		}
	}
}

// line ist eine gültige Zeile der Datei samt ihrem Zeitpunkt.
type line struct {
	time time.Time
	raw  []byte
}

// Append hängt das Einlesen an den Verlauf in dir an und räumt dabei alte
// Einträge auf. Die Datei wird über eine Zwischendatei ersetzt und ist nie
// halb geschrieben. bad ist die Zahl beschädigter Zeilen, die dabei wegfallen.
func Append(dir string, res *scan.Result, now time.Time) (bad int, err error) {
	entry := NewEntry(res)
	if len(entry.Disks) == 0 {
		return 0, nil
	}
	lines, bad, err := read(dir)
	if err != nil {
		return bad, err
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return bad, fmt.Errorf("Verlauf schreiben: %w", err)
	}
	lines = append(lines, line{entry.Time, raw})
	return bad, write(filepath.Join(dir, FileName), retain(lines, now))
}

// Load liest den ganzen Verlauf. Beschädigte Zeilen werden übersprungen und
// in bad gezählt.
func Load(dir string) (entries []Entry, bad int, err error) {
	entries, _, bad, err = LoadSince(dir, time.Time{})
	return entries, bad, err
}

// LoadSince liest nur die Einträge ab since; ältere werden nicht erst
// entschlüsselt, denn eine Zeile kann groß sein. total zählt alle gültigen
// Zeilen, bad die beschädigten.
func LoadSince(dir string, since time.Time) (entries []Entry, total, bad int, err error) {
	lines, bad, err := read(dir)
	if err != nil {
		return nil, 0, bad, err
	}
	total = len(lines)
	for _, l := range lines {
		if l.time.Before(since) {
			continue
		}
		var e Entry
		if err := json.Unmarshal(l.raw, &e); err != nil {
			bad++
			total--
			continue
		}
		entries = append(entries, e)
	}
	return entries, total, bad, nil
}

func read(dir string) (lines []line, bad int, err error) {
	f, err := os.Open(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("Verlauf lesen: %w", err)
	}
	defer f.Close()
	// ReadBytes statt Scanner: Eine Zeile kann einige hundert KB lang sein.
	r := bufio.NewReader(f)
	for {
		raw, readErr := r.ReadBytes('\n')
		if readErr != nil && readErr != io.EOF {
			return nil, bad, fmt.Errorf("Verlauf lesen: %w", readErr)
		}
		if raw = bytes.TrimSpace(raw); len(raw) > 0 {
			var head struct {
				Time time.Time `json:"zeit"`
			}
			if json.Unmarshal(raw, &head) != nil || head.Time.IsZero() {
				bad++
			} else {
				lines = append(lines, line{head.Time, raw})
			}
		}
		if readErr == io.EOF {
			return lines, bad, nil
		}
	}
}

// retain wendet die Aufbewahrung an: alles aus den letzten 90 Tagen, davor
// der jeweils letzte Eintrag einer Kalenderwoche, nichts über 3 Jahre.
// lines sind in der Reihenfolge, in der sie angehängt wurden.
func retain(lines []line, now time.Time) []line {
	daily := now.AddDate(0, 0, -dailyDays)
	oldest := now.AddDate(-keepYears, 0, 0)
	week := func(t time.Time) [2]int {
		y, w := t.ISOWeek()
		return [2]int{y, w}
	}
	lastOfWeek := map[[2]int]int{}
	for i, l := range lines {
		if l.time.Before(daily) {
			lastOfWeek[week(l.time)] = i
		}
	}
	var kept []line
	for i, l := range lines {
		switch {
		case l.time.Before(oldest):
		case l.time.Before(daily) && lastOfWeek[week(l.time)] != i:
		default:
			kept = append(kept, l)
		}
	}
	return kept
}

func write(target string, lines []line) error {
	tmp := target + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("Verlauf schreiben: %w", err)
	}
	w := bufio.NewWriter(f)
	for _, l := range lines {
		_, _ = w.Write(l.raw)
		_ = w.WriteByte('\n') // Fehler meldet Flush
	}
	err = errors.Join(w.Flush(), f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(tmp, target)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("Verlauf schreiben: %w", err)
	}
	return nil
}
