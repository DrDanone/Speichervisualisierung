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

Wird pro Projekt ergänzt: Programmiersprache, Werkzeug für Formatierung und Stilprüfung, Testwerkzeug, Besonderheiten.
