package web

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/history"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

const (
	defaultTrendDays = 90
	maxTrendDays     = 3 * 366 // länger bewahrt der Verlauf nichts auf
	// So weit vor dem Zeitraum wird mitgelesen, damit eine dort fehlende
	// Platte mit ihrem letzten Wert zählt und die Schätzung 90 Tage hat.
	lookbackYears    = 1
	grownCount       = 10
	shrunkCount      = 5
	minChange        = 1_000_000 // kleinere Änderungen sind Rauschen
	maxForecastMonth = 120       // weiter in der Zukunft sagt eine Schätzung nichts

	firstScanHint = "Der Verlauf erscheint nach dem zweiten Einlesen."
)

// trendJSON ist die Antwort von GET /api/verlauf.
type trendJSON struct {
	Disk  string      `json:"platte"`
	Days  int         `json:"tage"`
	Lines []trendLine `json:"linien"` // leer, solange es keine zwei Punkte gibt
	// Ordner mit dem größten Zuwachs, danach die am stärksten geschrumpften.
	Changes  []trendChange `json:"gewachsen"`
	Since    string        `json:"seit,omitempty"` // „Seit …: 4,2 GB mehr belegt.“
	Period   string        `json:"zeitraum,omitempty"`
	Forecast string        `json:"prognose,omitempty"`
	Notes    []string      `json:"hinweise,omitempty"`
}

type trendLine struct {
	Name   string       `json:"name"`
	Color  string       `json:"farbe"` // Farbklasse, „gesamt“ für die Summe
	Points []trendPoint `json:"punkte"`
}

type trendPoint struct {
	Time int64  `json:"t"` // Sekunden seit 1970
	Used int64  `json:"belegt"`
	Date string `json:"datum"` // fertig geschrieben in der Zeitzone des Servers
}

type trendChange struct {
	Folder string `json:"ordner"` // „HDD 1 › Filme › 2024“
	Delta  int64  `json:"zuwachs"`
	Text   string `json:"text"` // „+412,0 GB“
}

func trendPoints(points []history.Point) []trendPoint {
	out := make([]trendPoint, len(points))
	for i, p := range points {
		out[i] = trendPoint{Time: p.Time.Unix(), Used: p.Used, Date: formatTime(p.Time)}
	}
	return out
}

func (s *server) handleTrend(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	disk, days := query.Get("platte"), defaultTrendDays
	if disk == "" {
		disk = allDisks
	}
	if v := query.Get("tage"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxTrendDays {
			s.writeJSON(w, http.StatusBadRequest, treeError{Message: fmt.Sprintf("tage muss eine Zahl von 1 bis %d sein.", maxTrendDays)})
			return
		}
		days = n
	}

	// Gezeigt werden nur Platten, die es jetzt noch gibt.
	res := s.current()
	var parts [][]string
	var names []string
	colors := diskColors(res)
	if disk == allDisks {
		for _, part := range scan.Summarize(res).Parts {
			parts = append(parts, part.Names)
		}
		if res != nil {
			for _, d := range res.Disks {
				if d.HasData() {
					names = append(names, d.Name)
				}
			}
		}
	} else if res.Disk(disk).HasData() {
		parts, names = [][]string{{disk}}, []string{disk}
	} else {
		s.writeJSON(w, http.StatusNotFound, treeError{Message: unknownDiskMsg})
		return
	}

	out := trendJSON{Disk: disk, Days: days, Lines: []trendLine{}, Changes: []trendChange{}}
	now := s.opts.Now()
	since := now.AddDate(0, 0, -days)
	var entries []history.Entry
	var total int
	if s.opts.History != nil {
		var bad int
		var err error
		entries, total, bad, err = s.opts.History(since.AddDate(-lookbackYears, 0, 0))
		if err != nil {
			s.opts.Logger.Error("Verlauf lässt sich nicht lesen", "fehler", err)
			s.writeJSON(w, http.StatusInternalServerError, treeError{Message: "Der Verlauf lässt sich nicht lesen. Näheres steht im Protokoll der App."})
			return
		}
		if bad > 0 {
			s.opts.Logger.Warn("Verlauf: beschädigte Zeilen übersprungen", "anzahl", bad)
			out.Notes = append(out.Notes, fmt.Sprintf("%d beschädigte Einträge im Verlauf wurden übersprungen.", bad))
		}
	}

	shown := entries
	for len(shown) > 0 && shown[0].Time.Before(since) {
		shown = shown[1:]
	}
	all, _ := history.Total(shown, parts)
	if len(all) < 2 {
		hint := firstScanHint
		if total >= 2 {
			hint = "In diesem Zeitraum gibt es noch keine zwei Einträge für den Verlauf."
		}
		out.Notes = append(out.Notes, hint)
		s.writeJSON(w, http.StatusOK, out)
		return
	}

	for i, points := range history.Lines(shown, parts) {
		labels := make([]string, len(parts[i]))
		for j, name := range parts[i] {
			labels[j] = labelOf(res, name)
		}
		out.Lines = append(out.Lines, trendLine{Name: strings.Join(labels, " und "), Color: colors[parts[i][0]], Points: trendPoints(points)})
	}

	swaps := history.Swaps(entries, parts)
	var lastSwap time.Time
	for i, swap := range swaps {
		if swap.After(lastSwap) {
			lastSwap = swap
		}
		if !swap.IsZero() && !swap.Before(since) {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: Platte getauscht (andere Größe), Stand %s. Tabelle und Schätzung rechnen erst ab da.",
				out.Lines[i].Name, formatTime(swap)))
		}
	}

	var summed []history.Point
	if disk == allDisks {
		// Die Summe erst ab dem Zeitpunkt, zu dem jede Platte einmal vorkam;
		// davor sähe das Dazukommen einer Platte wie Zuwachs aus.
		_, complete := history.Total(entries, parts)
		summed = fromTime(complete, since)
		if len(summed) < len(all) {
			out.Notes = append(out.Notes, "Die Linie „Gesamt“ beginnt erst, seit alle Platten aufgezeichnet sind.")
		}
		if len(summed) > 0 {
			out.Lines = append(out.Lines, trendLine{Name: "Gesamt", Color: "gesamt", Points: trendPoints(summed)})
		}
		out.Forecast = forecastText(fromTime(complete, lastSwap), scan.Summarize(res).Free, now)
	} else {
		summed = history.Lines(shown, parts)[0]
	}
	out.Since = sinceText(summed)
	out.Period = "Verglichen: " + formatTime(all[0].Time) + " und " + formatTime(all[len(all)-1].Time) +
		". Steckt mehr als die Hälfte einer Veränderung in einem Unterordner, steht nur dieser da."
	out.Changes = trendChanges(res, history.Condense(history.Changes(shown, names)))
	s.writeJSON(w, http.StatusOK, out)
}

