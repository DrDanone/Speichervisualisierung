package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func folder(name string, size int64, children ...*scan.Node) *scan.Node {
	return &scan.Node{Name: name, Size: size, Files: 1, Children: children}
}

func treeDisk(name string, used int64, root *scan.Node) *scan.DiskResult {
	return &scan.DiskResult{Name: name, Label: strings.ToUpper(name), Total: 10_000, Used: used, Free: 10_000 - used, Tree: root}
}

func tree(t *testing.T, target string, disks ...*scan.DiskResult) (int, treeJSON, treeError) {
	t.Helper()
	handler := newTestServer(t, Options{Scanner: &fakeScanner{status: scan.Status{Current: &scan.Result{Disks: disks}}}})
	rec := get(t, handler, http.MethodGet, target)
	var ok treeJSON
	var failed treeError
	var into any = &ok
	if rec.Code != http.StatusOK {
		into = &failed
	}
	if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
		t.Fatalf("Antwort nicht lesbar: %v (%s)", err, rec.Body.String())
	}
	return rec.Code, ok, failed
}

func names(nodes []*treeNode) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, fmt.Sprintf("%s=%d", n.Name, n.Size))
	}
	return out
}

func sample() *scan.DiskResult {
	return treeDisk("a", 1000, folder("A", 900,
		folder("Filme", 600, folder("2024", 500, folder("Sommer & Meer", 400, folder("tief", 300)))),
		&scan.Node{Name: "film.mkv", Size: 200, Files: 1, IsFile: true},
		&scan.Node{Name: scan.SmallFilesName, Size: 50, Files: 3, IsFile: true, Agg: true},
	))
}

func TestBaumNachschlagen(t *testing.T) {
	code, got, _ := tree(t, "/api/baum?platte=a&pfad="+url.QueryEscape("Filme/2024"), sample())
	if code != http.StatusOK {
		t.Fatalf("Status %d", code)
	}
	if want := []string{"A", "Filme", "2024"}; !reflect.DeepEqual(got.Names, want) {
		t.Errorf("Namen %v", got.Names)
	}
	if got.Tree.Name != "2024" || got.Tree.Size != 500 || got.Tree.Children[0].Name != "Sommer & Meer" {
		t.Errorf("Baum %+v", got.Tree)
	}
}

func TestBaumReichtNurBisZurTiefe(t *testing.T) {
	_, got, _ := tree(t, "/api/baum?platte=a", sample())
	third := got.Tree.Children[0].Children[0].Children[0]
	if third.Name != "Sommer & Meer" || third.Children != nil {
		t.Errorf("Dritte Ebene %+v", third)
	}
	_, got, _ = tree(t, "/api/baum?platte=a&tiefe=1", sample())
	if got.Tree.Children[0].Children != nil {
		t.Error("tiefe=1 liefert mehr als eine Ebene")
	}
}

func TestBaumUnbekannterPfadNenntVorhandenenTeil(t *testing.T) {
	for path, existing := range map[string]string{
		"gibt-es-nicht":          "",
		"..":                     "",
		"Filme/..":               "Filme",
		"Filme//2024":            "Filme",
		"/Filme":                 "",
		"Filme/":                 "Filme",
		"film.mkv":               "", // Dateien sind keine Ordner
		scan.SmallFilesName:      "",
		"Filme/2024/nix/x":       "Filme/2024",
		strings.Repeat("x/", 99): "",
	} {
		code, _, failed := tree(t, "/api/baum?platte=a&pfad="+url.QueryEscape(path), sample())
		if code != http.StatusNotFound || failed.Existing == nil || *failed.Existing != existing || failed.Message == "" {
			t.Errorf("%q: Status %d, Antwort %+v", path, code, failed)
		}
	}
}

func TestBaumFalscheAnfragen(t *testing.T) {
	gone := &scan.DiskResult{Name: "weg", Label: "Weg", Error: scan.ErrorUnreachable}
	same := &scan.DiskResult{Name: "gleich", Label: "Gleich", SameAs: "a"}
	for target, want := range map[string]int{
		"/api/baum?platte=a&pfad=" + strings.Repeat("x", maxPathLength+1): http.StatusBadRequest,
		"/api/baum?platte=a&tiefe=0":                                      http.StatusBadRequest,
		"/api/baum?platte=a&tiefe=4":                                      http.StatusBadRequest,
		"/api/baum?platte=a&tiefe=drei":                                   http.StatusBadRequest,
		"/api/baum":                                                       http.StatusNotFound,
		"/api/baum?platte=unbekannt":                                      http.StatusNotFound,
		"/api/baum?platte=weg":                                            http.StatusNotFound,
		"/api/baum?platte=gleich":                                         http.StatusNotFound,
	} {
		code, _, failed := tree(t, target, sample(), gone, same)
		if code != want || failed.Message == "" {
			t.Errorf("%.60s: Status %d statt %d", target, code, want)
		}
	}
	if code, _, _ := tree(t, "/api/baum?platte=alle"); code != http.StatusNotFound {
		t.Errorf("alle ohne Daten: %d", code)
	}
}

