//go:build !(linux && (amd64 || arm64))

package rights

// Restrict tut außerhalb des Servers nichts (zum Beispiel auf dem Mac).
func Restrict() (readAll bool, err error) { return false, nil }
