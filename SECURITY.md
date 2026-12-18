# Sicherheitsregeln

Diese Regeln gelten in jedem Projekt, das aus der Vorlage entstanden ist, und sind überall gleich. Was vom Projekt abhängt, etwa an welche Ziele das Programm Daten schicken darf, steht in `docs/Spezifikation.md`.

## Geheimnisse

- Passwörter, Schlüssel und Zugangstoken stehen nie im Repo: nicht im Code, nicht in Tests, Beispielen, Kommentaren, Issues oder Pull Requests.
- Geheimnisse liegen nur dort, wo sie gebraucht werden: in der Zugangsdaten-Datei auf dem Server, in den Einstellungen des Programms oder als GitHub-Geheimnis für die Automatik.
- Geheimnisse erscheinen nie in Protokollausgaben oder Fehlermeldungen und laufen nicht durch das Gespräch mit Claude.
- Der gebaute Container ist in der GitHub-Ablage öffentlich abrufbar. Er enthält nur das Programm, nie Zugangsdaten oder echte Daten.
- Ist ein Geheimnis versehentlich ins Repo gelangt: sofort beim Anbieter ungültig machen und ersetzen, erst danach das Repo bereinigen.

## So wenig Rechte wie möglich

- Das Programm fordert nur die Berechtigungen an, die es tatsächlich braucht. Jede neue Berechtigung wird im Pull Request begründet.
- Zugangstoken bekommen nur die nötigen Rechte und, wo möglich, ein Ablaufdatum.
- Die Automatik in `.github/workflows/` läuft mit den geringstmöglichen Rechten.
- Der Container läuft ohne Administratorrechte.

## Fremder Code

- Keine fremden Programmbibliotheken ohne Not. Jede neue Abhängigkeit wird im Pull Request begründet und auf eine feste Version gesetzt.
- Es wird kein Code zur Laufzeit aus dem Netz nachgeladen oder aus Text zusammengebaut und ausgeführt.
- Jeder gebaute Container wird auf bekannte Sicherheitslücken geprüft; der Container der neuesten Version zusätzlich jede Woche. Eine behebbare Lücke der Schwere „hoch“ oder „kritisch“ wird mit einer neuen Version behoben. Ausnahmen für einzelne Funde gibt es nicht.

## Umgang mit fremden Inhalten

- Alles, was von außen kommt (Webseiten, Antworten von Schnittstellen, Dateien, Eingaben), gilt als nicht vertrauenswürdig und wird geprüft, bevor es verwendet wird.
- Fremde Inhalte werden nur als Text in die Oberfläche eingesetzt, nie als ausführbarer Seiteninhalt.

## Datenfluss

- Daten gehen nur an die in der Spezifikation genannten Ziele.
- Verbindungen zu fremden Systemen laufen verschlüsselt.

## Schreibzugriff auf fremde Systeme

- Das Programm ändert nur Daten, die es selbst angelegt hat. Vor dem Schreiben wird der aktuelle Stand gelesen.
- Jede Änderung lässt sich zurücknehmen.

## Review-Prüfliste (Sicherheit)

- [ ] Die Änderung enthält keine Passwörter, Schlüssel oder Token, auch nicht in Tests und Beispielen.
- [ ] In den Container gelangt nichts Vertrauliches; er ist öffentlich abrufbar.
- [ ] Es kommen keine neuen Berechtigungen hinzu, oder jede ist im Pull Request begründet.
- [ ] Es kommen keine neuen Abhängigkeiten hinzu, oder jede ist begründet und auf eine feste Version gesetzt.
- [ ] Die Suche nach Sicherheitslücken im Container ist grün; kein Fund wurde ausgenommen.
- [ ] Es wird kein Code aus dem Netz nachgeladen oder aus Text ausgeführt.
- [ ] Fremde Inhalte werden geprüft und nur als Text in die Oberfläche eingesetzt.
- [ ] Daten gehen nur an die in der Spezifikation genannten Ziele, und zwar verschlüsselt.
- [ ] Schreibzugriffe treffen nur selbst angelegte Daten; vorher wird der aktuelle Stand gelesen.
- [ ] Geheimnisse tauchen in keiner Protokollausgabe und keiner Fehlermeldung auf.
- [ ] Änderungen an der Automatik erweitern deren Rechte nicht ohne Begründung.
