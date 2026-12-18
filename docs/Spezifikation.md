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
| Port echter Betrieb / Testfassung | vorläufig 8101 / 9101 (der nächste freie ab 8100, derselbe plus 1000); wird in Schritt 2 auf dem Server geprüft |
| Fremde Systeme, mit denen das Programm spricht | keine. Es liest nur die Festplatten des Servers, die ihm schreibgeschützt bereitgestellt werden |

## 3. Entscheidungen

| Nr. | Frage | Entscheidung |
|---|---|---|
| E1 | Programmiersprache | Go: liest sehr viele Dateien schnell, braucht kaum fremde Bausteine, ergibt einen kleinen Container |
| E2 | Wie kommt das Programm an die Festplatten? | Die Ordner der Festplatten werden dem Container **nur lesend** bereitgestellt (`:ro`). Welche Ordner genau, klärt Schritt 2 auf dem Server |
| E3 | Wann wird gezählt? | Einmal pro Nacht von selbst, zusätzlich mit einem Knopf „Jetzt neu einlesen“. Die Anzeige nutzt immer den letzten fertigen Stand und zeigt, von wann er ist |
| E4 | Wo liegen die Ergebnisse? | Im Datenordner des Programms (`/DATA/AppData/speichervisualisierung/daten`), auch der Verlauf für die Wochenansicht |
| E5 | Wie geht es in den Finder? | Jeder Ordner bekommt einen Knopf „Im Finder öffnen“, der auf die Netzwerkfreigabe des Servers zeigt (`smb://…`). Der Mac öffnet den Ordner dann im Finder. Namen der Freigaben klärt Schritt 2 |
| E6 | Anmeldung | Keine eigene Anmeldung, weil die Seite nur im Heimnetz und über Netbird erreichbar ist |
| E7 | Board | Keine zusätzliche Automatik für das Verschieben von Hand. Claude setzt die Status-Labels, die Karten wandern dann von selbst |
| E8 | Mehrere Festplatten | Die Startseite zeigt die Summe aller Platten und je Platte einen Balken. Ein Klick auf eine Platte öffnet ihre eigene Ringgrafik. Welche Platten es gibt, liest das Programm aus den bereitgestellten Ordnern; die Zuordnung klärt Schritt 2 |

## 4. Grenzen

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
