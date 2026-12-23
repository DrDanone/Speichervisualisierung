# Hinweise für Claude

Diese Datei liest Claude Code von selbst. Im Chat verweisen die Projektanweisungen des Claude-Projekts hierher (`docs/Projektanweisungen.md`).

## Verbindliche Dateien

- `CONTRIBUTING.md`: Arbeitsweise, Board, Ablauf einer Karte, Modelle
- `SECURITY.md`: Sicherheitsregeln und Sicherheits-Prüfliste
- `docs/Code-Richtlinien.md`: Regeln für den Code
- `docs/Spezifikation.md`: Ziel und Entscheidungen dieses Projekts
- `docs/Serverzugang.md`: Weg auf den Server, Einrichten und Sperren des Zugangs, Abläufe auf dem Server
- `docs/Container.md`: Bau, Prüfung und Ablage des Containers, Startbeschreibungen, Namen und Ports

Widersprechen sich Dateien oder eine Anweisung, bei Markus nachfragen.

## Für wen

Markus ist Auftraggeber und hat keine Programmiererfahrung. Alles, was er liest (Antworten, Issues, Pull Requests, `CHANGELOG.md`, Oberfläche), ist deutsch und ohne Fachsprache geschrieben. Im Code sind Kommentare deutsch, Namen englisch.

## Wichtigste Regeln in Kurzform

- Zu Beginn jeder Unterhaltung diese Datei und das Issue der Karte lesen.
- `main` nie direkt ändern. Jede Karte bekommt einen eigenen Zweig (`feature/…`, `fix/…`, `chore/…`) und einen Pull Request.
- Nie selbst zusammenführen; das macht Markus nach seinem Test.
- Nach jedem Schritt das passende Status-Label setzen; höchstens eine Karte in „In Progress“.
- Commit-Nachrichten beginnen mit `feat:`, `fix:`, `docs:`, `chore:` oder `test:`.
- Neue Logik bekommt Tests; bei Fehlern zuerst ein Test, der den Fehler nachstellt. Tests nie abschalten.
- Keine Passwörter, Schlüssel oder Token ins Repo, in Issues, Pull Requests oder ins Gespräch.
- Alles, was eine Verbindung zum Server braucht, findet in Claude Code statt; aus dem Chat ist der Server nicht erreichbar.
- Eine Unterhaltung pro Karte, eine eigene je Code-Review.
- Jeder abgeschlossene Schritt endet mit der Übergabezeile: nächster Schritt · Chat oder Claude Code · neue Unterhaltung ja/nein · Modell.
- Entsteht eine Regel, die von der Vorlage abweicht: fragen, ob sie auch in die Vorlage soll.

## Kommandos von Markus

| Kommando | Was Claude tut | Wo |
|---|---|---|
| „Projekt einrichten“ | Teil GitHub: Labels anlegen (`feature`, `bug`, `frage`, `wartung` und die Status-Labels aus `CONTRIBUTING.md`), Repo-Name und Board-Nummer in `.github/board.json` eintragen, Kurzname und Ports in den Startbeschreibungen eintragen (`docs/Container.md`, Abschnitt 5), Abschnitt „Projektspezifisch“ unten füllen. Teil Server: Ordner anlegen, Datei für Zugangsdaten mit Platzhaltern, Kachel vorbereiten, Testfassung als App installieren | GitHub-Teil im Chat, Server-Teil in Claude Code |
| „Code Review durchführen“ | Unabhängiges Review in eigener Unterhaltung nach den Prüflisten in `CONTRIBUTING.md` und `SECURITY.md`; Befunde als Kommentar am Pull Request | Chat |
| „Version freigeben“ | Version anlegen (Tag, Release, `CHANGELOG.md`), Markus die neue Versionsnummer nennen (er stößt das Update in ZimaOS selbst an), danach prüfen, berichten. Die Testfassung bleibt stehen | Claude Code |
| „Vorlage abgleichen“ | Pull Request mit den Unterschieden zur Vorlage `DrDanone/projekt-vorlage` anlegen | Chat |

Die Schritte auf dem Server stehen in `docs/Serverzugang.md`, Abschnitte 4 und 5, Einrichten und Umstellen der Testfassung in `docs/Container.md`, Abschnitt 7.

## Server

