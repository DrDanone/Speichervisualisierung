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
	Total     *totalData // nil ohne Daten
	Disks     []diskCard
}

// diskData sind die Angaben für die Seite einer Platte.
type diskData struct {
	Version string
	Disk    diskCard
	Missing bool // die Adresse nennt keine bekannte Platte
}

// allData sind die Angaben für die Seite „Alle Platten“.
type allData struct {
	Version string
	HasData bool
}

// totalData ist der Balken über alle Platten.
type totalData struct {
	Text  string // „12,3 TB von 18,0 TB belegt · 5,7 TB frei (32 %)“
	Meter meter
}

// diskCard ist die Karte einer Platte.
type diskCard struct {
	Name, Label string
	Link        string
	Color       string // Farbklasse ihres Abschnitts im Gesamtbalken, leer ohne Abschnitt
	Numbers     string // „1,2 TB von 4,0 TB belegt · 2,8 TB frei“, leer ohne Daten
	Meter       *meter
	HasTree     bool // es gibt Ordner für die Ringgrafik
	Full        bool // mindestens 90 % belegt
	Alert       string
	Notes       []string
	// Vitaldaten, leer, wenn nichts bekannt ist.
	Facts       []fact
	HealthAlert string
	HealthNotes []string
}

// meter ist ein Balken. Die Breiten stehen als SVG-Angaben in der Seite, weil
// die Content-Security-Policy eingebettete Gestaltung verbietet.
type meter struct {
	Label    string // für Vorleseprogramme
	Percent  int    // belegt
	Text     string
	Segments []segment
}

type segment struct {
	X, Width string // in Prozent des Balkens
	Class    string
	Title    string // Name und Menge, als Legende und Erklärung
}

const (
	warnPercent = 90
	critPercent = 95
	colorCount  = 8 // Farbklassen farbe0 bis farbe7 in style.css
)

// restartHint: Docker reicht eine wieder angesteckte Platte nicht in den
// laufenden Container durch.
const restartHint = "Ist die Platte wieder angeschlossen? Dann die App in ZimaOS neu starten und neu einlesen."

func percentOf(part, whole int64) float64 {
	if whole <= 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}

func svgPercent(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64) + "%"
}

func colorClass(i int) string {
	return "farbe" + strconv.Itoa(i%colorCount)
}

func labelOf(res *scan.Result, name string) string {
	if d := res.Disk(name); d != nil {
		return d.Label
	}
	return name
}

// totalView bereitet den Gesamtbalken auf.
func totalView(res *scan.Result) *totalData {
	sum := scan.Summarize(res)
	if sum.Total <= 0 {
		return nil
	}
	percent := int(percentOf(sum.Used, sum.Total))
	total := &totalData{
		Text: fmt.Sprintf("%s von %s belegt · %s frei (%.0f %%)", formatSize(sum.Used), formatSize(sum.Total),
			formatSize(sum.Free), percentOf(sum.Free, sum.Total)),
		Meter: meter{Label: "Belegung aller Platten zusammen", Percent: percent, Text: fmt.Sprintf("%d %% belegt", percent)},
	}
	x := 0.0
	for i, part := range sum.Parts {
		names := make([]string, len(part.Names))
		for j, name := range part.Names {
			names[j] = labelOf(res, name)
		}
		width := percentOf(part.Used, sum.Total)
		total.Meter.Segments = append(total.Meter.Segments, segment{
			X: svgPercent(x), Width: svgPercent(width), Class: colorClass(i),
			Title: strings.Join(names, " und ") + ": " + formatSize(part.Used) + " belegt",
		})
		x += width
	}
	return total
}

// diskColors gibt jeder gezählten Platte die Farbklasse ihres Abschnitts im
// Gesamtbalken; Einträge auf derselben Platte teilen sie sich.
func diskColors(res *scan.Result) map[string]string {
	colors := map[string]string{}
	for i, part := range scan.Summarize(res).Parts {
		for _, name := range part.Names {
			colors[name] = colorClass(i)
		}
	}
	return colors
}

