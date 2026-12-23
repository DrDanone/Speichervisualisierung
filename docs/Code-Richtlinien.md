# Code-Richtlinien

Der allgemeine Teil gilt in jedem Projekt. Den sprachspezifischen Teil ergänzt Claude, sobald die Programmiersprache feststeht.

## Allgemeiner Teil

- Verständliche Namen, Lesbarkeit geht vor Kürze.
- Eine Funktion erledigt eine Aufgabe. Die Kernlogik ist von Oberfläche und Netzzugriffen getrennt, damit sie testbar bleibt.
- Kommentare erklären, warum etwas so gelöst ist. Kommentare sind deutsch, Namen im Code englisch.
- Fehler werden behandelt und verständlich gemeldet, nie stillschweigend übergangen.
- Keine Codereste und keine auskommentierten Blöcke.
- Adressen, Ports und Ähnliches kommen aus Einstellungen und stehen nicht fest im Code.
- Das Programm protokolliert nachvollziehbar, was es tut, ohne Geheimnisse.
- Der Container läuft ohne Administratorrechte, mit festen Versionen seiner Bausteine und einer Selbstprüfung.

## Durchsetzung

- Sobald die Programmiersprache feststeht, baut Claude automatische Formatierung und Stilprüfung in die Prüfung (`.github/workflows/pruefung.yml`) ein.
- Die Review-Prüfliste in `CONTRIBUTING.md` enthält den Punkt „Code-Richtlinien eingehalten“.

## Sprachspezifischer Teil

Go (nur die Standardbibliothek, solange es ohne fremde Bausteine geht).

- Formatierung mit `gofmt`; die Prüfung ist rot, wenn `gofmt -l .` etwas auflistet.
- Stilprüfung mit `go vet ./...`.
- Tests mit dem Paket `testing`, Dateien `*_test.go` neben dem Code; die Prüfung läuft `go test -race ./...`.
- Fehler werden immer mit Zusammenhang zurückgegeben: `fmt.Errorf("Datei lesen: %w", err)`.
- Keine globalen Variablen außer `version` (wird beim Bau gesetzt) und feste, nur gelesene Muster (`regexp.MustCompile`). Einmalig beim Start darf `time.Local` gesetzt werden. Alles andere wird als Parameter übergeben (zum Beispiel `getenv` statt `os.Getenv`), damit es sich testen lässt.
- Das bisschen JavaScript der Oberfläche kommt ohne fremde Bausteine aus. Rechnungen stehen getrennt von der Seite (`web/ring-math.js`, `web/list-math.js`, `web/history-math.js`) und werden mit `node --test web/ring-math.test.js web/list-math.test.js web/history-math.test.js` geprüft.
- Meldungen im Protokoll (`log/slog`) und für Markus sind deutsch, Namen im Code englisch.
- Das Logo liegt zweimal im Repo (`logo.svg` und `web/logo.svg`, weil `embed` nur Dateien aus dem eigenen Ordner einbetten kann). Ein Test stellt sicher, dass beide gleich sind.
