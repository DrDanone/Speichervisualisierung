# Spezifikation: Speichervisualisierung

Stand: 18.12.2026 · Ergebnis des Abstimmungsgesprächs · Status: abgestimmt

Dieses Gerüst füllen Markus und Claude im Abstimmungsgespräch zu Beginn des Projekts. Es ist neben `CLAUDE.md` die wichtigste Grundlage für alle Karten.

## 1. Ziel

Markus' Heimserver mit ZimaOS hat etwa 18 TB Speicher auf mehreren Festplatten. Das Programm zeigt auf einen Blick:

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
| Erreichbarkeit | nur Serveradresse und Port im Heimnetz, unterwegs über Netbird; keine eigene Adresse unter `scheycloud.org` |
| Port echter Betrieb / Testfassung | 8101 / 9101, am 18.12.2026 auf dem Server als frei geprüft (`ss -ltn`) |
| Fremde Systeme, mit denen das Programm spricht | keine. Es liest nur die Festplatten des Servers, die ihm schreibgeschützt bereitgestellt werden |

### Festplatten (Erkundung am 18.12.2026)

Größen in Einheiten zu 1000 (wie ZimaOS und `df -B1`). Alle vier Zusatzplatten hängen per USB am Server; die Systemplatte ist intern (NVMe).

| Name für die Anzeige | Einhängepunkt auf dem Server | Pfad im Container | Größe | Dateisystem | Freigabe für den Finder |
|---|---|---|---|---|---|
| Speicher | `/media/Speicher` | `/platten/speicher` | 10,0 TB | exFAT | `smb://192.168.178.47/Speicher` |
| Laufwerk | `/media/Laufwerk` | `/platten/laufwerk` | 4,0 TB | btrfs | `smb://192.168.178.47/Laufwerk` |
| Backup | `/media/Backup` | `/platten/backup` | 3,0 TB | btrfs | `smb://192.168.178.47/Backup` |
| SSD2 | `/media/SSD2` | `/platten/ssd2` | 512 GB | btrfs | `smb://192.168.178.47/SSD2` |
| ZimaOS-HD (Systemplatte) | `/DATA` | `/platten/zimaos-hd` | 970 GB | ext4 | `smb://192.168.178.47/ZimaOS-HD` |

Weitere Freigaben (`1-Eingang`, `2-Projekte`, `3-Bereiche`, `4-Archiv`, `Sonstiges` zeigen auf Unterordner von Laufwerk; `Time Machine Air` auf einen Unterordner von Speicher) sind nur Abkürzungen auf dieselben Platten. Der Finder-Knopf nimmt immer die Freigabe der ganzen Platte.

Speicherart: kein RAID (`/proc/mdstat` leer), kein ZFS, kein mergerfs. Die Anzeige ist deshalb **pro Einhängepunkt** und gleichzeitig pro Platte.

**Rechenweise von ZimaOS.** Vergleich mit der Anzeige für Laufwerk (4 TB gesamt, 1,18 TB verwendet, 2,82 TB verfügbar):

| | `df -B1` | in 1000er-Einheiten |
|---|---|---|
| gesamt | 4 000 786 976 768 | 4,00 TB |
| belegt (`used`) | 1 182 763 479 040 | 1,18 TB |
| frei (`avail`) | 2 815 456 514 048 | 2,82 TB |

ZimaOS rechnet mit 1000er-Einheiten (TB, nicht TiB), und „verfügbar“ ist der Wert `avail`. Die Anzeige im Programm nimmt dieselben Werte und Einheiten. Bei btrfs und exFAT gibt es keine abgezogene Reserve. Für die Systemplatte (ext4) konnte die Reserve ohne Administratorrecht nicht gelesen werden; dort bitte beim Abgleich in Karte #5 die Zahlen aus ZimaOS gegenprüfen.

**Doppelt eingebundene Bereiche.** Jede Zusatzplatte hängt mehrfach im Server: unter `/media/<Name>`, unter `/DATA/.media/<Name>` und unter `/var/lib/casaos_data/.media/<Name>` (gleiche Quelle, gleiches Dateisystem). `/DATA` ist eine eigene Platte (NVMe) und enthält mit `/DATA/.media` die Bindungen der Zusatzplatten noch einmal. Regel: Das Programm liest nur die fünf Einhängepunkte der Tabelle, bei `/DATA` ohne `.media`, damit nichts doppelt zählt. Ebenso auszulassen: `.docker` (Docker-Daten) und `.swapfile`. Die Ordner `/media/192.168.178.*`, `/media/sda1-ata-*` und ähnliche in `/media` sind keine eingehängten Platten, sondern Ordner auf der Systemplatte (Inhalt nicht geprüft). `/media/EFI` (200 MB, FAT) ist keine Datenplatte und wird nicht gezeigt.

