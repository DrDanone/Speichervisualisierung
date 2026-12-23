// Package web enthält die Dateien der Oberfläche (Seite, Gestaltung, Logo),
// die ins Programm eingebettet werden.
package web

import "embed"

// Files sind die eingebetteten Dateien der Oberfläche.
//
//go:embed index.html platte.html alle.html groesste.html teile.html style.css app.js ring.js ring-math.js buttons.js list.js list-math.js history.js history-math.js logo.svg
var Files embed.FS
