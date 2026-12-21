// Package web enthält die Dateien der Oberfläche (Seite, Gestaltung, Logo),
// die ins Programm eingebettet werden.
package web

import "embed"

// Files sind die eingebetteten Dateien der Oberfläche.
//
//go:embed index.html style.css app.js logo.svg
var Files embed.FS
