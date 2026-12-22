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
				note += "; die Zahlen sind vom letzten fertigen Stand"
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
