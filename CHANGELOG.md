# Änderungsprotokoll

Hier steht pro Version, was neu ist, was behoben wurde und was sich geändert hat. Eine Version wird erst eingetragen, wenn Markus sie getestet und freigegeben hat.

## Noch nicht freigegeben

## v0.2.0 – 25.12.2026

### Neu

- Jede Platte zeigt ihre Vitaldaten: Anschlussart, Temperatur, Zustand, verbleibende Lebensdauer (nur bei SSDs) und Betriebsstunden, mit Hinweis, wenn die Platte Fehler meldet. Dafür muss einmal ein kleines Skript auf dem Server eingerichtet werden (mit Administrator-Passwort) und die App mit der neuen Startbeschreibung neu eingerichtet werden.
- Verlauf auf der Startseite unter „Gesamt“: die Grafik „Belegt über die Zeit“ (30 Tage, 90 Tage oder 1 Jahr, eine Linie je Platte und eine für alle zusammen; Zeigen oder Tippen nennt Datum und Wert), die Tabelle „Am stärksten gewachsen“ mit den 10 Ordnern mit dem größten Zuwachs und den am stärksten geschrumpften (Änderungen unter 1 MB bleiben weg), dazu ein Satz, wie viel seit Beginn des Zeitraums dazugekommen ist, und eine Schätzung, wann der Server voll ist (erst ab 14 Tagen Daten).
- Neue Seite „Größte Dateien und Ordner“ (Verweis auf der Startseite): die 100 größten Dateien und Ordner aller Platten oder einer Platte, sortierbar und nach dem Namen durchsuchbar, mit „Im Finder öffnen“ und „In der Grafik zeigen“.
- „Im Finder öffnen“: Jeder Ordner lässt sich aus der Liste oder über die Ringgrafik direkt im Finder auf dem Mac öffnen (bei Dateien der Ordner, in dem sie liegen). „Pfad kopieren“ legt als Ausweg den Pfad auf dem Server in die Zwischenablage. Voraussetzung sind die Einstellungen `FREIGABEN` und `SERVERPFADE`.
- Auch gesperrte Ordner werden jetzt mitgezählt. Das Programm darf sie nur lesen, ändern kann es weiterhin nichts. Ihre Namen sieht jeder im Heimnetz, der die Seite öffnet. Dafür muss die App mit der neuen Startbeschreibung neu eingerichtet werden.

### Geändert

- Die Namen der eigenen Festplatten stehen nicht mehr in der öffentlichen Installationsdatei. Claude setzt sie beim Einrichten ein, du trägst nichts ein.

### Behoben

- ZimaOS lehnte die Startbeschreibung für den echten Betrieb beim Installieren ab. Die korrigierte Datei schützt die Platten weiterhin vor Änderungen und zählt nichts doppelt. Das Programm selbst ist unverändert.

## v0.1.0 – 23.12.2026

Erste freigegebene Version dieses Projekts, für den echten Betrieb.

### Neu