| Punkt | Angabe |
|---|---|
| Server | Heimserver mit ZimaOS, Programme laufen als Docker-Container |
| Adresse im Heimnetz | feste Adresse, steht nur im Eintrag `heimserver` in `~/.ssh/config` auf dem Mac, nicht im Repo; unterwegs über Netbird |
| Erreichbarkeit von außen | über NGINX möglich, wird pro Projekt entschieden; Einzelheiten stehen nicht im Repo |
| Verbindung | `ssh heimserver` aus Claude Code auf dem Mac. `heimserver` ist ein Eintrag in `~/.ssh/config` auf dem Mac mit Adresse, Benutzer und Schlüssel (Anleitung: `docs/Serverzugang.md`, Abschnitt 3) |
| Benutzer für Claude | eigener Zugang mit eigenem Schlüssel, Kennzeichnung `claude-code`, jederzeit sperrbar. Variante B: Schlüssel am Benutzer von Markus (`docs/Serverzugang.md`, Abschnitt 2) |
| Ordnerschema | ein Datenordner pro Projekt (`/DATA/AppData/<kurzname>`) und einer für die Testfassung (`/DATA/AppData/<kurzname>-test`), jeweils mit Unterordner `daten`; Pfad am 16.11.2026 bestätigt |
| Skripte für den Server | `scripts/server/`: Erkunden, Zugang einrichten und sperren, Probe-Container (`docs/Serverzugang.md`, Abschnitt 7) |
| Container | `<kurzname>` (echter Betrieb) und `<kurzname>-test` (Testfassung, feste App in ZimaOS mit Kachel); im Container hört das Programm immer auf Port 8080 |
| Startbeschreibungen | `docker-compose.zimaos.yml` (echter Betrieb, Markus installiert sie in ZimaOS als eigene App), `scripts/server/testfassung/docker-compose.yml` (Testfassung, Claude installiert sie und stellt sie mit `umstellen.sh pr-<Nummer>` um) und `docker-compose.test.yml` (nur Start-Test der automatischen Prüfung) |
| Bild | `ghcr.io/drdanone/<kurzname>`, öffentlich abrufbar: `pr-<Nummer>` für die Testfassung, `vX.Y.Z` für den echten Betrieb. Nichts Vertrauliches hineinbauen |
| Benutzer im Container | `user: "999:1000"` (Benutzer von Markus und seine Gruppe); Docker-Konfiguration für Claude: `DOCKER_CONFIG=/DATA/AppData/.claude-docker` |
| Zugangsdaten | nur in einer Datei auf dem Server, nie im Repo. Claude legt sie mit Platzhaltern an, Markus trägt die Werte selbst ein |
| Datensicherung | über Markus' eigene Backupstrategie; Claude sichert nichts zusätzlich |

**Zugriffsregel:** Auf die Container dieses Projekts hat Claude vollen Zugriff. Bei allem anderen auf dem Server fragt Claude vorher und nennt immer den Grund, warum der Zugriff nötig ist. Das ist eine Regel, an die Claude sich hält, keine technische Sperre.

Passwörter und Schlüssel stehen nie in dieser Datei. Das Repo ist öffentlich: Adressen, Plattennamen und -größen, belegte Ports und andere Einzelheiten vom Server gehören nicht ins Repo, in Issues oder Pull Requests, sondern nur in die Einstellungsdatei auf dem Server. Beispiele im Repo nehmen Platzhalter wie `<server-adresse>` oder `/media/Platte1`.

## Projektspezifisch

Füllt Claude bei „Projekt einrichten“. Die Seiten und eigene Prüfungen stehen in `scripts/container/projekt.sh` (`docs/Container.md`, Abschnitt 6). In der Vorlage selbst bleibt dieser Abschnitt leer.

| Punkt | Angabe |
|---|---|
| Kurzname | `speichervisualisierung` |
| Port echter Betrieb | 8101 (am 18.12.2026 als frei geprüft) |
| Port Testfassung | 9101 (am 18.12.2026 als frei geprüft) |
| Programmiersprache | Go |
| Testbefehl | `go test ./...` und `node --test web/ring-math.test.js web/list-math.test.js web/history-math.test.js` (die Prüfung auf GitHub läuft zusätzlich `gofmt -l .` und `go vet ./...`) |
| Seiten im Start-Test | `/`, `/alle`, `/groesste`, `/healthz`, `/api/status`, `/api/uebersicht` und `/api/verlauf` (dazu immer `/logo.svg`) |
| Board | 9 (`https://github.com/users/DrDanone/projects/9`), Nummer in `.github/board.json` |
