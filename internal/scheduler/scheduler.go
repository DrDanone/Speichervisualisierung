// Package scheduler startet das nächtliche Einlesen zur eingestellten Uhrzeit
// und holt ein verpasstes beim Programmstart nach.
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// DefaultTick: so oft schaut der Zeitplan auf die Uhr. Ein Wecker über viele
// Stunden würde nach einem Ruhezustand oder Zeitsprung des Servers zu spät
// oder gar nicht klingeln.
const DefaultTick = 30 * time.Second

// NextRun liefert den ersten geplanten Zeitpunkt nach now. hhmm ist die
// Uhrzeit "HH:MM" in der Zeitzone loc.
func NextRun(now time.Time, hhmm string, loc *time.Location) (time.Time, error) {
	return plannedAround(now, hhmm, loc, 1, func(t time.Time) bool { return t.After(now) })
}

// LastRun liefert den letzten geplanten Zeitpunkt bis einschließlich now.
func LastRun(now time.Time, hhmm string, loc *time.Location) (time.Time, error) {
	return plannedAround(now, hhmm, loc, -1, func(t time.Time) bool { return !t.After(now) })
}

// plannedAround sucht ab dem heutigen Tag in Schritten von step Tagen den
// ersten Zeitpunkt, der passt. Je Kalendertag gibt es genau einen: Bei der
// Zeitumstellung wird die doppelte Stunde nicht zweimal gezählt und die
// fehlende Stunde nicht übersprungen.
func plannedAround(now time.Time, hhmm string, loc *time.Location, step int, fits func(time.Time) bool) (time.Time, error) {
	clock, err := time.Parse("15:04", hhmm)
	if err != nil || len(hhmm) != len("15:04") {
		return time.Time{}, fmt.Errorf("Uhrzeit „%s“ hat nicht die Form HH:MM", hhmm)
	}
	year, month, day := now.In(loc).Date()
	for i := 0; ; i++ {
		t := time.Date(year, month, day+i*step, clock.Hour(), clock.Minute(), 0, 0, loc)
		if fits(t) {
			return t, nil
		}
	}
}

// Missed sagt, ob seit dem letzten Einlesen ein geplantes ausgefallen ist.
// Ohne früheren Stand (lastScan ist null) gilt nichts als verpasst.
func Missed(lastScan, now time.Time, hhmm string, loc *time.Location) (bool, error) {
	planned, err := LastRun(now, hhmm, loc)
	if err != nil {
		return false, err
	}
	return !lastScan.IsZero() && lastScan.Before(planned), nil
}

// Options sind die Angaben für Run.
type Options struct {
	At       string // Uhrzeit "HH:MM"
	Location *time.Location
	LastScan time.Time   // Zeitpunkt des gespeicherten Stands, null ohne Stand
	Start    func() bool // beginnt ein Einlesen; false: Es läuft schon eines
	Logger   *slog.Logger
	Now      func() time.Time // Standard: time.Now
	Tick     time.Duration    // Standard: DefaultTick
}

// Run holt zuerst ein verpasstes Einlesen nach und startet dann jeden Tag
// eines zur eingestellten Uhrzeit, bis ctx endet.
func Run(ctx context.Context, o Options) error {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Tick <= 0 {
		o.Tick = DefaultTick
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	start := func(reason string) {
		if ctx.Err() != nil {
			return
		}
		if o.Start() {
			o.Logger.Info(reason)
		} else {
			o.Logger.Info(reason + ": entfällt, es läuft schon eines")
		}
	}

	now := o.Now()
	missed, err := Missed(o.LastScan, now, o.At, o.Location)
	if err != nil {
		return err
	}
	next, err := NextRun(now, o.At, o.Location)
	if err != nil {
		return err
	}
	if missed {
		start("Verpasstes nächtliches Einlesen wird nachgeholt")
	}

	ticker := time.NewTicker(o.Tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		now = o.Now()
		due := !now.Before(next)
		if due {
			start("Nächtliches Einlesen")
		}
		upcoming, err := NextRun(now, o.At, o.Location)
		if err != nil {
			return err
		}
		// Früher als gemerkt: Die Uhr wurde zurückgestellt.
		if due || upcoming.Before(next) {
			next = upcoming
		}
	}
}