// fromTime sind die Punkte ab since.
func fromTime(points []history.Point, since time.Time) []history.Point {
	for len(points) > 0 && points[0].Time.Before(since) {
		points = points[1:]
	}
	return points
}

// sinceText sagt in einem Satz, was sich seit dem ersten Punkt geändert hat.
// Die Grafik beginnt bei null und zeigt kleine Änderungen kaum.
func sinceText(points []history.Point) string {
	if len(points) < 2 {
		return ""
	}
	first := points[0]
	delta := points[len(points)-1].Used - first.Used
	text := "kaum verändert"
	switch {
	case delta >= minChange:
		text = formatSize(delta) + " mehr belegt"
	case delta <= -minChange:
		text = formatSize(-delta) + " weniger belegt"
	}
	return "Seit " + first.Time.In(time.Local).Format("02.01.2006") + ": " + text + "."
}

// trendChanges wählt die größten Zuwächse und danach die größten Verluste.
func trendChanges(res *scan.Result, changes []history.Change) []trendChange {
	changes = slices.DeleteFunc(changes, func(c history.Change) bool { return max(c.Delta, -c.Delta) < minChange })
	grown := 0
	for grown < len(changes) && changes[grown].Delta > 0 {
		grown++
	}
	picked := append([]history.Change{}, changes[:min(grown, grownCount)]...)
	// changes endet mit dem größten Verlust; der steht bei den Verlusten oben.
	for i := len(changes) - 1; i >= max(grown, len(changes)-shrunkCount); i-- {
		picked = append(picked, changes[i])
	}
	out := make([]trendChange, len(picked))
	for i, c := range picked {
		text := formatSize(c.Delta)
		if c.Delta > 0 {
			text = "+" + text
		}
		out[i] = trendChange{
			Folder: labelOf(res, c.Disk) + " › " + strings.ReplaceAll(c.Folder, "/", " › "),
			Delta:  c.Delta, Text: text,
		}
	}
	return out
}

// forecastText schätzt, wann alle Platten zusammen voll wären.
func forecastText(points []history.Point, free int64, now time.Time) string {
	months, ok := history.MonthsUntilFull(points, free, now)
	if !ok || months > maxForecastMonth {
		return ""
	}
	when := fmt.Sprintf("in etwa %.0f Monaten", math.Round(months))
	switch {
	case months < 1:
		when = "in weniger als einem Monat"
	case months < 1.5:
		when = "in etwa einem Monat"
	}
	return "Bei gleichem Wachstum ist der Server " + when + " voll (alle Platten zusammen, gerechnet aus den letzten 90 Tagen)."
}
