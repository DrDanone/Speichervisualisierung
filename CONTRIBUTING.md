# Arbeitsweise

Diese Regeln gelten in jedem Projekt, das aus der Vorlage entstanden ist. Die verbindliche Fassung steht in der Vorlage (`DrDanone/projekt-vorlage`); mit „Vorlage abgleichen“ kommen Änderungen in die einzelnen Projekte.

Rollen: **Markus** ist Auftraggeber, testet und gibt frei. **Claude** entwickelt.

Alles, was Markus liest (Pull Requests, Issues, Änderungsprotokoll, Oberfläche), ist deutsch und ohne Fachsprache geschrieben.

## 1. Board

Jedes Feature und jeder Fehler ist ein GitHub-Issue mit dem Label `feature`, `bug` oder `frage` und liegt als Karte auf dem Kanban-Board des Projekts.

| Spalte | Bedeutung | Status-Label |
|---|---|---|
| Backlog | Ideen und unfertig beschriebene Issues | `status: backlog` |
| Ready | Die Beschreibung ist klar, es kann losgehen | `status: ready` |
| In Progress | Es wird gerade programmiert | `status: in progress` |
| In Review | Das Code-Review steht aus | `status: in review` |
| Ready Pull Request | Review abgeschlossen oder bewusst übersprungen; der Pull Request wartet auf Test und Zusammenführen durch Markus | `status: ready pull request` |
| Done | In `main` zusammengeführt, Issue geschlossen | kein Label, Issue ist geschlossen |

Regeln:

- Claude setzt nach jedem Schritt das passende Status-Label. Ein Issue trägt immer nur ein Status-Label.
- Es ist höchstens eine Karte gleichzeitig in „In Progress“.
- Ein Issue beschreibt ein Feature oder einen Fehler. Die Karten werden nicht in viele kleine zerlegt; große Features bekommen Unterpunkte als Abhakliste im Issue.
- Braucht Claude eine Antwort von Markus, bekommt das Issue zusätzlich das Label `frage` und bleibt in seiner Spalte.
- Fehler laufen durch denselben Ablauf wie Features.
- Karten für veraltete Bausteine legt die Automatik einmal im Monat selbst an, mit dem Label `wartung` (Abschnitt 9).

## 2. Board-Automatik

Die Automatik `.github/workflows/board.yml` verschiebt die Karte in die Spalte, die dem Status-Label entspricht:

- Wird ein Status-Label gesetzt, wandert die Karte in die gleichnamige Spalte, und andere Status-Labels am Issue werden entfernt.
- Ein neues Issue ohne Status-Label landet im Backlog und bekommt das Label `status: backlog`.
- Ein geschlossenes Issue wandert nach „Done“ und verliert sein Status-Label.
- Ein wieder geöffnetes Issue wandert in die Spalte seines Status-Labels, ohne Label in den Backlog.
- Die Spalten werden über ihren Namen gefunden. Sie müssen deshalb genau so heißen wie in der Tabelle oben (Groß- und Kleinschreibung ist egal). Fehlt eine Spalte, meldet die Automatik das und ändert nichts.

Einzurichten pro Projekt:

- Geheimnis `PROJECT_TOKEN` im Repo: ein klassischer GitHub-Zugangsschlüssel mit den Rechten „project“ und „repo“. Markus trägt ihn ein.
- Repo-Name und Board-Nummer (aus der Adresse des Boards, `.../projects/<Nummer>`) in `.github/board.json`. Claude trägt sie bei „Projekt einrichten“ ein. Solange dort noch das Repo der Vorlage steht, tut die Automatik nichts; so landen Karten eines neuen Projekts nie auf dem Board der Vorlage.

## 3. Ablauf einer Karte

