//go:build linux

// Dateirecht läuft nur beim Bau des Containers (Dockerfile): Es trägt an der
// Programmdatei ein, dass sie gesperrte Ordner lesen darf (internal/rights).
//
// Aufruf: dateirecht <Programmdatei>
package main

import (
	"fmt"
	"os"
	"syscall"

	"github.com/drdanone/speichervisualisierung/internal/rights"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Aufruf: dateirecht <Programmdatei>")
		os.Exit(2)
	}
	if err := syscall.Setxattr(os.Args[1], "security.capability", rights.FileCapability(), 0); err != nil {
		fmt.Fprintf(os.Stderr, "Dateirecht an %s nicht gesetzt: %v\n", os.Args[1], err)
		os.Exit(1)
	}
}
