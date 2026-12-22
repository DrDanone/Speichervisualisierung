package scan

import (
	"context"
	"errors"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/config"
)

// maxTotalDeviation: Weicht die Gesamtgröße einer Platte um mehr als diesen
// Anteil vom letzten fertigen Stand ab, ist vermutlich eine andere Platte
// (oder gar keine) eingehängt.
const maxTotalDeviation = 0.01

// maxIncompleteShare: Findet ein Einlesen weniger als diesen Anteil des
// letzten Stands und waren dabei mehr Einträge nicht lesbar, gilt es als
// unvollständig.
const maxIncompleteShare = 0.5

// ScanAll liest alle Platten nacheinander (das schont die Festplatten).
// previous ist der letzte fertige Stand oder nil. Ist eine Platte nicht
// erreichbar, bleibt ihr letzter fertiger Stand mit einem Hinweis stehen.
// Ein Fehler kommt nur bei Abbruch über ctx zurück.
func ScanAll(ctx context.Context, disks []config.Disk, opts Options, previous *Result) (*Result, error) {
	res := &Result{Format: FormatVersion, Started: time.Now()}
	sameDir := map[fileID]string{}    // Ordner -> erste Platte mit diesem Ordner
	sameDevice := map[uint64]string{} // Dateisystem -> erste Platte darauf

	for _, disk := range disks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		prev := previous.Disk(disk.Name)
		if !prev.HasData() {
			prev = nil
		}

		info, err := os.Stat(disk.Path)
		var st *syscall.Stat_t
		if err == nil {
			st, _ = info.Sys().(*syscall.Stat_t)
		}
		if st == nil {
			res.Disks = append(res.Disks, unreachable(disk, prev, rootError(err)))
			continue
		}

		// Derselbe Ordner zweimal eingetragen: nicht erneut lesen.
		id := fileID{uint64(st.Dev), uint64(st.Ino)}
		if first, ok := sameDir[id]; ok {
			now := time.Now()
			res.Disks = append(res.Disks, &DiskResult{
				Name: disk.Name, Label: disk.Label, Path: disk.Path,
				SameAs: first, Started: now, Finished: now,
			})
			continue
		}
		// Andere Gesamtgröße als beim letzten fertigen Stand: vermutlich
		// eine andere (oder gar keine) Platte. Erst wenn zwei Einlesen
		// hintereinander dieselbe neue Größe sehen, gilt sie als getauscht.
		// Einen leeren Einhängepunkt meldet Scan selbst als nicht erreichbar.
		if prev != nil && !emptyDir(disk.Path) {
			space, err := DiskSpace(disk.Path)
			if err == nil && deviates(space.Total, prev.Total) &&
				(prev.SeenTotal == 0 || deviates(space.Total, prev.SeenTotal)) {
				kept := unreachable(disk, prev, ErrorSwapped)
				kept.SeenTotal = space.Total
				res.Disks = append(res.Disks, kept)
				continue
			}
		}

		dr, err := Scan(ctx, disk, opts)
		if err != nil {
			return nil, err
		}
		if dr.Error != "" {
			res.Disks = append(res.Disks, unreachable(disk, prev, dr.Error))
			continue
		}
		// Auf einmal viel weniger lesbar als beim letzten Mal: Vermutlich
		// ist die Platte mitten im Einlesen ausgefallen. Der alte Stand
		// bleibt, bis ein zweites Einlesen dasselbe ergibt.
		if prev != nil && incomplete(dr, prev) &&
			(prev.SeenSize == 0 || deviates(dr.Tree.Size, prev.SeenSize)) {
			kept := unreachable(disk, prev, ErrorIncomplete)
			kept.SeenSize = dr.Tree.Size
			res.Disks = append(res.Disks, kept)
			continue
		}
		// Nur gelesene Platten merken: Ein leerer Einhängepunkt liegt auf
		// der Systemplatte und darf sie nicht als „geteilt“ markieren.
		sameDir[id] = disk.Name
		// Verschiedene Ordner im selben Dateisystem: beide lesen, der
		// Füllstand zählt in Summen aber nur einmal.
		if first, ok := sameDevice[id.dev]; ok {
			dr.SharesSpaceWith = first
		} else {
			sameDevice[id.dev] = disk.Name
		}
		res.Disks = append(res.Disks, dr)
	}
	res.Finished = time.Now()
	return res, nil
}

// incomplete sagt, ob ein Einlesen deutlich weniger gefunden hat als das
// letzte und dabei mehr nicht lesbare Einträge hatte. Gelöschte Daten
// allein lösen das nicht aus.
func incomplete(dr, prev *DiskResult) bool {
	return dr.Unreadable > prev.Unreadable && float64(dr.Tree.Size) < maxIncompleteShare*float64(prev.Tree.Size)
}

// emptyDir sagt, ob ein Ordner lesbar und leer ist.
func emptyDir(dir string) bool {
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer f.Close()
	names, err := f.Readdirnames(1)
	return len(names) == 0 && errors.Is(err, io.EOF)
}

// unreachable liefert das Ergebnis für eine Platte, die nicht gelesen werden
// konnte: den letzten fertigen Stand mit Hinweis, sonst ein leeres Ergebnis.
func unreachable(disk config.Disk, prev *DiskResult, reason string) *DiskResult {
	if prev != nil {
		kept := *prev
		kept.Name, kept.Label, kept.Path = disk.Name, disk.Label, disk.Path
		kept.Error = reason
		kept.SeenTotal, kept.SeenSize = 0, 0
		return &kept
	}
	now := time.Now()
	return &DiskResult{Name: disk.Name, Label: disk.Label, Path: disk.Path, Error: reason, Started: now, Finished: now}
}

func deviates(total, previousTotal int64) bool {
	if previousTotal <= 0 {
		return false
	}
	diff := float64(total - previousTotal)
	if diff < 0 {
		diff = -diff
	}
	return diff > maxTotalDeviation*float64(previousTotal)
}
