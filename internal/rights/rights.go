// Package rights gibt dem Programm genau ein zusätzliches Recht: Es darf alle
// Ordner und Dateien lesen, auch gesperrte (CAP_DAC_READ_SEARCH). Schreiben
// darf es dadurch nirgends mehr als vorher, und es läuft weiter ohne
// Administratorrechte (docs/Container.md, Abschnitt 2).
//
// Das Recht hängt an der Programmdatei im Container (cmd/dateirecht). Docker
// lässt es nur zu, wenn die Startbeschreibung es mit cap_add erlaubt.
//
// Dasselbe Recht würde auch erlauben, Dateien an den Einbindungen des
// Containers vorbei zu öffnen (open_by_handle_at), auch mit Schreibzugriff.
// Deshalb sperrt das Programm diesen Aufruf für sich selbst, bevor es das
// Recht benutzt.
package rights

import "encoding/binary"

// capDacReadSearch ist die Nummer des Rechts im Linux-Kern.
const capDacReadSearch = 2

// FileCapability ist der Inhalt des Dateimerkmals „security.capability“, das
// der Programmdatei das Recht gibt (Fassung 2 des Formats). Es ist nur als
// „erlaubt“ eingetragen, nicht als „sofort wirksam“: So startet das Programm
// auch dann, wenn die Startbeschreibung das Recht nicht vergibt.
func FileCapability() []byte {
	const revision2 = 0x02000000
	data := make([]byte, 20) // Kopf, dann zweimal (erlaubt, vererbbar)
	binary.LittleEndian.PutUint32(data[0:], revision2)
	binary.LittleEndian.PutUint32(data[4:], 1<<capDacReadSearch)
	return data
}
