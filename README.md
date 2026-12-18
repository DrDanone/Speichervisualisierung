# projekt-vorlage

Vorlage für neue Softwareprojekte von Markus. Der Standardfall ist ein Docker-Container auf dem ZimaOS-Heimserver. Ein neues Projekt entsteht auf GitHub über „Use this template“.

## Was drinsteckt

| Datei | Inhalt |
|---|---|
| `CONTRIBUTING.md` | Arbeitsweise: Board, Ablauf einer Karte, Zweige und Versionen, Tests, Review, Modelle, Chat oder Claude Code |
| `SECURITY.md` | Sicherheitsregeln und Sicherheits-Prüfliste |
| `CLAUDE.md` | Hinweise für Claude: Kurzfassung der Regeln, Kommandos, Serverangaben, projektspezifische Angaben |
| `docs/Spezifikation.md` | Gerüst für die Spezifikation, gefüllt im Abstimmungsgespräch |
| `docs/Code-Richtlinien.md` | Regeln für den Code |
| `docs/Projektanweisungen.md` | Text für die Projektanweisungen des Claude-Projekts |
| `docs/Container.md` | Bau, Prüfung und Ablage des Containers, Startbeschreibungen, Namen und Ports |
| `docs/Serverzugang.md` | Weg auf den Server, Einrichten und Sperren des Zugangs, Abläufe „Projekt einrichten“ (Teil Server) und „Version freigeben“ |
| `scripts/server/` | Skripte für den Server: Erkunden, Zugang einrichten und sperren, Probe-Container, Testfassung umstellen (`testfassung/`) |
| `Dockerfile`, `cmd/`, `internal/`, `web/`, `logo.svg` | Bauanleitung für den Container und das Go-Programm mit Seiten und Logo |
| `docker-compose.zimaos.yml` | Startbeschreibung für den echten Betrieb als App in ZimaOS, mit Kachel |
| `docker-compose.test.yml` | Startbeschreibung für den Start-Test der automatischen Prüfung |
| `.env.example` | Beispieldatei für Zugangsdaten, ohne Werte |
| `scripts/container/` | Bau und Start-Test mit den Besonderheiten des Projekts (`projekt.sh`), Prüfung der Namen in den Startbeschreibungen, Auswertung der Suche nach Sicherheitslücken |
| `CHANGELOG.md` | Änderungsprotokoll |
| `.github/workflows/board.yml` | Board-Automatik: Karten wandern je nach Status-Label in die passende Spalte |
| `.github/workflows/pruefung.yml` | Automatische Prüfung bei jedem Pull Request: Suche nach Geheimnissen, Bau des Containers und Start-Test, Suche nach Sicherheitslücken, Tests der Automatik und der Skripte |
| `.github/workflows/sicherheit.yml` | Wöchentliche Suche nach Sicherheitslücken im Container der neuesten Version |
| `.github/workflows/ablage.yml` | Legt den geprüften Container bei jedem Pull Request und jeder Version in der GitHub-Ablage ab |
| `.github/dependabot.yml`, `.github/workflows/wartung.yml` | Monatliche Meldung veralteter Bausteine als Karte im Backlog |
| `.github/board.json` | Repo-Name und Nummer des Boards |

Eine Schritt-für-Schritt-Anleitung für neue Projekte folgt in `docs/Neues-Projekt.md`.
