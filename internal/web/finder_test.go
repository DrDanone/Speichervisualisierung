package web

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/drdanone/speichervisualisierung/internal/config"
	"github.com/drdanone/speichervisualisierung/internal/scan"
)

func linkedTree(t *testing.T, target string) *treeNode {
	t.Helper()
	disk := sample()
	other := treeDisk("b", 100, folder("B", 100, folder("x", 50)))
	handler := newTestServer(t, Options{
		Scanner:     &fakeScanner{status: scan.Status{Current: &scan.Result{Disks: []*scan.DiskResult{disk, other}}}},
		Disks:       []config.Disk{{Name: "a", Path: "/platten/a"}, {Name: "b", Path: "/platten/b"}},
		Shares:      map[string]string{"/platten/a": "smb://server/A"},
		ServerPaths: map[string]string{"/platten/a": "/media/A"},
	})
	rec := get(t, handler, http.MethodGet, target)
	var got treeJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("Status %d, %v: %s", rec.Code, err, rec.Body.String())
	}
	return got.Tree
}

func checkLink(t *testing.T, node *treeNode, finder, serverPath string) {
	t.Helper()
	if node.Finder != finder || node.ServerPath != serverPath {
		t.Errorf("%s: finder=%q serverpfad=%q", node.Name, node.Finder, node.ServerPath)
	}
}

func TestBaumNenntFinderAdresseJeOrdner(t *testing.T) {
	root := linkedTree(t, "/api/baum?platte=a&pfad=Filme%2F2024")
	checkLink(t, root, "smb://server/A/Filme/2024", "/media/A/Filme/2024")
	checkLink(t, root.Children[0], "smb://server/A/Filme/2024/Sommer%20&%20Meer", "/media/A/Filme/2024/Sommer & Meer")
}

func TestBaumDateienHabenKeineEigeneAdresse(t *testing.T) {
	root := linkedTree(t, "/api/baum?platte=a")
	checkLink(t, root, "smb://server/A", "/media/A")
	for _, child := range root.Children {
		if child.IsFile || child.Agg {
			checkLink(t, child, "", "")
		}
	}
}

func TestBaumAllePlattenVerlinktJedePlatte(t *testing.T) {
	root := linkedTree(t, "/api/baum?platte=alle")
	checkLink(t, root, "", "")
	for _, child := range root.Children {
		switch child.Key {
		case "a":
			checkLink(t, child, "smb://server/A", "/media/A")
		case "b": // ohne Freigabe
			checkLink(t, child, "", "")
		}
	}
	inDisk := linkedTree(t, "/api/baum?platte=alle&pfad=a%2FFilme")
	checkLink(t, inDisk, "smb://server/A/Filme", "/media/A/Filme")
}