func TestRestNichtZuordenbar(t *testing.T) {
	root := func() *scan.Node { return folder("A", 600, folder("x", 500)) }
	for used, want := range map[int64][]string{
		1000: {"x=500", restName + "=400"},
		1200: {restName + "=600", "x=500"}, // nach Größe einsortiert
		600:  {"x=500"},
		400:  {"x=500"}, // negativ, zum Beispiel bei btrfs
	} {
		_, got, _ := tree(t, "/api/baum?platte=a", treeDisk("a", used, root()))
		if !reflect.DeepEqual(names(got.Tree.Children), want) {
			t.Errorf("belegt %d: %v statt %v", used, names(got.Tree.Children), want)
		}
		if got.Tree.Size != max(used, 600) {
			t.Errorf("belegt %d: Mitte %d", used, got.Tree.Size)
		}
	}
	_, got, _ := tree(t, "/api/baum?platte=a", treeDisk("a", 1000, root()))
	rest := got.Tree.Children[1]
	if !rest.Agg || rest.Info != restInfo {
		t.Errorf("Rest %+v", rest)
	}
	// Nur auf der obersten Ebene einer Platte.
	_, got, _ = tree(t, "/api/baum?platte=a&pfad=x", treeDisk("a", 1000, root()))
	if len(got.Tree.Children) != 0 || got.Tree.Size != 500 {
		t.Errorf("Unterordner %+v", got.Tree)
	}
}

func TestRestEntfaelltBeiGeteiltemPlatz(t *testing.T) {
	a := treeDisk("a", 1000, folder("A", 600, folder("x", 500)))
	b := treeDisk("b", 1000, folder("B", 100, folder("y", 50)))
	b.SharesSpaceWith = "a"
	for _, name := range []string{"a", "b"} {
		_, got, _ := tree(t, "/api/baum?platte="+name, a, b)
		for _, c := range got.Tree.Children {
			if c.Name == restName {
				t.Errorf("Platte %s zeigt den Rest trotz geteiltem Platz", name)
			}
		}
	}
}

func TestBaumAllePlatten(t *testing.T) {
	a := treeDisk("a", 1000, folder("A", 600, folder("x", 500)))
	b := treeDisk("b", 3000, folder("B", 2000, folder("y", 1500)))
	c := treeDisk("c", 3000, folder("C", 100))
	c.SharesSpaceWith = "b"
	same := &scan.DiskResult{Name: "d", Label: "D", SameAs: "a"}
	a.Error, b.SharesSpaceWith = scan.ErrorUnreachable, ""
	_, got, _ := tree(t, "/api/baum?platte=alle", a, b, c, same)
	// b teilt sich den Platz mit c, deshalb ohne Rest; a mit Rest; d fehlt.
	if want := []string{"B=2000", "A=1000", "C=100"}; !reflect.DeepEqual(names(got.Tree.Children), want) {
		t.Errorf("Platten %v statt %v", names(got.Tree.Children), want)
	}
	if got.Tree.Name != allLabel || got.Tree.Size != 3100 {
		t.Errorf("Mitte %+v", got.Tree)
	}
	first := got.Tree.Children[1]
	if first.Key != "a" || first.Color != "farbe0" || !reflect.DeepEqual(names(first.Children), []string{"x=500", restName + "=400"}) {
		t.Errorf("Platte A: %+v %v", first, names(first.Children))
	}
	if len(got.Notes) != 1 || !strings.HasPrefix(got.Notes[0], "A: ") {
		t.Errorf("Hinweise %v", got.Notes)
	}
	_, got, _ = tree(t, "/api/baum?platte=alle&pfad=a%2Fx", a, b, c)
	if !reflect.DeepEqual(got.Names, []string{allLabel, "A", "x"}) {
		t.Errorf("Namen %v", got.Names)
	}
}

func count(n *treeNode) (entries int) {
	for _, c := range n.Children {
		entries += 1 + count(c)
	}
	return entries
}

// checkSums: Unter jedem Ordner mit Einträgen geht nichts verloren.
func checkSums(t *testing.T, got *treeNode, want map[string]int64) {
	t.Helper()
	if len(got.Children) == 0 {
		return
	}
	var sum int64
	for _, c := range got.Children {
		sum += c.Size
		checkSums(t, c, want)
	}
	if w, ok := want[got.Name]; ok && sum != w {
		t.Errorf("%s: Summe %d statt %d", got.Name, sum, w)
	}
}

