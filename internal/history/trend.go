package history

import (
	"cmp"
	"math"
	"path"
	"slices"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

// Point ist der belegte Platz zu einem Zeitpunkt.
type Point struct {
	Time time.Time
	Used int64
}

// Change ist der Zuwachs eines Ordners (negativ: geschrumpft).
type Change struct {
	Disk   string
	Folder string
	Delta  int64
}

const (
	forecastDays    = 90 // die Schätzung schreibt diesen Zeitraum fort
	forecastMinSpan = 14 * 24 * time.Hour
	daysPerMonth    = 30.44
)

// Lines liefert je Platte ihre Reihe. Jeder Eintrag von parts nennt die Namen
// derselben Platte (mehrere, wenn sich Einträge den Platz teilen); es gilt der
// erste davon, der im Verlauf steht. War eine Platte nicht erreichbar, fehlt
// ihr Punkt.
func Lines(entries []Entry, parts [][]string) [][]Point {
	lines := make([][]Point, len(parts))
	for _, e := range entries {
		for i, names := range parts {
			if d := e.disk(names); d != nil {
				lines[i] = append(lines[i], Point{e.Time, d.Used})
			}
		}
	}
	return lines
}

func (e Entry) disk(names []string) *Disk {
	for _, name := range names {
		for i := range e.Disks {
			if e.Disks[i].Name == name {
				return &e.Disks[i]
			}
		}
	}
	return nil
}

// Total zählt die Platten zusammen. Fehlt eine in einem Eintrag, gilt ihr
// letzter bekannter Wert, sonst sähe ein Ausfall aus wie gelöscht. complete
// beginnt erst, wenn jede Platte einmal vorkam: Davor fehlt in all ein Teil.
func Total(entries []Entry, parts [][]string) (all, complete []Point) {
	last := make([]int64, len(parts))
	seen := make([]bool, len(parts))
	missing := len(parts)
	for _, e := range entries {
		present := false
		for i, names := range parts {
			d := e.disk(names)
			if d == nil {
				continue
			}
			present = true
			last[i] = d.Used
			if !seen[i] {
				seen[i] = true
				missing--
			}
		}
		if !present {
			continue
		}
		p := Point{Time: e.Time}
		for _, used := range last {
			p.Used += used
		}
		all = append(all, p)
		if missing == 0 {
			complete = append(complete, p)
		}
	}
	return all, complete
}

// Swaps nennt je Platte, wann sie zuletzt gegen eine andere Größe getauscht
// wurde (Zeitpunkt des ersten Eintrags danach); null ohne Tausch.
func Swaps(entries []Entry, parts [][]string) []time.Time {
	swaps := make([]time.Time, len(parts))
	for i, names := range parts {
		var total int64
		for _, e := range entries {
			if d := e.disk(names); d != nil {
				if scan.Swapped(total, d.Total) {
					swaps[i] = e.Time
				}
				total = d.Total
			}
		}
	}
	return swaps
}

// Changes vergleicht je Platte ihren ersten mit ihrem letzten Eintrag, nach
// einem Plattentausch erst ab diesem: Alte und neue Platte zu vergleichen
// ergäbe Zuwächse, die es nie gab. Neue
// Ordner zählen mit ihrer ganzen Größe, verschwundene mit ihrer ganzen Größe
// als Minus. Sortiert vom größten Zuwachs zum größten Verlust.
func Changes(entries []Entry, names []string) []Change {
	var changes []Change
	for _, name := range names {
		var first, last *Disk
		for _, e := range entries {
			if d := e.disk([]string{name}); d != nil {
				if first == nil || scan.Swapped(last.Total, d.Total) {
					first = d
				}
				last = d
			}
		}
		if first == last { // kein oder nur ein Eintrag
			continue
		}
		for folder, size := range last.Folders {
			if delta := size - first.Folders[folder]; delta != 0 {
				changes = append(changes, Change{name, folder, delta})
			}
		}
		for folder, size := range first.Folders {
			if _, ok := last.Folders[folder]; !ok && size != 0 {
				changes = append(changes, Change{name, folder, -size})
			}
		}
	}
	slices.SortFunc(changes, func(a, b Change) int {
		return cmp.Or(cmp.Compare(b.Delta, a.Delta), cmp.Compare(a.Disk, b.Disk), cmp.Compare(a.Folder, b.Folder))
	})
	return changes
}

// Condense lässt einen Ordner weg, wenn mehr als die Hälfte seiner
// Veränderung aus einem einzigen Unterordner stammt, der dann selbst in der
// Liste steht (wie bei den größten Ordnern).
func Condense(changes []Change) []Change {
	type key struct{ disk, folder string }
	delta := map[key]int64{}
	for _, c := range changes {
		delta[key{c.Disk, c.Folder}] = c.Delta
	}
	covered := map[key]bool{}
	for _, c := range changes {
		parent := key{c.Disk, path.Dir(c.Folder)}
		p := delta[parent]
		if (p > 0 && c.Delta > p/2) || (p < 0 && c.Delta < p/2) {
			covered[parent] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(changes), func(c Change) bool { return covered[key{c.Disk, c.Folder}] })
}

// MonthsUntilFull schreibt das Wachstum der letzten 90 Tage geradlinig fort
// (Ausgleichsgerade, damit ein einzelner Ausreißer wenig ausmacht). ok ist
// false bei weniger als 14 Tagen Daten oder wenn die Belegung nicht wächst.
func MonthsUntilFull(points []Point, free int64, now time.Time) (months float64, ok bool) {
	since := now.AddDate(0, 0, -forecastDays)
	var recent []Point
	for _, p := range points {
		if !p.Time.Before(since) {
			recent = append(recent, p)
		}
	}
	if len(recent) < 2 || recent[len(recent)-1].Time.Sub(recent[0].Time) < forecastMinSpan {
		return 0, false
	}
	days := func(p Point) float64 { return p.Time.Sub(recent[0].Time).Hours() / 24 }
	var meanX, meanY float64
	for _, p := range recent {
		meanX += days(p)
		meanY += float64(p.Used)
	}
	meanX /= float64(len(recent))
	meanY /= float64(len(recent))
	var num, den float64
	for _, p := range recent {
		num += (days(p) - meanX) * (float64(p.Used) - meanY)
		den += (days(p) - meanX) * (days(p) - meanX)
	}
	perDay := num / den
	if den == 0 || perDay <= 0 || math.IsNaN(perDay) {
		return 0, false
	}
	return float64(free) / perDay / daysPerMonth, true
}