- Ringgrafik zum Hineinklicken, für jede Platte und für alle zusammen („Alle Platten als Ring ansehen“ auf der Startseite). Ein Klick auf einen Ordner macht ihn zur Mitte, ein Klick in die Mitte führt zurück; oben steht der Pfad. Daneben stehen dieselben Einträge als Liste. Der Zurück-Knopf des Browsers funktioniert, und jede Ansicht lässt sich als Lesezeichen speichern.
- In der Ringgrafik tragen Dateien einen hellen Ton ihrer Farbe. Beim Blick auf eine ganze Platte oder alle Platten ist der freie Platz als gestricheltes Stück zu sehen (abschaltbar) und steht in der Mitte; eine kurze Erklärung sagt, was innen und außen steht.
- Belegter Platz, den das Programm keinem Ordner zuordnen kann, erscheint auf der obersten Ebene einer Platte als „(nicht zuordenbar)“.
- Die Startseite zeigt oben die Summe über alle Festplatten mit einem großen Balken und farbigen Abschnitten je Platte, darunter je Platte eine Karte mit Balken, Zahlen und Füllstand. Ab 90 % ist eine Platte als „fast voll“ gekennzeichnet (orange, ab 95 % rot). Liegen zwei Einträge auf derselben Platte, zählt sie in der Summe nur einmal.
- Jede Platte hat eine eigene Seite, die sich mit einem Klick auf ihre Karte öffnet.
- War eine Platte beim letzten Einlesen nicht erreichbar oder hatte sie Lesefehler, sagt ihre Karte das deutlich und was zu tun ist.
- Die Seite passt sich dem hellen oder dunklen Aussehen des Geräts an und ist auch auf dem Handy gut lesbar.
- Unter `/api/uebersicht` stehen dieselben Zahlen für andere Programme bereit (JSON).
- Hat eine Platte eine dauerhaft defekte Stelle und wird viel gelöscht, wird der neue Stand jetzt übernommen.
- „Abbrechen“ wird nicht mehr angenommen, wenn das Ergebnis schon gespeichert wird. Ist die Bremse der Testfassung eingeschaltet, steht das beim Start im Protokoll.
- Behoben: Das Umstellen der Testfassung installiert die App in ZimaOS nicht mehr ein zweites Mal.
- Das Programm liest die Festplatten ein: Es zählt, wie viel Platz jeder Ordner belegt, und merkt sich je Platte die 100 größten Dateien. Es folgt keinen Verknüpfungen, zählt Dateien mit mehreren Namen nur einmal, geht nicht auf andere Platten über und überspringt nicht lesbare Ordner, statt abzubrechen.
- Die Startseite zeigt nach dem Einlesen je Platte belegt, frei, gesamt und den Stand (Datum und Uhrzeit). Die Größen sind wie im Finder und in ZimaOS gerechnet (1 TB = 1000 GB).
- Das Einlesen läuft jede Nacht von selbst (Uhrzeit `EINLESEN_UM`, Standard 03:00). War der Server oder die App zu dieser Zeit aus, wird es beim nächsten Start nachgeholt.
- Knopf „Jetzt neu einlesen“ und, während des Einlesens, eine Fortschrittsanzeige mit Knopf „Abbrechen“. Es läuft immer nur ein Einlesen; fremde Seiten können die Knöpfe nicht auslösen.
- Oben auf der Startseite stehen der Stand (Wochentag, Datum, Uhrzeit) und das nächste geplante Einlesen.
- Nach jedem Einlesen wird für den späteren Verlauf eine Zeile in `verlauf.jsonl` festgehalten.
- Schlucken Lesefehler mehr als die Hälfte der Daten einer Platte, bleibt der letzte gute Stand stehen. Die genaue Ursache eines Lesefehlers steht im Protokoll.
- Das Ergebnis wird im Datenordner als `aktuell.json.gz` gespeichert und ist nach einem Neustart sofort wieder da.
- Eine Platte, die nicht eingehängt ist (leerer Ordner oder andere Größe als beim letzten Mal), erscheint als „Platte nicht erreichbar“ statt mit 0 Byte; ihr letzter fertiger Stand bleibt stehen.
- Eine getauschte Platte mit anderer Größe wird übernommen, sobald zwei Einlesen hintereinander dieselbe neue Größe sehen.
- Fällt eine Platte mitten im Einlesen aus oder meldet sie Lesefehler, ersetzt das halbe Ergebnis nicht den letzten guten Stand; die Seite sagt „Lesefehler, die Platte sollte geprüft werden“. Ordner ohne Leserecht gelten dagegen nicht als Ausfall.

