package scheduler

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
	_ "time/tzdata"
)

func berlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func at(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestNextRunUndLastRun(t *testing.T) {
	cases := []struct{ name, now, hhmm, next, last string }{
		{"vor der Uhrzeit", "2026-12-18T01:00:00+01:00", "03:00", "2026-12-18T03:00:00+01:00", "2026-12-17T03:00:00+01:00"},
		{"nach der Uhrzeit", "2026-12-18T04:00:00+01:00", "03:00", "2026-12-19T03:00:00+01:00", "2026-12-18T03:00:00+01:00"},
		{"genau zur Uhrzeit", "2026-12-18T03:00:00+01:00", "03:00", "2026-12-19T03:00:00+01:00", "2026-12-18T03:00:00+01:00"},
		{"Umstellung im März", "2027-03-27T12:00:00+01:00", "03:30", "2027-03-28T03:30:00+02:00", "2027-03-27T03:30:00+01:00"},
		{"nach der Umstellung im März", "2027-03-28T12:00:00+02:00", "03:30", "2027-03-29T03:30:00+02:00", "2027-03-28T03:30:00+02:00"},
		{"Umstellung im Oktober", "2026-10-24T12:00:00+02:00", "03:00", "2026-10-25T03:00:00+01:00", "2026-10-24T03:00:00+02:00"},
		{"nach der Umstellung im Oktober", "2026-10-25T12:00:00+01:00", "03:00", "2026-10-26T03:00:00+01:00", "2026-10-25T03:00:00+01:00"},
		{"Jahreswechsel", "2026-12-31T23:00:00+01:00", "03:00", "2027-01-01T03:00:00+01:00", "2026-12-31T03:00:00+01:00"},
	}
	loc := berlin(t)
	for _, c := range cases {
		next, err := NextRun(at(t, c.now), c.hhmm, loc)
		if err != nil || !next.Equal(at(t, c.next)) {
			t.Errorf("%s: NextRun = %v (%v), erwartet %s", c.name, next, err, c.next)
		}
		last, err := LastRun(at(t, c.now), c.hhmm, loc)
		if err != nil || !last.Equal(at(t, c.last)) {
			t.Errorf("%s: LastRun = %v (%v), erwartet %s", c.name, last, err, c.last)
		}
	}
}

// Zeiten, die es an den Umstellungstagen nicht oder doppelt gibt: genau ein
// Lauf je Kalendertag.
func TestEinLaufJeTagBeiZeitumstellung(t *testing.T) {
	loc := berlin(t)
	for _, c := range []struct{ start, hhmm string }{
		{"2027-03-26T12:00:00+01:00", "02:30"},
		{"2026-10-23T12:00:00+02:00", "02:30"},
	} {
		now := at(t, c.start)
		previous := 0
		for i := 0; i < 4; i++ {
			next, err := NextRun(now, c.hhmm, loc)
			if err != nil || !next.After(now) {
				t.Fatalf("NextRun(%v) = %v, %v", now, next, err)
			}
			if i > 0 && next.In(loc).YearDay() != previous+1 {
				t.Errorf("Lauf %v folgt nicht am nächsten Tag", next)
			}
			previous, now = next.In(loc).YearDay(), next
		}
	}
}

func TestUngueltigeUhrzeit(t *testing.T) {
	for _, hhmm := range []string{"25:00", "abc", "", "3:00", "03:60"} {
		if _, err := NextRun(time.Now(), hhmm, time.UTC); err == nil {
			t.Errorf("NextRun(%q) ohne Fehler", hhmm)
		}
		if _, err := LastRun(time.Now(), hhmm, time.UTC); err == nil {
			t.Errorf("LastRun(%q) ohne Fehler", hhmm)
		}
		if err := Run(context.Background(), Options{At: hhmm, Location: time.UTC}); err == nil {
			t.Errorf("Run(%q) ohne Fehler", hhmm)
		}
	}
}

// clock ist eine Uhr, die der Test von Hand stellt.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time  { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) Set(t time.Time) { c.mu.Lock(); defer c.mu.Unlock(); c.now = t }

// run startet den Zeitplan im Hintergrund und liefert die Meldungen über Starts.
func run(t *testing.T, c *clock, lastScan time.Time) <-chan struct{} {
	t.Helper()
	starts := make(chan struct{}, 10)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	o := Options{At: "03:00", Location: berlin(t), LastScan: lastScan, Now: c.Now, Tick: time.Millisecond,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Start:  func() bool { starts <- struct{}{}; return true }}
	go func() { done <- Run(ctx, o) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	return starts
}

func started(starts <-chan struct{}, wait time.Duration) bool {
	select {
	case <-starts:
		return true
	case <-time.After(wait):
		return false
	}
}

const quiet = 50 * time.Millisecond

func TestVerpasstesEinlesenWirdNachgeholt(t *testing.T) {
	c := &clock{now: at(t, "2026-12-18T10:00:00+01:00")}
	starts := run(t, c, at(t, "2026-12-17T03:12:00+01:00"))
	if !started(starts, time.Second) {
		t.Fatal("Stand älter als der letzte geplante Zeitpunkt: kein Nachholen")
	}
	if started(starts, quiet) {
		t.Error("mehr als einmal nachgeholt")
	}
}

func TestKeinNachholen(t *testing.T) {
	for name, last := range map[string]time.Time{
		"Stand neuer als der letzte geplante Zeitpunkt": at(t, "2026-12-18T03:12:00+01:00"),
		"kein Stand": {},
	} {
		c := &clock{now: at(t, "2026-12-18T10:00:00+01:00")}
		if started(run(t, c, last), quiet) {
			t.Errorf("%s: unerwarteter Start", name)
		}
	}
}

func TestStartJedeNacht(t *testing.T) {
	c := &clock{now: at(t, "2026-12-18T02:59:00+01:00")}
	starts := run(t, c, time.Time{})
	for _, day := range []string{"2026-12-18", "2026-12-19"} {
		if started(starts, quiet) {
			t.Fatalf("%s: Start vor der Uhrzeit oder doppelt", day)
		}
		c.Set(at(t, day+"T03:00:05+01:00"))
		if !started(starts, time.Second) {
			t.Fatalf("%s: kein Start zur Uhrzeit", day)
		}
	}
}
