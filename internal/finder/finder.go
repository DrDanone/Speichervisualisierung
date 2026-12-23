// Package finder rechnet aus einem Pfad im Container die Adresse, mit der der
// Mac denselben Ordner im Finder öffnet, und den Pfad auf dem Server.
package finder

import (
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

// URL liefert die smb://-Adresse zu einem Ordner im Container. shares ordnet
// Containerpfaden ihre Freigabe zu (Einstellung FREIGABEN); es gilt die
// längste passende Zuordnung. Ohne passende Freigabe ist ok false.
func URL(containerPath string, shares map[string]string) (string, bool) {
	address, rest, ok := match(containerPath, shares)
	// Nur smb://-Adressen dürfen in der Seite zum Link werden.
	if !ok || !strings.HasPrefix(address, "smb://") {
		return "", false
	}
	address = strings.TrimRight(address, "/")
	for _, part := range rest {
		address += "/" + url.PathEscape(part)
	}
	return address, true
}

// ServerPath liefert den Pfad desselben Ordners auf dem Server. paths ordnet
// Containerpfaden den Ordner auf dem Server zu (Einstellung SERVERPFADE).
func ServerPath(containerPath string, paths map[string]string) (string, bool) {
	dir, rest, ok := match(containerPath, paths)
	if !ok {
		return "", false
	}
	return path.Join(append([]string{dir}, rest...)...), true
}

// match sucht den längsten Eintrag, in dessen Ordner containerPath liegt, und
// gibt seinen Wert und die Ordnernamen darunter zurück.
func match(containerPath string, entries map[string]string) (string, []string, bool) {
	// Ein Name, der kein gültiges UTF-8 ist, kommt nach dem Speichern mit
	// Ersatzzeichen zurück; die Adresse zeigte ins Leere.
	if !utf8.ValidString(containerPath) || strings.ContainsRune(containerPath, utf8.RuneError) {
		return "", nil, false
	}
	containerPath = path.Clean(containerPath)
	best, value := "", ""
	for dir, v := range entries {
		inside := containerPath == dir || strings.HasPrefix(containerPath, strings.TrimSuffix(dir, "/")+"/")
		if inside && len(dir) > len(best) {
			best, value = dir, v
		}
	}
	if best == "" {
		return "", nil, false
	}
	rest := strings.Trim(strings.TrimPrefix(containerPath, best), "/")
	if rest == "" {
		return value, nil, true
	}
	return value, strings.Split(rest, "/"), true
}
