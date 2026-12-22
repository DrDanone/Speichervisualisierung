package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// indexData sind die Angaben für die Startseite.
type indexData struct {
	Version   string
	Problems  []string
	CanScan   bool
	Running   bool
	Progress  string // Fortschritt des laufenden Einlesens
	Stand     string // Zeitpunkt des angezeigten Stands, leer ohne Daten
	NextScan  string // nächstes Einlesen nach Zeitplan
	LastError string
	Disks     []diskRow
}

// diskRow ist eine Zeile der Plattenliste auf der Startseite.
type diskRow struct {
	Label                    string
	Used, Free, Total, Stand string
	Notes                    []string
}

const missing = "–"

// diskRows bereitet den Stand für die Startseite auf.
func diskRows(res *scan.Result) []diskRow {
	if res == nil {
		return nil
	}
	labels := map[string]string{}
	for _, d := range res.Disks {
		labels[d.Name] = d.Label
	}
	label := func(name string) string {
		if l, ok := labels[name]; ok {
			return l
		}
		return name
	}

	rows := make([]diskRow, 0, len(res.Disks))
	for _, d := range res.Disks {
		row := diskRow{Label: d.Label, Used: missing, Free: missing, Total: missing, Stand: formatTime(d.Finished)}
		if d.SameAs != "" {
			row.Notes = append(row.Notes, "liegt auf derselben Platte wie "+label(d.SameAs))
			rows = append(rows, row)
			continue
		}
		if d.HasData() {
			row.Used, row.Free, row.Total = formatSize(d.Used), formatSize(d.Free), formatSize(d.Total)
		}
		if d.Error != "" {
			note := d.Error
			if d.HasData() {
				note = fmt.Sprintf("Stand vom %s; letztes Einlesen gescheitert: %s", formatTime(d.Finished), d.Error)
			}
			row.Notes = append(row.Notes, note)
		}
		if d.HasData() && d.SharesSpaceWith != "" {
			row.Notes = append(row.Notes, "teilt sich den Platz mit "+label(d.SharesSpaceWith))
		}
		if d.HasData() && d.Unreadable > 0 {
			row.Notes = append(row.Notes, fmt.Sprintf("%d Ordner oder Dateien nicht lesbar, nicht mitgezählt", d.Unreadable))
		}
		if d.HasData() && d.Error == "" && d.ReadErrors > 0 {
			row.Notes = append(row.Notes, fmt.Sprintf("%d Lesefehler beim Einlesen; die Platte sollte geprüft werden", d.ReadErrors))
		}
		if d.HasData() && d.SkippedCount > 0 {
			row.Notes = append(row.Notes, fmt.Sprintf("%d Ordner übersprungen (auf einer anderen Platte oder doppelt eingebunden)", d.SkippedCount))
		}
		rows = append(rows, row)
	}
	return rows
}

// formatSize schreibt eine Größe wie der Finder: 1 TB = 1000⁴ Bytes, eine
// Nachkommastelle, Komma als Trennzeichen, zum Beispiel „1,2 TB“.
func formatSize(bytes int64) string {
	if bytes < 0 {
		return "-" + formatSize(-bytes)
	}
	if bytes < 1000 {
		return strconv.FormatInt(bytes, 10) + " Bytes"
	}
	units := []string{"kB", "MB", "GB", "TB", "PB"}
	value := float64(bytes)
	for i, unit := range units {
		value /= 1000
		// Gerundet 1000 oder mehr: lieber die nächste Einheit („1,0 TB“
		// statt „1000,0 GB“).
		if math.Round(value*10)/10 < 1000 || i == len(units)-1 {
			return strings.Replace(strconv.FormatFloat(value, 'f', 1, 64), ".", ",", 1) + " " + unit
		}
	}
	return "" // nicht erreichbar
}

// formatTime schreibt einen Zeitpunkt deutsch in der eingestellten
// Zeitzone, zum Beispiel „21.12.2026, 03:12 Uhr“.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return missing
	}
	return t.In(time.Local).Format("02.01.2006, 15:04") + " Uhr"
}

// lastStand ist der Zeitpunkt des angezeigten Stands: das neueste gelungene
// Einlesen einer Platte. Scheiterten alle, bleibt es beim älteren Zeitpunkt;
// ohne Daten ist er leer.
func lastStand(res *scan.Result) time.Time {
	var fresh, old time.Time
	if res == nil {
		return fresh
	}
	for _, d := range res.Disks {
		switch {
		case !d.HasData():
		case d.Error == "" && d.Finished.After(fresh):
			fresh = d.Finished
		case d.Error != "" && d.Finished.After(old):
			old = d.Finished
		}
	}
	if fresh.IsZero() {
		return old
	}
	return fresh
}

var weekdays = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// formatStand schreibt den Zeitpunkt mit Wochentag, zum Beispiel
// „Freitag, 18.12.2026, 03:12 Uhr“.
func formatStand(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return weekdays[t.In(time.Local).Weekday()] + ", " + formatTime(t)
}

// formatNext schreibt das nächste Einlesen, zum Beispiel „morgen, 03:00 Uhr“.
func formatNext(next, now time.Time) string {
	if next.IsZero() {
		return ""
	}
	next, now = next.In(time.Local), now.In(time.Local)
	day := next.Format("02.01.2006")
	switch day {
	case now.Format("02.01.2006"):
		day = "heute"
	case now.AddDate(0, 0, 1).Format("02.01.2006"):
		day = "morgen"
	}
	return day + ", " + next.Format("15:04") + " Uhr"
}

// formatCount schreibt eine Anzahl mit Tausenderpunkten, ab einer Million
// gekürzt: „123.456“, „1,2 Mio.“.
func formatCount(n int64) string {
	if n >= 1_000_000 {
		return strings.Replace(strconv.FormatFloat(float64(n)/1_000_000, 'f', 1, 64), ".", ",", 1) + " Mio."
	}
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// formatProgress beschreibt, wie weit das laufende Einlesen ist.
func formatProgress(st scan.Status) string {
	if !st.Running {
		return ""
	}
	if st.Disk == "" {
		return "Das Einlesen beginnt …"
	}
	files := " Dateien, "
	if st.Files == 1 {
		files = " Datei, "
	}
	return st.Disk + ": " + formatCount(st.Files) + files + formatSize(st.Bytes) + " gelesen"
}
