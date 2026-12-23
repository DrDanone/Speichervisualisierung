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
			failed := unreachable(disk, prev, rootError(err))
			failed.Cause = cause(err)
			res.Disks = append(res.Disks, failed)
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

		if opts.DiskStarted != nil {
			opts.DiskStarted(disk.Label)
		}
		dr, err := Scan(ctx, disk, opts)
		if err != nil {
			return nil, err
		}
		if mostlyMissing(dr, prev) {
			dr.Error = ErrorReadErrors
		}
		if dr.Error != "" {
			kept := unreachable(disk, prev, dr.Error)
			kept.ReadErrors, kept.ReadErrorSample, kept.Cause = dr.ReadErrors, dr.ReadErrorSample, dr.Cause
			// Eine getauschte Platte bleibt trotz Lesefehlern bestätigt,
			// sonst wechselte der Hinweis bei jedem Einlesen.
			if dr.Error == ErrorReadErrors && prev != nil && prev.SeenTotal != 0 {
				if space, err := DiskSpace(disk.Path); err == nil && deviates(space.Total, prev.Total) {
					kept.SeenTotal = prev.SeenTotal
				}
			}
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
	keepSharedSpace(res, previous)
	// Auch ein Abbruch kurz vor Schluss zählt: Dann bleibt der alte Stand.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res.Finished = time.Now()
	return res, nil
}

// keepSharedSpace hält fest, dass zwei Ordner auf derselben Platte liegen,
// auch wenn die erste diesmal gescheitert ist und ihren alten Stand zeigt.
// Sonst zählte die Summe den Platz doppelt.
func keepSharedSpace(res, previous *Result) {
	for _, d := range res.Disks {
		prev := previous.Disk(d.Name)
		if d.SharesSpaceWith != "" || d.Error != "" || prev == nil || prev.SharesSpaceWith == "" {
			continue
		}
		if first := res.Disk(prev.SharesSpaceWith); first.HasData() && first.Error != "" {
			d.SharesSpaceWith = first.Name
		}
	}
}

// mostlyMissing: Schon wenige Lesefehler können fast alles verschlucken,
// wenn viel in den betroffenen Ordnern liegt. Fehlt dann mehr als die Hälfte,
// bleibt der alte Stand. Ist aber auch der belegte Platz laut System ähnlich
// stark gesunken, wurde wirklich gelöscht: Sonst bliebe eine Platte mit einer
// dauerhaft defekten Stelle für immer auf dem alten Stand. Nicht bei einer
// getauschten Platte (andere Größe): Die darf viel leerer sein als die alte.
func mostlyMissing(dr, prev *DiskResult) bool {
	if dr.Error != "" || dr.ReadErrors == 0 || prev == nil || deviates(dr.Total, prev.Total) {
		return false
	}
	missing := prev.Tree.Size - dr.Tree.Size
	return dr.Tree.Size < prev.Tree.Size/2 && prev.Used-dr.Used < missing/2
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
		kept.SeenTotal = 0
		kept.ReadErrors, kept.ReadErrorSample, kept.Cause = 0, nil, ""
		return &kept
	}
	now := time.Now()
	return &DiskResult{Name: disk.Name, Label: disk.Label, Path: disk.Path, Error: reason, Started: now, Finished: now}
}

func deviates(total, previousTotal int64) bool { return Swapped(previousTotal, total) }

// Swapped sagt, ob die Gesamtgröße so stark abweicht, dass dort eine andere
// Platte steckt.
func Swapped(previousTotal, total int64) bool {
	if previousTotal <= 0 {
		return false
	}
	diff := float64(total - previousTotal)
	if diff < 0 {
		diff = -diff
	}
	return diff > maxTotalDeviation*float64(previousTotal)
}
