package web

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/drdanone/speichervisualisierung/internal/vitals"
)

// fact ist eine Angabe auf der Karte, zum Beispiel „Temperatur: 36 °C“.
type fact struct{ Name, Value string }

const (
	// Ab dieser verbrauchten Lebensdauer weist die Karte darauf hin.
	wearWarnPercent = 90
	// Das Skript misst alle 30 Minuten; ältere Werte bekommen ihre Zeit dazu.
	vitalsFresh = 75 * time.Minute
)

// addVitals ergänzt die Karten um die Vitaldaten ihrer Platten.
func (s *server) addVitals(cards []diskCard) {
	if s.opts.Vitals == nil {
		return
	}
	paths := map[string]string{}
	for _, d := range s.opts.Disks {
		paths[d.Name] = d.Path
	}
	for i := range cards {
		if path, ok := paths[cards[i].Name]; ok {
			fillVitals(&cards[i], s.opts.Vitals(path), s.opts.Now())
		}
	}
}

// fillVitals trägt ein, was bekannt ist; Unbekanntes wird weggelassen.
func fillVitals(card *diskCard, v vitals.Info, now time.Time) {
	if v.Empty() {
		return
	}
	add := func(name, value string) { card.Facts = append(card.Facts, fact{name, value}) }

	if v.Connection != "" {
		value := string(v.Connection)
		switch {
		case v.SpeedMbit >= 1000:
			gbit := strconv.FormatFloat(float64(v.SpeedMbit)/1000, 'f', -1, 64)
			value += " (" + strings.Replace(gbit, ".", ",", 1) + " Gbit/s)"
		case v.SpeedMbit > 0:
			value += fmt.Sprintf(" (%d Mbit/s)", v.SpeedMbit)
		}
		add("Anschluss", value)
	}
	if v.Temperature != nil {
		add("Temperatur", fmt.Sprintf("%d °C", *v.Temperature))
	}
	if v.Healthy != nil {
		if *v.Healthy {
			// „gesund“ neben unlesbaren Stellen würde beruhigen, wo es
			// nichts zu beruhigen gibt.
			if v.Pending > 0 {
				add("Zustand", "meldet keinen Ausfall")
			} else {
				add("Zustand", "gesund")
			}
		} else {
			add("Zustand", "fehlerhaft")
			card.HealthAlert = "Die Platte meldet selbst einen Fehler. Daten bald sichern und die Platte prüfen."
		}
	}
	switch {
	case card.HealthAlert != "":
	case v.Failed:
		card.HealthAlert = "Die Platte hat bei der letzten Messung nicht geantwortet. Bleibt das so: Daten sichern und die Platte prüfen."
	case v.Pending > 0:
		card.HealthAlert = "Ein Teil der Platte lässt sich nicht lesen. Daten sichern und die Platte beobachten."
	}
	if v.Measured.IsZero() && !v.Failed {
		card.HealthNotes = append(card.HealthNotes, "Keine Messwerte: Die Platte ruht, gibt keine Auskunft oder die Messung läuft nicht.")
	}
	if v.WearPercent != nil {
		add("Lebensdauer", fmt.Sprintf("noch %d %%", max(0, 100-*v.WearPercent)))
		if *v.WearPercent >= wearWarnPercent {
			card.HealthNotes = append(card.HealthNotes, "Die Lebensdauer ist fast aufgebraucht; ein Ersatz sollte bereitliegen.")
		}
	}
	if v.Hours != nil {
		add("Betriebsstunden", formatCount(*v.Hours))
	}

	if v.Reallocated > 0 {
		card.HealthNotes = append(card.HealthNotes, "Defekte Stellen, die die Platte ersetzt hat: "+formatCount(v.Reallocated))
	}
	if v.Pending > 0 {
		card.HealthNotes = append(card.HealthNotes, "Stellen, die sich nicht lesen ließen: "+formatCount(v.Pending))
	}
	if v.MediaErrors > 0 {
		card.HealthNotes = append(card.HealthNotes, "Speicherfehler, die die SSD gezählt hat: "+formatCount(v.MediaErrors))
	}
	if !v.Measured.IsZero() && now.Sub(v.Measured) > vitalsFresh {
		card.HealthNotes = append(card.HealthNotes, "Messwerte vom "+formatTime(v.Measured)+"; die Platte ruht oder die Messung läuft nicht.")
	}
}