func TestBaumHoechstens300Eintraege(t *testing.T) {
	sums := map[string]int64{}
	var many []*scan.Node
	var total int64
	for i := range 2000 {
		many = append(many, folder(fmt.Sprintf("o%04d", i), int64(3000-i)))
		total += int64(3000 - i)
	}
	sums["viele"] = total
	disk := treeDisk("a", 9000000, folder("A", total, folder("viele", total, many...)))
	disk.Used = total + 7 // ein kleiner Rest, der einzeln stehen bleibt

	_, got, _ := tree(t, "/api/baum?platte=a&pfad=viele", disk)
	if n := count(got.Tree); n != maxEntries {
		t.Errorf("%d Einträge statt %d", n, maxEntries)
	}
	// „(weitere)“ ist nach Größe einsortiert, hier also vorn.
	if more := got.Tree.Children[0]; more.Name != moreName || !more.Agg {
		t.Errorf("erster Eintrag %+v", more)
	}
	checkSums(t, got.Tree, map[string]int64{"viele": total})

	_, got, _ = tree(t, "/api/baum?platte=a", disk)
	if n := count(got.Tree); n > maxEntries {
		t.Errorf("%d Einträge", n)
	}
	checkSums(t, got.Tree, sums)
	rest := got.Tree.Children[len(got.Tree.Children)-1]
	if rest.Name != restName || rest.Size != 7 {
		t.Errorf("Rest %+v", rest)
	}
}

func TestBaumTiefeEbenenTeilenSichDenPlatz(t *testing.T) {
	var top []*scan.Node
	for i := range 10 {
		var mid []*scan.Node
		for j := range 30 {
			mid = append(mid, folder(fmt.Sprintf("m%d-%02d", i, j), 100, folder("unten", 50)))
		}
		top = append(top, folder(fmt.Sprintf("t%d", i), 3000, mid...))
	}
	_, got, _ := tree(t, "/api/baum?platte=a", treeDisk("a", 30000, folder("A", 30000, top...)))
	if n := count(got.Tree); n > maxEntries {
		t.Errorf("%d Einträge", n)
	}
	third := 0
	for _, c := range got.Tree.Children {
		if len(c.Children) == 0 {
			t.Errorf("%s bekommt keine zweite Ebene", c.Name)
		}
		for _, m := range c.Children {
			third += len(m.Children)
		}
	}
	if third == 0 {
		t.Error("die dritte Ebene bekommt nichts ab")
	}
}

// Was außen kleiner als 0,5 Grad wäre, wird nicht einzeln übertragen.
func TestBaumAussenNurWasGezeichnetWird(t *testing.T) {
	disk := treeDisk("a", 10000, folder("A", 10000,
		folder("x", 9000, folder("gross", 8000), folder("k1", 10), folder("k2", 5)),
		folder("winzig", 10, folder("innen", 10)),
	))
	_, got, _ := tree(t, "/api/baum?platte=a", disk)
	x := got.Tree.Children[0]
	if want := []string{"gross=8000", moreName + "=15"}; !reflect.DeepEqual(names(x.Children), want) {
		t.Errorf("%v statt %v", names(x.Children), want)
	}
	// Die erste Ebene bleibt vollständig: Sie steht in der Liste.
	for _, c := range got.Tree.Children {
		if c.Name == "winzig" && c.Children != nil {
			t.Error("Unter einem unsichtbaren Ordner braucht es nichts")
		}
	}
}

func TestBaumAendertDenStandNicht(t *testing.T) {
	disk := sample()
	tree(t, "/api/baum?platte=a&tiefe=1", disk)
	if len(disk.Tree.Children) != 3 || len(disk.Tree.Children[0].Children) != 1 || disk.Tree.Size != 900 {
		t.Errorf("gespeicherter Stand verändert: %+v", disk.Tree)
	}
}

// Namen, die kein gültiges UTF-8 sind, kommen beim Browser mit Ersatzzeichen
// an und müssen sich damit öffnen lassen.
func TestBaumNameOhneGueltigesUTF8(t *testing.T) {
	disk := treeDisk("a", 100, folder("A", 100, folder("alt\xff\xfe", 100, folder("x", 50))))
	_, got, _ := tree(t, "/api/baum?platte=a", disk)
	code, _, _ := tree(t, "/api/baum?platte=a&pfad="+url.QueryEscape(got.Tree.Children[0].Name), disk)
	if code != http.StatusOK {
		t.Errorf("Status %d", code)
	}
}

