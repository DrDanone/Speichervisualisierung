# Spezifikation: Speichervisualisierung

Stand: 18.12.2026 · Ergebnis des Abstimmungsgesprächs · Status: abgestimmt

Dieses Gerüst füllen Markus und Claude im Abstimmungsgespräch zu Beginn des Projekts. Es ist neben `CLAUDE.md` die wichtigste Grundlage für alle Karten.

## 1. Ziel

Markus' Heimserver mit ZimaOS hat mehrere Festplatten. Das Programm zeigt auf einen Blick:

- eine **Gesamtübersicht** über alle Festplatten zusammen: belegt, frei, und welche Platte wie viel beiträgt,
- **pro Festplatte** eine eigene Ansicht: belegt, frei und die Aufteilung auf die Ordner,
- welche Ordner wie viel Platz brauchen, als Ringgrafik, in die man hineinklicken kann (Ordner in Ordner), sowohl in der Gesamtübersicht als auch pro Festplatte,
- wo die größten Ordner und Dateien liegen,
- wie sich die Belegung über die Wochen verändert.

Das Programm **liest nur**. Es löscht, verschiebt und ändert nichts. Wer etwas löschen will, öffnet den Ordner mit einem Knopf im Finder auf dem Mac und löscht dort von Hand.

Nutzer: nur Markus.

## 2. Umgebung

| Punkt | Angabe |
|---|---|
| Kurzname | `speichervisualisierung` (muss zum Repo-Namen passen) |
| Programmiersprache | Go (siehe E1) |
| Erreichbarkeit | nur Serveradresse und Port im Heimnetz, unterwegs über Netbird; keine eigene Adresse über NGINX |
| Port echter Betrieb / Testfassung | 8101 / 9101, am 18.12.2026 auf dem Server als frei geprüft (`ss -ltn`) |
| Fremde Systeme, mit denen das Programm spricht | keine. Es liest nur die Festplatten des Servers, die ihm schreibgeschützt bereitgestellt werden |

### Festplatten (Erkundung am 18.12.2026)

