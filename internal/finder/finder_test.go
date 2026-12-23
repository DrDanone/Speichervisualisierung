package finder

import "testing"

func TestURL(t *testing.T) {
	shares := map[string]string{
		"/platten/hdd1":       "smb://server/HDD1",
		"/platten/hdd1/Filme": "smb://server/Filme/",
	}
	for _, test := range []struct{ name, path, want string }{
		{"genau die Freigabe", "/platten/hdd1", "smb://server/HDD1"},
		{"Unterordner", "/platten/hdd1/Fotos/2024", "smb://server/HDD1/Fotos/2024"},
		{"die längste gewinnt", "/platten/hdd1/Filme/Serien", "smb://server/Filme/Serien"},
		{"Sonderzeichen", "/platten/hdd1/Filme & Serien/Über uns", "smb://server/HDD1/Filme%20&%20Serien/%C3%9Cber%20uns"},
		{"Zeichen mit Bedeutung in Adressen", "/platten/hdd1/a?b#c%d", "smb://server/HDD1/a%3Fb%23c%25d"},
		{"hdd10 ist nicht hdd1", "/platten/hdd10", ""},
		{"keine passende", "/platten/hdd2/x", ""},
		{"kaputter Name", "/platten/hdd1/a\xff", ""},
		{"Ersatzzeichen", "/platten/hdd1/a\uFFFD", ""},
	} {
		got, ok := URL(test.path, shares)
		if got != test.want || ok != (test.want != "") {
			t.Errorf("%s: URL(%q) = %q, %v", test.name, test.path, got, ok)
		}
	}
}

func TestURLNurSMB(t *testing.T) {
	if got, ok := URL("/a", map[string]string{"/a": "javascript:alert(1)"}); ok {
		t.Errorf("fremde Adresse übernommen: %q", got)
	}
}

func TestServerPath(t *testing.T) {
	paths := map[string]string{"/platten/hdd1": "/media/Platte1"}
	if got, ok := ServerPath("/platten/hdd1/Filme & Serien", paths); !ok || got != "/media/Platte1/Filme & Serien" {
		t.Errorf("ServerPath = %q, %v", got, ok)
	}
	if got, ok := ServerPath("/platten/hdd10", paths); ok {
		t.Errorf("unerwartet %q", got)
	}
}