func TestRingSeiten(t *testing.T) {
	disk := sample()
	contains(t, page(t, "/platte/a", disk), `data-disk="a"`, `src="/ring.js"`)
	contains(t, page(t, "/alle", disk), `data-disk="alle"`, "Alle Platten")
	contains(t, page(t, "/", disk), `href="/alle"`, "Alle Platten als Ring ansehen")
	contains(t, page(t, "/alle"), "Noch keine Daten eingelesen.")
	gone := &scan.DiskResult{Name: "weg", Label: "Weg", Error: scan.ErrorUnreachable}
	if strings.Contains(page(t, "/platte/weg", gone), "ring.js") {
		t.Error("Ohne Daten soll keine Ringgrafik geladen werden")
	}
	handler := newTestServer(t, Options{})
	for _, path := range []string{"/ring.js", "/ring-math.js"} {
		if got := get(t, handler, http.MethodGet, path).Header().Get("Content-Type"); got != "text/javascript; charset=utf-8" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

// Die Farben bei „Alle Platten“ passen zur Startseite, auch wenn davor zwei
// Einträge auf derselben Platte liegen.
func TestBaumFarbenWieAufDerStartseite(t *testing.T) {
	a := treeDisk("a", 1000, folder("A", 300))
	b := treeDisk("b", 1000, folder("B", 200))
	b.SharesSpaceWith = "a"
	c := treeDisk("c", 1000, folder("C", 100))
	_, got, _ := tree(t, "/api/baum?platte=alle&tiefe=1", a, b, c)
	colors := map[string]string{}
	for _, d := range got.Tree.Children {
		colors[d.Key] = d.Color
	}
	for _, card := range diskCards(&scan.Result{Disks: []*scan.DiskResult{a, b, c}}) {
		if card.Name != "b" && colors[card.Name] != card.Color {
			t.Errorf("%s: %s statt %s", card.Name, colors[card.Name], card.Color)
		}
	}
	if colors["b"] == colors["a"] || colors["b"] == colors["c"] {
		t.Errorf("geteilte Platte ohne eigene Farbe: %v", colors)
	}
}

func TestRestZaehltBeiDerGrenzeMit(t *testing.T) {
	var many []*scan.Node
	for i := range maxEntries {
		many = append(many, folder(fmt.Sprintf("o%03d", i), 10))
	}
	disk := treeDisk("a", maxEntries*10+7, folder("A", maxEntries*10, many...))
	_, got, _ := tree(t, "/api/baum?platte=a&tiefe=1", disk)
	if n := count(got.Tree); n != maxEntries {
		t.Errorf("%d Einträge statt %d", n, maxEntries)
	}
}

// Der freie Platz gehört nur zur Ansicht einer ganzen Platte oder aller
// Platten, und jede Platte zählt darin einmal.
func TestBaumFreierPlatz(t *testing.T) {
	a := treeDisk("a", 1000, folder("A", 600, folder("x", 500))) // 9000 frei
	b := treeDisk("b", 4000, folder("B", 100))                   // 6000 frei
	c := treeDisk("c", 4000, folder("C", 100))
	c.SharesSpaceWith = "b"
	for target, want := range map[string]int64{
		"/api/baum?platte=a":               9000,
		"/api/baum?platte=c":               6000,
		"/api/baum?platte=alle":            15000,
		"/api/baum?platte=alle&pfad=a":     9000,
		"/api/baum?platte=a&pfad=x":        -1,
		"/api/baum?platte=alle&pfad=a%2Fx": -1,
	} {
		_, got, _ := tree(t, target, a, b, c)
		switch {
		case want < 0 && got.Free != nil:
			t.Errorf("%s: freier Platz in einem Unterordner", target)
		case want >= 0 && (got.Free == nil || *got.Free != want):
			t.Errorf("%s: frei %v statt %d", target, got.Free, want)
		}
		if target != "/api/baum?platte=alle" && got.Color == "" {
			t.Errorf("%s: ohne Plattenfarbe", target)
		}
	}
	for name, shared := range map[string]bool{"a": false, "b": true, "c": true} {
		_, got, _ := tree(t, "/api/baum?platte="+name, a, b, c)
		if (got.FreeInfo != "") != shared {
			t.Errorf("%s: Erklärung %q", name, got.FreeInfo)
		}
	}
}

// Liegen Einträge auf derselben Platte, muss auch „Alle Platten“ erklären,
// dass nicht alles Belegte gezeigt wird.
func TestBaumErklaerungBeiGeteiltemPlatz(t *testing.T) {
	a := treeDisk("a", 1000, folder("A", 600))
	b := treeDisk("b", 4000, folder("B", 100))
	for _, shared := range []bool{false, true} {
		b.SharesSpaceWith = map[bool]string{true: "a"}[shared]
		_, got, _ := tree(t, "/api/baum?platte=alle", a, b)
		if (got.FreeInfo != "") != shared {
			t.Errorf("geteilt %v: Erklärung %q", shared, got.FreeInfo)
		}
	}
}
