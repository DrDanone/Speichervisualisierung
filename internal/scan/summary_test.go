package scan

import (
	"reflect"
	"testing"
)

func readResult(name string, total, used int64) *DiskResult {
	return &DiskResult{Name: name, Total: total, Used: used, Free: total - used, Tree: &Node{}}
}

func TestSummeZaehltJedePlatteEinmal(t *testing.T) {
	shared := readResult("b", 100, 40)
	shared.SharesSpaceWith = "a"
	gone := readResult("d", 200, 50)
	gone.Error = ErrorUnreachable
	got := Summarize(&Result{Disks: []*DiskResult{
		readResult("a", 100, 40),
		shared,
		{Name: "c", SameAs: "a"},
		gone,                                 // zählt mit ihrem letzten Stand
		{Name: "e", Error: ErrorUnreachable}, // nie gelesen
	}})
	want := Summary{Total: 300, Used: 90, Free: 210, Parts: []Part{
		{Names: []string{"a", "b"}, Used: 40},
		{Names: []string{"d"}, Used: 50},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Summe %+v statt %+v", got, want)
	}
}

func TestSummeOhneDaten(t *testing.T) {
	if got := Summarize(nil); got.Total != 0 || len(got.Parts) != 0 {
		t.Errorf("Summe %+v", got)
	}
}

// Fehlt der erste Eintrag der Gruppe, zählt der zweite selbst.
func TestSummeOhneErstenEintrag(t *testing.T) {
	shared := readResult("b", 100, 40)
	shared.SharesSpaceWith = "a"
	if got := Summarize(&Result{Disks: []*DiskResult{shared}}); got.Total != 100 {
		t.Errorf("Summe %+v", got)
	}
}

// Drei Einträge auf derselben Platte, der erste gescheitert: Der dritte
// verweist auf den zweiten und gehört trotzdem zum selben Teil.
func TestSummeFolgtVerweisketten(t *testing.T) {
	first := readResult("a", 100, 40)
	second, third := readResult("b", 100, 40), readResult("c", 100, 40)
	second.SharesSpaceWith, third.SharesSpaceWith = "a", "b"
	got := Summarize(&Result{Disks: []*DiskResult{first, second, third}})
	if got.Total != 100 || len(got.Parts) != 1 || !reflect.DeepEqual(got.Parts[0].Names, []string{"a", "b", "c"}) {
		t.Errorf("Summe %+v", got)
	}
}