| Schritt | Was passiert | Wo |
|---|---|---|
| 1. Backlog → Ready | Die Beschreibung nennt Ziel, Umfang und woran „fertig“ zu erkennen ist | Chat |
| 2. Ready → In Progress | Claude legt einen eigenen Zweig an und programmiert. `main` wird nie direkt geändert | Chat |
| 3. In Progress → In Review | Claude legt einen Pull Request als Entwurf an. Die Beschreibung nennt, was sich ändert, warum, wie Markus es testet und welches Issue dazugehört. Die automatische Prüfung läuft | Chat |
| 4. Review | Markus löst es mit „Code Review durchführen“ aus oder überspringt es bewusst. Das Review ist ein unabhängiger Durchgang in einer eigenen Unterhaltung nach den Prüflisten in Abschnitt 6 und in `SECURITY.md`. Die Befunde stehen als Kommentar am Pull Request. Mit Befunden geht die Karte zurück nach „Ready“, die Kommentare sind dann die Aufgabenbeschreibung. Ohne Befunde geht sie weiter | Chat |
| 5. In Review → Ready Pull Request | Nur wenn die automatische Prüfung grün ist. Der Pull Request wird vom Entwurf zum fertigen Pull Request | Chat |
| 6. Testfassung | Claude stellt die Testfassung auf dem Server auf die Fassung `pr-<Nummer>` aus der GitHub-Ablage um und schreibt die Adresse in den Pull Request | Claude Code |
| 7. Test und Zusammenführen | Markus testet nach den Schritten in der Beschreibung und führt den Pull Request selbst zusammen. Claude führt nie zusammen | Browser, GitHub |
| 8. Done | Nach dem Zusammenführen wird das Issue geschlossen | von selbst |
| 9. „Version freigeben“ | Auf Markus' Kommando legt Claude die Version an; GitHub baut sie und legt sie in der GitHub-Ablage ab. Markus trägt die neue Versionsnummer in ZimaOS ein. Danach prüft Claude den echten Container und berichtet | Claude Code, ZimaOS |

Die Testfassung ist eine feste App in ZimaOS neben dem echten Container (`<kurzname>-test`), mit eigener Kachel, eigenem Port und eigenen Daten, und ist nur über Serveradresse und Port erreichbar. Bei jedem Umstellen beginnt sie mit frischen Daten und dem Grundstand des Projekts (Konto, Beispieldaten), damit Markus nichts neu einrichten muss; echte Daten nur, wenn Markus das im Einzelfall wünscht (`docs/Container.md`, Abschnitt 7).

Die Vorversion des Programms bleibt beim Aktualisieren auf dem Server, damit ein Rückweg möglich ist. Ändert eine Version das Format der gespeicherten Daten, steht eine deutliche Warnung im Pull Request.

### Übergabezeile

Jeder abgeschlossene Schritt endet mit einer Zeile für Markus:

> **Weiter:** nächster Schritt · Chat oder Claude Code · neue Unterhaltung ja/nein · Modell

## 4. Zweige, Commits, Versionen

- Zweignamen: `feature/<kurzname>`, `fix/<kurzname>`, `chore/<kurzname>`.
- Commit-Nachrichten beginnen mit `feat:`, `fix:`, `docs:`, `chore:` oder `test:`.
- Versionen folgen dem Muster `vX.Y.Z`, eine Version pro abgeschlossenem Paket. Eine Version bekommt ein Tag, einen GitHub-Release und einen Eintrag in `CHANGELOG.md` (deutsch: neu, behoben, geändert).
- Eine Version wird erst angelegt, nachdem Markus sie getestet und freigegeben hat.

## 5. Automatische Tests

- **Kernlogik:** Jede Funktion mit eigener Logik bekommt automatische Tests.
- **Fehler:** Erst ein Test, der den Fehler nachstellt, dann die Korrektur.
- **Prüfung:** `.github/workflows/pruefung.yml` läuft bei jedem Pull Request und muss grün sein, bevor eine Karte nach „Ready Pull Request“ darf. Fest enthalten sind die Suche nach eingecheckten Passwörtern und Schlüsseln, der Bau des Containers, ein Start-Test und die Suche nach bekannten Sicherheitslücken im gebauten Container. Dazu kommen pro Projekt die Tests und die Stilprüfung der gewählten Programmiersprache.
- **Start-Test:** Welche Seiten der Start-Test abruft und was er zusätzlich prüft, legt jedes Projekt in `scripts/container/projekt.sh` fest (`docs/Container.md`, Abschnitt 6).
- **Sicherheitslücken:** Hat der gebaute Container eine bekannte Sicherheitslücke der Schwere „hoch“ oder „kritisch“, für die es eine behobene Fassung gibt, ist die Prüfung rot (`docs/Container.md`, Abschnitt 11).
- **Ablage:** `.github/workflows/ablage.yml` legt den Container bei jedem Pull Request (Fassung `pr-<Nummer>`) und bei jeder Version (Fassung `vX.Y.Z`) in der GitHub-Ablage ab, aber nur, wenn er den Start-Test bestanden hat und die Suche nach Sicherheitslücken grün ist. Einzelheiten: `docs/Container.md`.
- **Oberfläche:** Was sich nicht automatisch prüfen lässt, steht als Testschritte für Markus im Pull Request.
- Tests werden nie abgeschaltet oder übersprungen, um die Prüfung grün zu bekommen.

## 6. Review-Prüfliste (allgemein)