// diskCards bereitet die Karten der Platten auf.
func diskCards(res *scan.Result) []diskCard {
	if res == nil {
		return nil
	}
	colors := diskColors(res)
	cards := make([]diskCard, 0, len(res.Disks))
	for _, d := range res.Disks {
		card := diskCard{Name: d.Name, Label: d.Label, Link: "/platte/" + d.Name, Color: colors[d.Name], HasTree: d.HasData()}
		switch {
		case d.SameAs != "":
			card.Notes = append(card.Notes, "liegt auf derselben Platte wie "+labelOf(res, d.SameAs))
		case d.HasData():
			fillCard(&card, res, d)
		}
		if d.Unreachable() {
			card.Alert = "Platte war beim letzten Einlesen nicht erreichbar"
			if d.HasData() {
				card.Notes = append(card.Notes, "Die Zahlen zeigen den Stand vom "+formatTime(d.Finished)+".")
			}
			// Der allgemeine Satz steht schon oben; nur Genaueres ergänzen.
			if d.Error != scan.ErrorUnreachable {
				card.Notes = append(card.Notes, d.Error)
			}
			card.Notes = append(card.Notes, restartHint)
		} else if d.Error != "" {
			card.Alert = d.Error
			if d.HasData() {
				card.Alert = fmt.Sprintf("Stand vom %s; letztes Einlesen gescheitert: %s", formatTime(d.Finished), d.Error)
			}
			// Eine abgezogene Platte kann auch als Lesefehler erscheinen.
			if d.Error == scan.ErrorReadErrors {
				card.Notes = append(card.Notes, restartHint)
			}
		}
		cards = append(cards, card)
	}
	return cards
}

// fillCard trägt Zahlen, Balken und Hinweise einer gelesenen Platte ein.
func fillCard(card *diskCard, res *scan.Result, d *scan.DiskResult) {
	card.Numbers = fmt.Sprintf("%s von %s belegt · %s frei", formatSize(d.Used), formatSize(d.Total), formatSize(d.Free))
	// Füllstand wie df: ohne den Platz, den das System für den Administrator
	// zurückhält. Abgerundet, damit die Zahl zur Warnstufe passt.
	percent := int(percentOf(d.Used, d.Used+d.Free))
	level, text := "normal", fmt.Sprintf("%d %% belegt", percent)
	switch {
	case percent >= critPercent:
		level = "kritisch"
	case percent >= warnPercent:
		level = "warnung"
	}
	if percent >= warnPercent {
		card.Full = true
		text += ", fast voll"
	}
	card.Meter = &meter{Label: "Belegung " + d.Label, Percent: percent, Text: text,
		Segments: []segment{{X: "0%", Width: svgPercent(percentOf(d.Used, d.Used+d.Free)), Class: level}}}

	if d.SharesSpaceWith != "" {
		card.Notes = append(card.Notes, "teilt sich den Platz mit "+labelOf(res, d.SharesSpaceWith)+"; oben nur einmal gezählt")
	}
	if d.Unreadable > 0 {
		folders := fmt.Sprintf("%s Ordnern", formatCount(d.Unreadable))
		if d.Unreadable == 1 {
			folders = "1 Ordner"
		}
		card.Notes = append(card.Notes, "In "+folders+" durfte das Programm nicht lesen; die Ordnergrafik ist deshalb unvollständig.")
	}
	if d.Error == "" && d.ReadErrors > 0 {
		card.Notes = append(card.Notes, fmt.Sprintf("%d Lesefehler beim Einlesen; die Platte sollte geprüft werden", d.ReadErrors))
	}
	if d.SkippedCount > 0 {
		card.Notes = append(card.Notes, fmt.Sprintf("%d Ordner übersprungen (auf einer anderen Platte oder doppelt eingebunden)", d.SkippedCount))
	}
}

const missing = "–"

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
