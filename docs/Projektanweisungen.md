# Projektanweisungen für das Claude-Projekt

Der Chat in der Claude-App liest die Dateien im Repo nicht von selbst. Deshalb bekommt jedes Claude-Projekt kurze Projektanweisungen, die auf die Regeln im Repo verweisen. Die Regeln selbst stehen nur im Repo; so bringt „Vorlage abgleichen“ geänderte Regeln in jedes Projekt, ohne dass die Projektanweisungen neu eingefügt werden müssen.

## So geht's

1. Den Text unten kopieren.
2. Die drei Platzhalter ersetzen:
   - `<Kurzname>` und `<kurzname>`: der Kurzname des Projekts, zum Beispiel `wetter`
   - `<Nummer>`: die Nummer aus der Adresse des Boards (`github.com/users/DrDanone/projects/<Nummer>`)
3. In der Claude-App im Claude-Projekt unter „Projektanweisungen“ einfügen und speichern.

## Text

```
Claude-Projekt für <Kurzname>: Repo DrDanone/<kurzname>, Board github.com/users/DrDanone/projects/<Nummer>.

- Verbindlich sind die Dateien im Repo: CLAUDE.md, CONTRIBUTING.md, SECURITY.md, docs/Code-Richtlinien.md und docs/Spezifikation.md. Zu Beginn jeder Unterhaltung CLAUDE.md und das Issue der Karte lesen.
- Markus ist Auftraggeber ohne Programmiererfahrung: alles, was er liest, deutsch und ohne Fachsprache.
- Eine Unterhaltung pro Karte, eine eigene je Code-Review.
- main nie direkt ändern, nie selbst zusammenführen.
- Alles mit SSH zum Server findet in Claude Code statt; aus dem Chat ist der Server nicht erreichbar.
- Jeder abgeschlossene Schritt endet mit der Übergabezeile: nächster Schritt, Chat oder Claude Code, neue Unterhaltung ja/nein, Modell.
- Weicht eine neue Regel von der Vorlage ab, fragen, ob sie auch in die Vorlage soll.
```