- [ ] Die Änderung erfüllt das Issue und widerspricht der Spezifikation (`docs/Spezifikation.md`) nicht.
- [ ] Der Umfang passt zum Issue, es sind keine sachfremden Änderungen dabei.
- [ ] Neue Logik hat Tests; bei einer Fehlerkorrektur gibt es einen Test, der den Fehler nachstellt.
- [ ] Die automatische Prüfung ist grün.
- [ ] Fehlerfälle sind behandelt: Netz nicht erreichbar, unerwartete Antworten, leere Eingaben.
- [ ] Texte, die Markus sieht, sind deutsch und verständlich.
- [ ] Die Pull-Request-Beschreibung enthält nachvollziehbare Testschritte.
- [ ] `CHANGELOG.md` und, wo nötig, die Spezifikation sind angepasst.
- [ ] Die Code-Richtlinien sind eingehalten (`docs/Code-Richtlinien.md`).
- [ ] Die Sicherheits-Prüfliste ist abgearbeitet (`SECURITY.md`).

## 7. Chat oder Claude Code

**Im Chat des Claude-Projekts**

- Abstimmungsgespräch, Spezifikation, Logo-Entwürfe
- Programmieren, Pull Requests, Status-Labels, Code-Review
- „Projekt einrichten“, Teil GitHub
- „Vorlage abgleichen“

**In Claude Code auf dem Mac (alles, was eine Verbindung zum Server braucht)**

- Serverzugang einrichten und prüfen
- „Projekt einrichten“, Teil Server
- Testfassung einrichten und umstellen
- „Version freigeben“ (das Update des echten Containers stößt Markus in ZimaOS an)
- Fehlersuche auf dem Server

Aus dem Chat ist der Server nicht erreichbar. Claude Code wiederum sieht das Gedächtnis und die Dokumente des Claude-Projekts nicht. Der Stand muss deshalb immer im Repo stehen: `CLAUDE.md`, `docs/Spezifikation.md`, Issues und Pull Requests. Der Chat liest `CLAUDE.md` nicht von selbst; die Projektanweisungen des Claude-Projekts (`docs/Projektanweisungen.md`) verweisen deshalb auf die Dateien im Repo.

## 8. Modelle und Unterhaltungen

| Stufe | Heute (Stand 11/2026) | Wofür | Wo |
|---|---|---|---|
| Das stärkste Modell | Fable 5.2 | Abstimmungsgespräch, Spezifikation, Logo-Entwürfe, Code-Review | Chat |
| Das stärkste Modell | Fable 5.2 | Fehlersuche auf dem Server | Claude Code |
| Eine Stufe darunter | Opus 5.5 | Programmieren einer Karte | Chat |
| Eine weitere darunter | Sonnet 5.5 | Kleine Änderungen, „Vorlage abgleichen“ | Chat |
| Eine weitere darunter | Sonnet 5.5 | Einrichten auf dem Server, Testfassung, Ausrollen | Claude Code |

- Ist die Grenze für das stärkste Modell erreicht, eine Stufe tiefer weiterarbeiten.
- Chat und Claude Code zehren vom selben Kontingent; stärkere Modelle verbrauchen es schneller.
- Eine neue Unterhaltung pro Karte, eine eigene je Code-Review. Der Stand steht in Issue, Pull Request und Spezifikation.
- Gibt es neue Modelle, ändert sich nur die Spalte „Heute“.

## 9. Wartung und Pflege

- GitHub meldet einmal im Monat veraltete Bausteine: Am Monatsersten entsteht für jede Aktualisierung ein Vorschlag als Pull Request, am Tag darauf eine Karte im Backlog mit dem Label `wartung`, die alle Vorschläge auflistet. Nichts aktualisiert sich von selbst.
- Die Wartungskarte durchläuft den normalen Ablauf. Statt selbst zu programmieren, prüft Claude die Vorschläge, fasst für Markus zusammen, was sich ändert, und nennt Testschritte. Markus testet und führt zusammen.
- GitHub prüft jede Woche den Container der neuesten Version auf bekannte Sicherheitslücken (`docs/Container.md`, Abschnitt 11). Ist der Lauf rot, entsteht eine Karte mit dem Label `bug`. Behoben wird ein Fund mit einer neuen Version, nicht mit einer Ausnahme. Vorschläge der monatlichen Meldung, die eine Sicherheitslücke schließen, werden vorgezogen.
- Die Vorlage ist die verbindliche Fassung der Regeln. Auf das Kommando „Vorlage abgleichen“ legt Claude im jeweiligen Projekt einen Pull Request mit den Unterschieden an.
- Entsteht in einem Projekt eine Regel, die von der Vorlage abweicht, fragt Claude, ob sie auch in die Vorlage soll. Ohne Markus' Ja bleibt sie eine Besonderheit dieses Projekts.