Das Repo ist öffentlich. Die echten Platten, ihre Größen, Einhängepunkte und Freigaben stehen deshalb **nicht** hier, sondern nur in der Einstellungsdatei `.env` auf dem Server (Einstellungen `PLATTEN` und `FREIGABEN`, Karte #4) und in der Startbeschreibung, die Markus in ZimaOS installiert; deren Platten setzt `scripts/server/startbeschreibung.sh` ein (`docs/Container.md`, Abschnitt 13). Die Tabelle zeigt den Aufbau an einem Beispiel:

| Name für die Anzeige | Einhängepunkt auf dem Server | Pfad im Container | Freigabe für den Finder |
|---|---|---|---|
| Platte 1 | `/media/Platte1` | `/platten/platte1` | `smb://<server-adresse>/Platte1` |
| Platte 2 | `/media/Platte2` | `/platten/platte2` | `smb://<server-adresse>/Platte2` |
| Systemplatte | `/DATA` | `/platten/system` | `smb://<server-adresse>/<Freigabe der Systemplatte>` |

Befunde der Erkundung, die für das Programm wichtig sind:

- Mehrere Zusatzplatten hängen per USB am Server, die Systemplatte ist intern. Die Dateisysteme sind gemischt (unter anderem exFAT, btrfs, ext4); das Programm darf sich auf keines verlassen.
- Weitere Freigaben auf dem Server zeigen auf Unterordner der Platten und sind nur Abkürzungen auf dieselben Platten. Der Finder-Knopf nimmt immer die Freigabe der ganzen Platte.
- Speicherart: kein RAID (`/proc/mdstat` leer), kein ZFS, kein mergerfs. Die Anzeige ist deshalb **pro Einhängepunkt** und gleichzeitig pro Platte.

**Rechenweise von ZimaOS.** Ein Vergleich der ZimaOS-Anzeige mit `df -B1` für eine Platte ergab: ZimaOS rechnet mit 1000er-Einheiten (TB, nicht TiB), und „verfügbar“ ist der Wert `avail`. Die Anzeige im Programm nimmt dieselben Werte und Einheiten. Bei btrfs und exFAT gibt es keine abgezogene Reserve. Für die Systemplatte (ext4) konnte die Reserve ohne Administratorrecht nicht gelesen werden; dort bitte beim Abgleich in Karte #5 die Zahlen aus ZimaOS gegenprüfen.

**Doppelt eingebundene Bereiche.** Jede Zusatzplatte hängt mehrfach im Server: unter `/media/<Name>`, unter `/DATA/.media/<Name>` und unter `/var/lib/casaos_data/.media/<Name>` (gleiche Quelle, gleiches Dateisystem). `/DATA` ist eine eigene Platte und enthält mit `/DATA/.media` die Bindungen der Zusatzplatten noch einmal. Regel: Das Programm liest nur die Einhängepunkte aus der Einstellung `PLATTEN`, bei `/DATA` ohne `.media`, damit nichts doppelt zählt. `.docker` (Docker-Daten) ist in der Startbeschreibung verdeckt, weil darunter ohne Schreibschutz Ordner anderer Programme hängen. `.swapfile` (Auslagerungsdatei) wird **mitgezählt**, weil sie wirklich Platz belegt und ZimaOS sie ebenfalls als belegt zählt (Entscheidung von Markus am 22.12.2026). Weitere Ordner in `/media`, die keine eingehängten Platten sind, liegen auf der Systemplatte und werden nicht als Platte gezeigt; ebenso die EFI-Startpartition.

**Einhängen beim Start.** Beim letzten Start vor der Erkundung waren die USB-Platten nur wenige Sekunden vor Docker eingehängt. Das ist knapp. Fehlt ein Einhängepunkt beim Start des Containers, startet er nicht; kommt eine Platte später, sieht er nur einen leeren Ordner. Das Programm muss deshalb eine leere oder fehlende Platte erkennen und anzeigen („nicht eingehängt“), statt 0 Byte zu melden.

**Testplatten.** Die Testfassung sieht nur Testdaten: zwei kleine Ordner unter `/DATA/AppData/speichervisualisierung-test/testplatten` auf der Systemplatte (Entscheidung von Markus am 18.12.2026, App-Daten gehören nach AppData). Der Finder-Knopf lässt sich auch dort prüfen, über die Freigabe der Systemplatte. Angelegt werden sie in Karte #4.

## 3. Entscheidungen

| Nr. | Frage | Entscheidung |
|---|---|---|
| E1 | Programmiersprache | Go: liest sehr viele Dateien schnell, braucht kaum fremde Bausteine, ergibt einen kleinen Container |
| E2 | Wie kommt das Programm an die Festplatten? | Die Ordner der Festplatten werden dem Container **nur lesend** bereitgestellt (`:ro`). Welche Ordner genau, steht in der Startbeschreibung auf dem Server; den Aufbau zeigt die Tabelle „Festplatten“ in Abschnitt 2. Auch gesperrte Ordner darf es lesen, sonst nichts (Entscheidung von Markus am 23.12.2026, `docs/Container.md`, Abschnitt 2) |
| E3 | Wann wird gezählt? | Einmal pro Nacht von selbst, zusätzlich mit einem Knopf „Jetzt neu einlesen“. Die Anzeige nutzt immer den letzten fertigen Stand und zeigt, von wann er ist. Ein Einlesen, das ausfiel, weil Server oder App aus waren, wird beim nächsten Start nachgeholt (22.12.2026) |
| E4 | Wo liegen die Ergebnisse? | Im Datenordner des Programms (`/DATA/AppData/speichervisualisierung/daten`), auch der Verlauf für die Wochenansicht |
| E5 | Wie geht es in den Finder? | Jeder Ordner bekommt einen Knopf „Im Finder öffnen“, der auf die Netzwerkfreigabe des Servers zeigt (`smb://…`). Der Mac öffnet den Ordner dann im Finder. Die Freigaben stehen in der Einstellung `FREIGABEN` auf dem Server. Probe am 18.12.2026: eine Adresse mit Unterordner und `%20` für Leerzeichen öffnet im Finder genau diesen Unterordner. Der Knopf zeigt auf die Freigabe der ganzen Platte plus Unterpfad. „Pfad kopieren“ nimmt den Ordner auf dem Server aus der freiwilligen Einstellung `SERVERPFADE` (Karte #9) |
| E6 | Anmeldung | Keine eigene Anmeldung, weil die Seite nur im Heimnetz und über Netbird erreichbar ist |
| E7 | Board | Keine zusätzliche Automatik für das Verschieben von Hand. Claude setzt die Status-Labels, die Karten wandern dann von selbst |
| E8 | Mehrere Festplatten | Die Startseite zeigt die Summe aller Platten und je Platte einen Balken. Ein Klick auf eine Platte öffnet ihre eigene Ringgrafik. Welche Platten es gibt, liest das Programm aus den bereitgestellten Ordnern; die Zuordnung steht in den Einstellungen auf dem Server. Es gibt keinen RAID-, ZFS- oder mergerfs-Verbund; jede Platte ist einzeln eingebunden und zählt für sich. Ein Eintrag der Tabelle ist eine Platte (ein Einhängepunkt auf einem eigenen Dateisystem) |

**Darstellung der Ringgrafik** (nach Markus' Test am 23.12.2026): Ordner in kräftigen Farben, Dateien in einem hellen Ton derselben Farbe. Beim Blick auf eine ganze Platte oder alle Platten erscheint der freie Platz als eigenes, abgesetztes Stück im Ring; jede Platte zählt dabei einmal. Er lässt sich ausblenden. Neben dem Ring steht kurz, was innen und außen zu sehen ist.

## 4. Grenzen

- **Gesperrte Ordner** (Entscheidung von Markus am 23.12.2026): Das Programm läuft als Benutzer von Markus (Nummer 999), darf aber zusätzlich alle Ordner und Dateien lesen, auch die des Administrators. Ihr Platz wird mitgezählt, und ihre Namen sieht jeder im Heimnetz, der die Seite öffnet. Ändern kann es dadurch nichts. Rechte auf dem Server werden nicht geändert. Weiterhin nicht aufgeschlüsselt wird, was auf der Systemplatte verdeckt ist (`.docker` und `.media`); deshalb bleibt dort eine Differenz zu dem, was ZimaOS als belegt anzeigt.
- **Papierkörbe:** Auf jeder Platte liegt ein Ordner `.trash` (ZimaOS-Papierkorb). Er belegt Platz und wird deshalb mitgezählt; er erscheint als eigener Ordner `.trash`, so dass man sieht, wie viel der Papierkorb belegt (entschieden in Karte #5).
- **Doppelt eingebundene Bereiche:** siehe Abschnitt 2, Tabelle „Festplatten“.
- **Platten-Gesundheit** (Karte #12, Entscheidung von Markus am 23.12.2026): Jede Platte zeigt Anschlussart, Temperatur, Zustand, verbleibende Lebensdauer (nur SSDs) und Betriebsstunden. Das Programm selbst fragt die Platten nie und bekommt dafür keine neuen Rechte. Ein kleines Skript auf dem Server, das Markus einmal mit Administratorrechten einrichtet, legt die Werte als Dateien ab, die das Programm nur liest (`docs/Container.md`, Abschnitt 14). Ohne das Skript zeigt es nur, was ohne Rechte zu sehen ist.
- **Erlaubte Datenziele:** An diese Ziele darf das Programm Daten schicken (siehe `SECURITY.md`, „Datenfluss“):
  - keine. Das Programm schickt nichts nach außen, es zeigt seine Seite nur dem Browser, der sie aufruft.
- **Nicht Teil des Projekts:** Löschen, Verschieben oder Aufräumen von Dateien; doppelte Dateien suchen; Warnungen per Nachricht oder E-Mail; Zugriff von außerhalb des Heimnetzes ohne Netbird.

## 5. Logo

Drei Entwürfe liegen in `docs/logo-entwuerfe/`:

- A: Ringgrafik mit farbigen Abschnitten
- B: Festplatte mit Füllstand
- C: Flächen unterschiedlicher Größe

Gewählt: A (Ringgrafik), liegt als `logo.svg` im Repo.

## 6. Abnahme

Woran erkennt Markus, dass das Projekt fertig ist?

- Die App lässt sich in ZimaOS über die YML-Datei installieren und erscheint als Kachel mit Logo.
- Ich sehe die Summe über alle Festplatten und pro Festplatte belegt, frei und die Aufteilung auf die Ordner. Die Zahlen passen zu dem, was ZimaOS anzeigt.
- In der Ringgrafik kann ich bis in einzelne Ordner hineinklicken und sehe, wie groß sie sind.
- Ich sehe eine Liste der größten Ordner und Dateien.
- Ein Klick auf „Im Finder öffnen“ öffnet den Ordner auf meinem Mac.
- Ich sehe, wie sich die Belegung über die letzten Wochen verändert hat.
- Das Programm kann nachweislich nichts auf den Festplatten ändern.