- Grundgerüst des Programms in Go: Startseite „Speicher“ mit Logo, Hinweis „Noch keine Daten eingelesen.“ und der laufenden Fassung unten, dazu `/healthz` für die Selbstprüfung. Fehlerhafte Einstellungen führen nicht zum Absturz, sondern stehen auf der Startseite und im Protokoll.
- Einstellungen über Umgebungsvariablen (`PLATTEN`, `FREIGABEN`, `EINLESEN_UM`, `TZ`, …), erklärt in `.env.example`.
- Der Container bindet die Festplatten des Servers nur lesend ein. Der Start-Test prüft mit einer Schreibprobe, dass der Container auf sie wirklich nicht schreiben kann.
- Die Testfassung sieht nur Testdaten: zwei ausgedachte Platten, die `scripts/server/testfassung/testplatten.sh` einmal auf dem Server anlegt (verschachtelte Ordner, Sonderzeichen in Namen, 2000 kleine Dateien, große Dateien, Verknüpfungen, ein gesperrter Ordner).
- Jede Antwort des Programms trägt Schutz-Kopfzeilen (`Content-Security-Policy`, `X-Content-Type-Options`).
- Die automatische Prüfung hat einen neuen Teil „Go: Tests und Stil“.
- Jedes Projekt legt in `scripts/container/projekt.sh` fest, welche Seiten der Start-Test abruft und was er zusätzlich prüft. So passt der Start-Test auch zu Programmen, deren Startseite eine Anmeldung verlangt.
- Die automatische Prüfung sucht im gebauten Container nach bekannten Sicherheitslücken und ist ab einer behebbaren Lücke der Schwere „hoch“ oder „kritisch“ rot.
- Wöchentliche Sicherheitsprüfung: GitHub prüft jeden Montag den Container der neuesten Version erneut und meldet neue Lücken. Kann GitHub die neueste Version wegen einer Störung nicht nachschlagen, ist der Lauf rot statt grün.
- Auch die Fassung für den echten Betrieb wird vor dem Ablegen auf Sicherheitslücken durchsucht; bei einem Fund wird sie nicht abgelegt.
- Bricht eine eigene Prüfung des Projekts im Start-Test ohne Meldung ab, sagt der Start-Test das und zeigt das Protokoll des Containers.
- Zwei Regeln für jeden Container (`docs/Container.md`, Abschnitt 2): Beim Bauen werden die Sicherheitsupdates des Grundsystems eingespielt, und im fertigen Container steckt nur, was das Programm zur Laufzeit braucht.

### Geändert

- Der Start-Test gibt dem Bau die Fassung mit (`pr-<Nummer>` oder `vX.Y.Z`, sonst `lokal`), damit das Programm sie zeigen kann. Das ändert `scripts/container/pruefen.sh` aus der Vorlage.
- Das Repo ist öffentlich. Adresse des Servers, Plattennamen und -größen, belegte Ports und Namen anderer Programme auf dem Server stehen deshalb nicht mehr in den Unterlagen, sondern nur noch auf dem Server. Das Logo der Kachel kommt jetzt direkt aus dem Repo.
- Die Testfassung ist eine feste App in ZimaOS mit eigener Kachel. Claude stellt sie für jede Abnahme mit `scripts/server/testfassung/umstellen.sh` auf den Pull Request um; Konto und Beispieldaten legt ein optionaler Grundstand an. Sie wird bei „Version freigeben“ nicht mehr abgeräumt (`docs/Container.md`, Abschnitt 7). Erprobt im Squashplaner. Beim ersten Mal in einem neuen Projekt installiert `umstellen.sh` die App selbst, und es meldet nicht mehr „Fertig“, wenn noch ein älterer Stand des Pull Requests läuft.

## Stand der Vorlage (v0.1.0 vom 16.11.2026)

### Neu

- Grundgerüst der Vorlage: Arbeitsweise (`CONTRIBUTING.md`), Sicherheitsregeln (`SECURITY.md`), Hinweise für Claude (`CLAUDE.md`), Code-Richtlinien, Gerüst für die Spezifikation und Text für die Projektanweisungen.
- Board-Automatik: Karten wandern je nach Status-Label von selbst in die passende Spalte.
- Automatische Prüfung bei jedem Pull Request: Suche nach eingecheckten Passwörtern und Schlüsseln, Tests der Board-Automatik.
- Docker-Standardfall (`docs/Container.md`): Bauanleitung mit einem winzigen Beispielprogramm, Startbeschreibungen für den echten Betrieb als ZimaOS-App mit Kachel und für die Testfassung, Beispieldatei für Zugangsdaten, Logo-Platzhalter. Der Container läuft ohne Administratorrechte, prüft sich selbst und startet nach einem Neustart des Servers von selbst wieder.
- Die automatische Prüfung baut den Container und startet ihn zur Probe. Der geprüfte Container landet bei jedem Pull Request und jeder Version in der GitHub-Ablage.
- Monatliche Meldung veralteter Bausteine: GitHub schlägt Aktualisierungen vor, daraus entsteht eine Karte im Backlog. Nichts aktualisiert sich von selbst.
- Serverzugang (`docs/Serverzugang.md`): Weg auf den Server aus Claude Code, eigener Schlüssel für Claude mit Sperrmöglichkeit, Abläufe „Projekt einrichten“ (Teil Server) und „Version freigeben“. Dazu Skripte in `scripts/server/` zum Erkunden des Servers, zum Einrichten und Sperren des Zugangs und für den Probe-Container; die Prüfung testet sie mit.
