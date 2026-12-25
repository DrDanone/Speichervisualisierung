# <img src="logo.svg" alt="" width="32" height="32"> Speicher

Eine kleine App für den Heimserver: Sie zeigt, wie voll die Festplatten sind, welche Ordner den Platz brauchen und wie sich das mit der Zeit verändert. Sie läuft als Container auf ZimaOS und wird im Browser aufgerufen.

**Die App liest nur.** Sie löscht, verschiebt und ändert nichts auf den Festplatten. Wer etwas löschen will, öffnet den Ordner aus der App im Finder und löscht dort von Hand.

Diese Beschreibung gilt für den neuesten Stand im Repo. Was davon schon in einer freigegebenen Version steckt, steht im [Änderungsprotokoll](CHANGELOG.md).

## Was die App zeigt

- **Übersicht** (Startseite): Summe über alle Festplatten und je Platte belegt, frei und gesamt. Ab 90 % ist eine Platte als „fast voll“ markiert. Ist eine Platte nicht erreichbar oder hatte sie Lesefehler, steht das auf ihrer Karte.
- **Ringgrafik zum Hineinklicken**, für alle Platten zusammen oder für eine: Ein Klick auf einen Ordner macht ihn zur Mitte, ein Klick in die Mitte führt zurück. Der freie Platz lässt sich mit anzeigen.
- **Größte Dateien und Ordner:** die 100 größten, für alle Platten oder eine, sortierbar und nach Namen durchsuchbar.
- **Verlauf:** Belegung über 30 Tage, 90 Tage oder 1 Jahr, die am stärksten gewachsenen und geschrumpften Ordner und eine Schätzung, wann der Server voll ist (ab 14 Tagen Daten).
- **Zustand der Platten:** Anschlussart, Temperatur, Zustand, Betriebsstunden und bei SSDs die verbleibende Lebensdauer. Für die meisten dieser Werte braucht es ein [kleines Zusatzskript](#messwerte-der-platten).
- **„Im Finder öffnen“** und **„Pfad kopieren“** zu den Ordnern, wenn die passenden [Einstellungen](#einstellungen) gesetzt sind.

Eingelesen wird jede Nacht von selbst und auf Knopfdruck („Jetzt neu einlesen“). War der Server zur geplanten Zeit aus, wird das beim nächsten Start nachgeholt. Die Seite zeigt immer den letzten fertigen Stand und von wann er ist. Größen sind wie im Finder und in ZimaOS gerechnet (1 TB = 1000 GB).

## Sicherheit

- Die Festplatten sind nur zum Lesen eingebunden. ZimaOS schützt dabei nur die oberste Ebene; was in einer Platte zusätzlich eingehängt ist, wird verdeckt oder muss vor dem Installieren geklärt werden ([docs/Container.md](docs/Container.md), Abschnitte 9 und 13).
- Die App läuft ohne Administratorrechte. Als einziges Zusatzrecht darf sie auch gesperrte Ordner **lesen**, damit ihr Platz mitgezählt wird.
- **Es gibt keine Anmeldung.** Wer die Seite erreicht, sieht alle Ordner- und Dateinamen, auch die aus gesperrten Ordnern. Die App gehört deshalb nur ins Heimnetz (unterwegs über ein VPN wie Netbird), nicht offen ins Internet.
- Die App schickt keine Daten nach außen.

Die Regeln dazu stehen in [SECURITY.md](SECURITY.md).

## Einrichten

Die App ist auf den Heimserver dieses Projekts zugeschnitten. Markus muss dafür nichts selbst ausfüllen: Claude bereitet alles vor.

1. Auf dem Server liegt der Datenordner `/DATA/AppData/speichervisualisierung` mit dem Unterordner `daten` und der Einstellungsdatei `.env` (Vorlage: [.env.example](.env.example)).
2. Claude erzeugt aus [docker-compose.zimaos.yml](docker-compose.zimaos.yml) die Installationsdatei mit den echten Festplatten. Im Repo stehen nur Platzhalter, weil es öffentlich ist ([docs/Container.md](docs/Container.md), Abschnitt 13).
3. Markus installiert diese Datei in ZimaOS als eigene App. Danach gibt es die Kachel „Speicher“; die Seite läuft auf Port 8101.

Eine neue Version trägt Markus in den Einstellungen der App ein. Verlangt eine Version eine neue Startbeschreibung, wird die App einmal neu eingerichtet; das steht dann im Änderungsprotokoll.

Die App startet nur, wenn alle eingetragenen Festplatten angeschlossen sind. Mehr dazu in [docs/Container.md](docs/Container.md), Abschnitt 12.

### Messwerte der Platten

Temperatur, Zustand, Lebensdauer und Betriebsstunden darf die App nicht selbst abfragen. Das übernimmt ein kleines Skript auf dem Server, das alle 30 Minuten läuft und das Markus einmal mit dem Administrator-Passwort einrichtet. Die App liest nur seine Ergebnisse ([docs/Container.md](docs/Container.md), Abschnitt 14). Ohne das Skript zeigt sie nur, was ohne besondere Rechte zu sehen ist.

### Einstellungen

Sie stehen in der Datei `.env` auf dem Server; Form und Beispiele erklärt [.env.example](.env.example).

| Einstellung | Wofür | Standard |
|---|---|---|
| `PLATTEN` | Welche Festplatten gezeigt werden | muss gesetzt sein |
| `FREIGABEN` | Netzwerkfreigaben für „Im Finder öffnen“ | ohne Angabe fehlt der Knopf |
| `SERVERPFADE` | Ordner auf dem Server für „Pfad kopieren“ | ohne Angabe fehlt der Knopf |
| `EINLESEN_UM` | Uhrzeit des nächtlichen Einlesens | `03:00` |
| `TZ` | Zeitzone | `Europe/Berlin` |

## Für die Entwicklung

Das Programm ist in Go geschrieben und braucht keine fremden Bausteine. Die Oberfläche besteht aus HTML, CSS und etwas JavaScript und ist in das Programm eingebaut.

```bash
# Tests (Go 1.27 und Node.js)
go test ./...
node --test web/ring-math.test.js web/list-math.test.js web/history-math.test.js

# Stilprüfung
gofmt -l .
go vet ./...

# Auf dem eigenen Rechner starten, danach http://localhost:8080
# Beide Ordner müssen schon vorhanden sein.
PLATTEN="test=Test=/pfad/zu/einem/ordner" DATEN_ORDNER=/pfad/fuer/ergebnisse go run ./cmd/speicher

# Container bauen und Start-Test (braucht Docker)
sh scripts/container/pruefen.sh
```

| Ordner | Inhalt |
|---|---|
| `cmd/`, `internal/` | Das Programm: Einlesen, Verlauf, Zeitplan, Webseiten |
| `web/` | Seiten, Aussehen und JavaScript |
| `scripts/container/` | Bau und Start-Test |
| `scripts/server/` | Skripte für den Server, die Testfassung und die Messwerte der Platten |
| `.github/` | Automatische Prüfung, Ablage des Containers, Board |

Jeder Pull Request wird automatisch geprüft. Der geprüfte Container landet als `pr-<Nummer>` in der GitHub-Ablage und lässt sich in der Testfassung ausprobieren, jede Version als `vX.Y.Z`.

## Unterlagen

| Datei | Inhalt |
|---|---|
| [docs/Spezifikation.md](docs/Spezifikation.md) | Ziel und Entscheidungen |
| [CHANGELOG.md](CHANGELOG.md) | Was in welcher Version neu ist |
| [docs/Container.md](docs/Container.md) | Bau, Prüfung, Startbeschreibungen, Testfassung |
| [docs/Serverzugang.md](docs/Serverzugang.md) | Weg auf den Server und Abläufe dort |
| [docs/Code-Richtlinien.md](docs/Code-Richtlinien.md) | Regeln für den Code |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Arbeitsweise mit Board, Karten und Versionen |
| [SECURITY.md](SECURITY.md) | Sicherheitsregeln |
| [CLAUDE.md](CLAUDE.md) | Hinweise für Claude |

Das Projekt ist aus der Vorlage [DrDanone/projekt-vorlage](https://github.com/DrDanone/projekt-vorlage) entstanden.