**Einhängen beim Start.** Beim letzten Start (17.12.2026) waren alle vier USB-Platten zwischen 19:53:01 und 19:53:07 eingehängt, Docker war 19:53:15 bereit. Das ist knapp. Fehlt ein Einhängepunkt beim Start des Containers, startet er nicht; kommt eine Platte später, sieht er nur einen leeren Ordner. Das Programm muss deshalb eine leere oder fehlende Platte erkennen und anzeigen („nicht eingehängt“), statt 0 Byte zu melden.

**Testplatten.** Die Testfassung sieht nur Testdaten: zwei kleine Ordner unter `/DATA/AppData/speichervisualisierung-test/testplatten` auf der Systemplatte (Entscheidung von Markus am 18.12.2026, App-Daten gehören nach AppData auf ZimaOS-HD). Der Finder-Knopf lässt sich auch dort prüfen, über die Freigabe `ZimaOS-HD`: `smb://192.168.178.47/ZimaOS-HD/AppData/speichervisualisierung-test/testplatten`. Angelegt werden sie in Karte #4.

## 3. Entscheidungen

| Nr. | Frage | Entscheidung |
|---|---|---|
| E1 | Programmiersprache | Go: liest sehr viele Dateien schnell, braucht kaum fremde Bausteine, ergibt einen kleinen Container |
| E2 | Wie kommt das Programm an die Festplatten? | Die Ordner der Festplatten werden dem Container **nur lesend** bereitgestellt (`:ro`). Welche Ordner genau, zeigt die Tabelle „Festplatten“ in Abschnitt 2 |
| E3 | Wann wird gezählt? | Einmal pro Nacht von selbst, zusätzlich mit einem Knopf „Jetzt neu einlesen“. Die Anzeige nutzt immer den letzten fertigen Stand und zeigt, von wann er ist |
| E4 | Wo liegen die Ergebnisse? | Im Datenordner des Programms (`/DATA/AppData/speichervisualisierung/daten`), auch der Verlauf für die Wochenansicht |
| E5 | Wie geht es in den Finder? | Jeder Ordner bekommt einen Knopf „Im Finder öffnen“, der auf die Netzwerkfreigabe des Servers zeigt (`smb://…`). Der Mac öffnet den Ordner dann im Finder. Die Freigaben stehen in der Tabelle „Festplatten“. Probe am 18.12.2026: `smb://192.168.178.47/Laufwerk/2-Projekte/10-Lustige%20Bilder` öffnet im Finder genau diesen Unterordner (Leerzeichen als `%20`). Der Knopf zeigt auf die Freigabe der ganzen Platte plus Unterpfad |
| E6 | Anmeldung | Keine eigene Anmeldung, weil die Seite nur im Heimnetz und über Netbird erreichbar ist |
| E7 | Board | Keine zusätzliche Automatik für das Verschieben von Hand. Claude setzt die Status-Labels, die Karten wandern dann von selbst |
| E8 | Mehrere Festplatten | Die Startseite zeigt die Summe aller Platten und je Platte einen Balken. Ein Klick auf eine Platte öffnet ihre eigene Ringgrafik. Welche Platten es gibt, liest das Programm aus den bereitgestellten Ordnern; die Zuordnung steht in der Tabelle „Festplatten“. Es gibt keinen RAID-, ZFS- oder mergerfs-Verbund; jede Platte ist einzeln eingebunden und zählt für sich. Ein Eintrag der Tabelle ist eine Platte (ein Einhängepunkt auf einem eigenen Dateisystem) |

## 4. Grenzen

- **Nicht lesbare Ordner** (Benutzer `markus`, Nummer 999): Auf den Wurzeln der vier Zusatzplatten und ihren Ordnern der ersten Ebene gibt es keine (tiefer nicht geprüft; das Programm muss nicht lesbare Ordner trotzdem überspringen und melden); nur die Datei `.zimaos_storage.json` (Besitzer root, Rechte 600) ist nicht lesbar und wird nicht gebraucht. Auf der Systemplatte gehören `.bluetooth`, `.crash`, `.docker` und `lost+found` root und sind nicht lesbar; sie zählen nicht mit. Dadurch ist die Summe der Systemplatte etwas kleiner als das, was ZimaOS als belegt anzeigt. Rechte werden nicht geändert.
- **Papierkörbe:** Auf jeder Platte liegt ein Ordner `.trash` (ZimaOS-Papierkorb). Er belegt Platz; ob er gezählt wird, klärt Karte #5.
- **Doppelt eingebundene Bereiche:** siehe Abschnitt 2, Tabelle „Festplatten“.
- **Platten-Gesundheit** (Temperatur, Lebensdauer, Anschlussart per SMART): Markus' Wunsch vom 18.12.2026, noch nicht im Umfang. `smartctl` ist auf dem Server vorhanden, braucht aber Zugriff auf die Geräte (Gruppe `disk` oder Administrator); `markus` hat den nicht. Eigene Karte: #12.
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
