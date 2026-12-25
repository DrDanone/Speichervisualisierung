# Container: Bau, Prüfung, Ablage und Start

Stand: 25.12.2026 · Status: in Betrieb, als Testfassung und als echter Betrieb (v0.1.0). Befunde vom Server stehen in Abschnitt 9

Der Standardfall eines Projekts ist ein Docker-Container auf dem Heimserver. Diese Datei beschreibt, was die Vorlage dafür mitbringt und was pro Projekt anzupassen ist. Der Weg auf den Server und die Abläufe dort stehen in `docs/Serverzugang.md`.

## 1. Die Dateien

| Datei | Wofür |
|---|---|
| `Dockerfile` | Bauanleitung für den Container: Stufe 1 baut das Go-Programm, Stufe 2 enthält nur das fertige Programm auf `busybox`. Die Fassung kommt als `--build-arg FASSUNG=…` vom Start-Test |
| `cmd/`, `internal/`, `web/` | Das Go-Programm: Start, Einstellungen, Webserver; `web/` enthält die eingebetteten Dateien der Seite (Kopie des Logos in `web/logo.svg`) |
| `logo.svg` | Das Logo der App (Ringgrafik, im Abstimmungsgespräch gewählt) |
| `docker-compose.zimaos.yml` | Startbeschreibung für den echten Betrieb, im Repo mit Platzhaltern für die Platten. Markus installiert die ausgefüllte Fassung (Abschnitt 13) in ZimaOS als eigene App; daraus entsteht die Kachel |
| `docker-compose.test.yml` | Startbeschreibung für den Start-Test der automatischen Prüfung |
| `scripts/server/testfassung/docker-compose.yml` | Startbeschreibung der Testfassung als feste App in ZimaOS, mit Kachel. Claude installiert sie einmal und stellt sie dann um (Abschnitt 7) |
| `scripts/server/testfassung/testplatten.sh` | Legt einmalig auf dem Server die zwei Testplatten mit ausgedachten Dateien an (nur unterhalb des angegebenen Ordners); dazu `testplatten.test.sh` |
| `scripts/server/testfassung/umstellen.sh` | Stellt die Testfassung auf eine Fassung `pr-<Nummer>` um und setzt ihre Daten zurück; dazu `umstellen.test.sh` |
| `.env.example` | Beispieldatei für Zugangsdaten, ohne Werte |
| `.dockerignore` | Legt fest, was in den Container darf: nur `cmd/`, `internal/`, `web/`, `go.mod`, `go.sum` und `logo.svg` |
| `scripts/container/pruefen.sh` | Bau und Start-Test |
| `scripts/container/projekt.sh` | Besonderheiten des Projekts für den Start-Test: geprüfte Seiten, eigene Prüfungen (Abschnitt 6) |
| `scripts/container/namen-pruefen.sh` | Prüft, ob die Startbeschreibungen zum Repo passen |
| `scripts/container/luecken-auswerten.sh` | Wertet die Suche nach Sicherheitslücken aus (Abschnitt 11) |
| `scripts/container/neueste-version.sh` | Schlägt für die wöchentliche Sicherheitsprüfung die neueste Version nach (Abschnitt 11) |
| `scripts/container/*.test.sh` | Tests der Skripte; laufen in der automatischen Prüfung mit |
| `.github/workflows/pruefung.yml` | Automatische Prüfung bei jedem Pull Request, mit Bau, Start-Test und Suche nach Sicherheitslücken |
| `.github/workflows/sicherheit.yml` | Wöchentliche Sicherheitsprüfung des Containers der neuesten Version (Abschnitt 11) |
| `.github/workflows/ablage.yml` | Legt den geprüften Container in der GitHub-Ablage ab |
| `.github/dependabot.yml`, `.github/workflows/wartung.yml` | Monatliche Meldung veralteter Bausteine |

## 2. Was in jedem Projekt gleich bleibt

Egal in welcher Programmiersprache das Programm geschrieben ist:

- Das Programm hört **im Container auf Port 8080**. Welcher Port auf dem Server dazugehört, steht in den Startbeschreibungen.
- Der Container läuft **ohne Administratorrechte**: als der Benutzer, dem der Datenordner auf dem Server gehört, ohne Sonderrechte.
  **Ausnahme in diesem Projekt** (Entscheidung von Markus am 23.12.2026): Das Programm darf auch gesperrte Ordner und Dateien **lesen** (`cap_add: DAC_READ_SEARCH`), damit ihr Platz mitgezählt wird. Schreiben darf es dadurch nirgends mehr als vorher. So ist das gelöst:
  - Das Recht hängt an der Programmdatei (`cmd/dateirecht`, beim Bau). Ohne `cap_add` in der Startbeschreibung läuft das Programm wie bisher.
  - `no-new-privileges` steht deshalb nicht mehr in den Startbeschreibungen, es machte das Recht wirkungslos. Das Programm setzt diese Sperre nach dem Start selbst.
  - Dasselbe Recht würde auch erlauben, Dateien an den Einbindungen vorbei zu öffnen, sogar zum Schreiben (`open_by_handle_at`). Das Programm sperrt diesen Aufruf für sich, bevor es das Recht benutzt (`internal/rights`). Klappt die Sperre nicht, gibt es das Recht ab.
  - Im Bild darf keine Datei mit `setuid`/`setgid` liegen; der Start-Test prüft das.
- Der Container **startet nach einem Neustart des Servers von selbst** wieder (`restart: unless-stopped`).
- Der Container hat eine **Selbstprüfung** (`HEALTHCHECK` im `Dockerfile`), an der Docker erkennt, ob das Programm gesund ist.
- Das Programm liefert sein **Logo unter `/logo.svg`** aus. Die Kachel in ZimaOS lädt es in diesem Projekt direkt aus dem öffentlichen Repo (`raw.githubusercontent.com`), damit keine Serveradresse in den Startbeschreibungen steht.
- Daten liegen im Container unter **`/daten`**. Auf dem Server ist das der Unterordner `daten` im Datenordner des Projekts.
- **Zugangsdaten** kommen nur über die Datei `.env` auf dem Server in den Container, nie über das Repo oder den Bau.
- Der gebaute Container ist in der GitHub-Ablage **öffentlich abrufbar** (Abschnitt 4). Er enthält deshalb nur das Programm, nie Zugangsdaten oder echte Daten.
- Beim Bauen spielt das `Dockerfile` die **Sicherheitsupdates des Grundsystems** ein (bei Debian `apt-get upgrade` vor dem Installieren weiterer Pakete). Die offiziellen Grundbilder werden oft erst Tage nach einem Sicherheitsupdate neu gebaut; ohne diesen Schritt bliebe eine gemeldete Lücke auch nach einem neuen Bau im Container (Abschnitt 11). Hat das Grundbild keine Paketverwaltung, wie `busybox` in diesem Projekt, entfällt der Schritt.
- Im fertigen Container steckt **nur, was das Programm zur Laufzeit braucht**. Werkzeuge zum Bauen und Installieren (zum Beispiel Paketverwaltungen der Programmiersprache) bleiben draußen oder werden am Ende entfernt. Was nicht drin ist, kann keine Sicherheitslücke haben.

## 3. Namen und Ports

Ein Projekt hat genau einen Kurznamen in Kleinbuchstaben. Daraus ergibt sich alles andere:

| Was | Echter Betrieb | Testfassung |
|---|---|---|
| Repo | `DrDanone/<kurzname>` | – |
| Bild in der GitHub-Ablage | `ghcr.io/drdanone/<kurzname>:vX.Y.Z` | `ghcr.io/drdanone/<kurzname>:pr-<Nummer>` |
| Container | `<kurzname>` | `<kurzname>-test` |
| Datenordner auf dem Server | `/DATA/AppData/<kurzname>` | `/DATA/AppData/<kurzname>-test` |
| Port auf dem Server | der nächste freie ab 8100 | derselbe plus 1000 |
| Erreichbar unter | `http://<server-adresse>:<Port>`, auf Wunsch zusätzlich eine eigene Adresse über NGINX | nur `http://<server-adresse>:<Port>` |

Die Vorlage selbst trägt den Kurznamen `projekt-vorlage` mit den Ports 8100 und 9100. Die automatische Prüfung bricht ab, wenn die Namen in den Startbeschreibungen nicht zum Repo passen. So kann ein neues Projekt nicht versehentlich Container, Datenordner oder Bild eines anderen verwenden.

## 4. Fassungen in der GitHub-Ablage

| Anlass | Fassung | Wofür |
|---|---|---|
| Jeder Pull Request, bei jedem neuen Stand | `pr-<Nummer>` | Testfassung |
| Jede Version (Tag `vX.Y.Z`) | `vX.Y.Z` | Echter Betrieb |

- Abgelegt wird nur ein Bild, das den Start-Test bestanden hat.
- Eine Fassung `latest` gibt es nicht. Im echten Betrieb steht immer eine feste Version; so ändert sich das Programm nur, wenn Markus eine neue einträgt, und die Vorversion bleibt als Rückweg auf dem Server.
- Die Versionsnummer in `docker-compose.zimaos.yml` gilt für die erste Installation (`v0.1.0`). Spätere Versionen trägt Markus in den Einstellungen der App in ZimaOS ein; die Datei im Repo muss dafür nicht geändert werden. Wird die App einmal neu installiert, vorher die aktuelle Version eintragen und die Datei neu ausfüllen (Abschnitt 13).
- **Einmal pro Projekt:** Nach dem ersten Pull Request stellt Markus das Paket auf GitHub auf „öffentlich“ (auf der Seite des Repos rechts unter „Packages“ das Paket öffnen, „Package settings“, „Change visibility“). Vorher kann der Server das Bild nicht holen.

## 5. Bei „Projekt einrichten“ anzupassen

Claude ersetzt den Kurznamen der Vorlage und trägt die Werte des Projekts ein:

| Datei | Was |
|---|---|
| `docker-compose.zimaos.yml` | Kurzname (oben, Dienst, Bild, Container, Ordner, `main`), Port (`published`, `port_map`), Adresse des Logos, Titel und Beschreibung der Kachel, Benutzer |
| `docker-compose.test.yml` | Kurzname (oben, Bild, Container, Kommentar), Port, Benutzer |
| `scripts/server/testfassung/docker-compose.yml` | Kurzname (oben, Dienst, Bild, Container, Ordner, `main`), Port der Testfassung (`published`, `port_map`), Adresse des Logos, Titel der Kachel, Benutzer |
| `scripts/server/testfassung/grundstand.sh` | Nur bei Bedarf neu anlegen: Beispieldaten oder ein Konto für die Testfassung (Abschnitt 7) |
| `CLAUDE.md`, Abschnitt „Projektspezifisch“ | Kurzname, Ports, Programmiersprache, Testbefehl |

Benutzer (`user:`) ist die Nummer des Benutzers, dem der Datenordner auf dem Server gehört. Das zeigt `ssh heimserver 'id'`.

Ob alles zusammenpasst, prüft `sh scripts/container/namen-pruefen.sh DrDanone/<kurzname>`.

## 6. Wenn die Programmiersprache feststeht

- `Dockerfile` durch den Bau des eigentlichen Programms ersetzen (die Vorlage bringt ein Beispielprogramm im Ordner `app/` mit; hier ist es durch das Go-Programm ersetzt). Die Punkte aus Abschnitt 2 bleiben.
- `.dockerignore` um die Ordner des Programms erweitern. Die Datei erlaubt weiterhin nur ausdrücklich Genanntes.
- `.github/dependabot.yml` um die Programmbibliotheken der Sprache ergänzen.
- `.github/workflows/pruefung.yml` um Tests und Stilprüfung der Sprache ergänzen, `docs/Code-Richtlinien.md` um den sprachspezifischen Teil.
- `scripts/container/projekt.sh` anpassen: In `PFADE` stehen die Seiten, die der Start-Test ohne Anmeldung abruft. Verlangt die Startseite eine Anmeldung, steht dort stattdessen zum Beispiel die Selbstprüfung oder die Anmeldeseite. Das Logo prüft der Start-Test immer. Was darüber hinaus zum Programm gehört (Datenbank im Datenordner, Erzeugen von Dateien, Anlegen eines Kontos), kommt als eigene Prüfung in die Funktion `zusatz_pruefen`. Jede eigene Prüfung steht in einem `if … fehlschlag "…"`, damit ein Fehler mit verständlicher Meldung endet. `pruefen.sh` selbst bleibt in jedem Projekt gleich.
- Braucht das Programm Zugangsdaten, kommen ihre Namen ohne Werte in `.env.example`.

## 7. Testfassung: einrichten und umstellen

Jedes Projekt hat eine feste Testfassung: eine App in ZimaOS mit eigener Kachel, Container `<kurzname>-test`, Port der Testfassung. Sie wird einmal eingerichtet und dann für jede Abnahme auf die Fassung `pr-<Nummer>` des Pull Requests umgestellt. Abgeräumt wird sie nicht; bei „Version freigeben“ bleibt sie stehen und wartet auf die nächste Abnahme.

Ort: Claude Code, über `ssh heimserver`. Die Fassung `pr-<Nummer>` liegt in der GitHub-Ablage, sobald die Automatik „Ablage“ am Pull Request grün ist.

**Umstellen** (`CONTRIBUTING.md`, Schritt 6):

```bash
ssh heimserver 'sh /DATA/AppData/<kurzname>-test/umstellen.sh pr-<Nummer>'
```

Das Skript holt das Bild, hält den Container an (er bleibt stehen, sonst verlöre ZimaOS die App und installierte sie ein zweites Mal), legt die bisherigen Daten als `daten.vorher` ab (ein Stand davor wird gelöscht), stellt die App in ZimaOS mit `casaos-cli` auf die neue Fassung um (gibt es die App dort noch nicht, installiert es sie), wartet, bis sie gesund ist, und legt den Grundstand an. Es prüft dabei die Kennung des Bildes: Läuft der Container noch mit einem anderen Stand als dem eben geholten, bricht es ab und meldet das, statt „Fertig“ zu sagen. Das ist wichtig, weil `pr-<Nummer>` nach jedem Review-Durchgang überschrieben wird. Jede Fassung beginnt so mit frischen Daten und erbt nichts von einem anderen Zweig. Die `.env` bleibt unverändert. Erlaubt sind nur `pr-<Nummer>` und `vX.Y.Z`. Name, Bild und Port liest das Skript aus der Startbeschreibung neben sich; es braucht pro Projekt keine Anpassung. Danach in den Pull Request schreiben, dass die Kachel der Testfassung in ZimaOS (Port der Testfassung) den neuen Stand zeigt; die Serveradresse gehört nicht in den Pull Request. Unten auf der Seite oder in der Kachel sollte das Programm zeigen, welche Fassung läuft.

**Grundstand:** Braucht das Programm zum Testen ein Konto oder Beispieldaten, bekommt das Projekt eine Datei `scripts/server/testfassung/grundstand.sh`. `umstellen.sh` ruft sie auf, sobald der Container gesund ist, mit dem Namen des Containers als Argument (zum Beispiel `docker exec -i "$1" …`). Scheitert sie, meldet das Skript einen Fehler. `grundstand.sh` gibt nie Passwörter oder andere Zugangsdaten aus, denn das Skript zeigt ihre Ausgabe vollständig an und Geheimnisse gehören in keine Protokollausgabe (`SECURITY.md`). Konten mit Passwort legt das Programm am besten selbst aus Angaben in der `.env` an, die Markus einmal einträgt. Ein zweiter Faktor oder ähnliche Hürden lassen sich in der Testfassung über die `.env` abschalten, nie im echten Betrieb. Nur Testdaten verwenden; echte Daten nur, wenn Markus das im Einzelfall wünscht.

**Einrichten** (einmal, bei „Projekt einrichten“, `docs/Serverzugang.md`, Abschnitt 4):

1. Ordner `/DATA/AppData/<kurzname>-test` mit Unterordner `daten` (Rechte 700) und `.env` aus `.env.example` (Rechte 600) anlegen.
2. Die Dateien aus `scripts/server/testfassung/` außer `umstellen.test.sh` in den Ordner kopieren:

```bash
cd scripts/server/testfassung && scp docker-compose.yml umstellen.sh heimserver:/DATA/AppData/<kurzname>-test/
```

   Hat das Projekt eine `grundstand.sh`, kommt sie mit.

3. Auf die Fassung des Pull Requests umstellen (siehe oben). Das braucht ein Bild in der GitHub-Ablage, also den ersten Pull Request und ein öffentliches Paket (Abschnitt 4). Beim ersten Mal ist die App in ZimaOS noch nicht da; `umstellen.sh` erkennt das und installiert sie mit der Fassung des Pull Requests (nicht mit der Fassung aus dem Repo, die es vielleicht noch nicht gibt).

Ändern sich `umstellen.sh`, `grundstand.sh` oder die Startbeschreibung im Repo, kopiert Claude sie nach dem Zusammenführen wieder in den Ordner. Die Zeile `image:` in der Kopie auf dem Server schreibt `umstellen.sh` selbst; die Fassung in der Datei im Repo ist nur ein Platzhalter.

## 8. Monatliche Meldung veralteter Bausteine

- Am Monatsersten prüft GitHub, ob das Grundbild des Containers, die Bausteine der Automatik oder (sobald eingetragen) Programmbibliotheken veraltet sind, und legt für jede Aktualisierung einen Vorschlag als Pull Request an.
- Am Tag darauf entsteht daraus eine Karte im Backlog mit dem Label `wartung`, die alle offenen Vorschläge auflistet. Gibt es die Karte schon, wird ihre Liste aktualisiert. Ist nichts veraltet, entsteht keine Karte.
- Nichts aktualisiert sich von selbst. Die Karte läuft durch den normalen Ablauf (`CONTRIBUTING.md`, „Wartung und Pflege“).
- Die Meldung lässt sich auch von Hand auslösen: in der Ansicht „Actions“ des Repos unter „Wartung“ mit „Run workflow“.

## 9. Am Server zu bestätigen

Aus dem Chat ist der Server nicht erreichbar. Diese Punkte prüft Claude in Claude Code und trägt das Ergebnis hier ein:

| Frage | Annahme | Befund |
|---|---|---|
| Welche Nummern hat der Benutzer von Markus (für `user:`)? | `1000:1000` | Nicht richtig: Benutzernummer 999 und Gruppe 1000. In beiden Startbeschreibungen steht jetzt `999:1000`. Bestätigt am 16.11.2026 |
| Nimmt ZimaOS `docker-compose.zimaos.yml` beim Installieren als eigene App an (Aufbau des Blocks `x-casaos`, Vergleich mit einem anderen eigenen Programm auf dem Server)? | ja | Ja, seit die Angabe `bind.recursive` entfernt ist (siehe unten): v0.1.0 ist am 23.12.2026 so installiert worden |
| Kommt ZimaOS mit der Zugangsdaten-Datei unter festem Pfad (`env_file`) und mit `cap_drop` und `security_opt` zurecht? | ja | Ja: Die Testfassung eines anderen eigenen Programms ist mit genau diesen Angaben und einem `x-casaos`-Block per `casaos-cli app-management install` als App installiert. Der Container läuft als `999:1000`, ohne Sonderrechte, mit allen Angaben aus der `.env`, und hat eine Kachel. Bestätigt am 18.11.2026 |
| Zeigt die Kachel das Logo, wenn es als SVG aus dem öffentlichen Repo kommt (`raw.githubusercontent.com/…/logo.svg`)? | ja | Noch nicht bestätigt |
| Holt der Server ein öffentliches Bild aus der GitHub-Ablage ohne Anmeldung und startet die Testfassung? | ja | Ja: Das Bild `pr-10` wurde ohne Anmeldung geholt, der Container meldet „healthy“, Seite und `/logo.svg` antworten auf Port 9100. Bestätigt am 16.11.2026 |
| Sind auch Ordner, die in einer Platte zusätzlich eingehängt sind, schreibgeschützt? Nachsehen mit `/proc/self/mountinfo` im laufenden Container | ja | **Nein.** Bei der von ZimaOS installierten App gilt `read_only` nur für die oberste Ebene (23.12.2026); ein Probe-Container mit Docker direkt war strenger und taugt dafür nicht. Die Angabe `bind.recursive` lehnt ZimaOS beim Installieren ab. Deshalb verdecken leere, schreibgeschützte Ordner (`tmpfs`) `/platten/zimaos-hd/.media` und `/platten/zimaos-hd/.docker`. Kommt irgendwo eine neue Untereinhängung dazu, ist sie beschreibbar: bei jeder „Version freigeben“ in mountinfo nachsehen. `casaos-cli app-management install --dry-run` taugt nicht zur Vorprüfung, es nimmt auch eine abgelehnte Datei an |
| Sind die Platten im echten Container wirklich schreibgeschützt, auch `/platten/zimaos-hd/.media`? | ja | Bestanden am 23.12.2026 auf der obersten Ebene aller Platten (v0.1.0). Bei jeder „Version freigeben“ wiederholen: im echten Container `/speicher schreibprobe` für jede `/platten/…` ausführen. Sie muss überall „schreibgeschützt“ melden; `/platten/zimaos-hd/.media` und `/platten/zimaos-hd/.docker` sind dort leer. Auf `.docker` meldet die Probe wegen fehlender Rechte „beweist nichts“; dort zählt nur `/proc/self/mountinfo` (dort muss für den Pfad ein `tmpfs` mit `ro` stehen) |
| Darf das Programm gesperrte Ordner lesen, und nur das? | ja | Nach dem Neu-Einrichten prüfen: `docker exec <container> cat /proc/1/status` zeigt `CapEff: 0000000000000004`, `NoNewPrivs: 1`, `Seccomp_filters: 2`; im Protokoll steht „Gesperrte Ordner werden mitgelesen“. Bestanden in der Testfassung am 23.12.2026 und im echten Betrieb am 25.12.2026 (v0.2.0) |

## 10. Auf dem Mac prüfen

Wer Docker auf dem Mac hat, kann Bau und Start-Test auch dort laufen lassen:

```bash
sh scripts/container/pruefen.sh
```

Nötig ist das nicht; die automatische Prüfung auf GitHub macht dasselbe bei jedem Pull Request.

## 11. Suche nach Sicherheitslücken

Das Werkzeug Trivy sucht im Container nach Bausteinen mit bekannten Sicherheitslücken, im Grundbild (zum Beispiel Debian) wie in den Programmbibliotheken.

- **Bei jedem Pull Request:** Nach dem Start-Test durchsucht die Prüfung den eben gebauten Container. Hat er eine Lücke der Schwere „hoch“ oder „kritisch“, für die es schon eine behobene Fassung gibt, ist die Prüfung rot. Jeder Fund steht als Meldung an der Prüfung, mit dem Baustein und der Fassung, in der die Lücke behoben ist.
- **Bei jeder Version:** Die Ablage (`.github/workflows/ablage.yml`) baut die Fassung `vX.Y.Z` neu und durchsucht sie vor dem Ablegen genauso. Bei einem Fund wird nichts abgelegt, und ZimaOS findet die neue Version nicht.
- **Jede Woche:** Montags früh durchsucht `.github/workflows/sicherheit.yml` den Container der neuesten freigegebenen Version aus der GitHub-Ablage. So fällt auch eine Lücke auf, die erst bekannt wird, wenn die Version schon läuft. Ohne freigegebene Version gibt es nichts zu prüfen, und der Lauf bleibt grün. Lässt sich die neueste Version wegen einer Störung bei GitHub nicht nachschlagen, ist der Lauf rot: Er hat dann nichts geprüft. Die Prüfung lässt sich auch von Hand starten: in der Ansicht „Actions“ des Repos unter „Wöchentliche Sicherheitsprüfung“ mit „Run workflow“.
- Lücken ohne behobene Fassung zählen nicht: Gegen sie lässt sich nichts tun, bis es eine gibt.
- Die Auswertung macht `scripts/container/luecken-auswerten.sh`. Ein fehlendes oder unlesbares Ergebnis zählt als Fehler, nie als „kein Fund“.
- Die Liste bekannter Lücken ändert sich täglich. Wird eine neue Lücke im Grundbild bekannt, kann deshalb plötzlich jeder offene Pull Request rot werden, auch eine reine Textänderung, bis eine neue Version die Lücke behebt (siehe unten). Das ist gewollt und folgt aus der Regel, keine Ausnahmen zu machen.

**Benachrichtigung (einmal für alle Projekte):** GitHub → Settings → Notifications → System → Actions: „Only notify for failed workflows“ mit E-Mail einschalten. Sonst erscheint ein roter Lauf nur auf GitHub.

**Bei einem Fund:**

1. Markus legt eine Karte mit dem Label `bug` an oder gibt Claude den Hinweis. Die Zusammenfassung des Laufs listet jeden Fund mit der Fassung, in der er behoben ist.
2. **Fund im Grundbild:** Ein neuer Bau genügt meist, weil dabei die Sicherheitsupdates des Grundbilds eingespielt werden (Abschnitt 2). Sonst das Grundbild im `Dockerfile` aktualisieren.
3. **Fund in einer Programmbibliothek:** Die Karte aktualisiert die Bibliothek auf die behobene Fassung.
4. Danach eine neue Version mit erhöhter letzter Zahl (`vX.Y.Z+1`, Eintrag im Änderungsprotokoll zum Beispiel „Sicherheitsupdates“).
5. **Auf `main` liegen schon Änderungen, die noch nicht freigegeben werden sollen:** Die neue Version entsteht dann aus dem Stand der letzten Version in einem eigenen Zweig (`fix/…`), und ihr Tag steht auf diesem Zweig. Den Eintrag im Änderungsprotokoll danach auch nach `main` übernehmen.

Ausnahmen für einzelne Funde sind nicht vorgesehen (`SECURITY.md`, „Fremder Code“).

## 12. Die App startet nicht

Für Markus: Die App startet nur, wenn alle eingetragenen Platten da sind. Fehlt beim Start eine, startet die ganze App nicht; das ist so gewollt. Die Seite kann das dann nicht selbst melden.

Für die Fehlersuche: Die App startet auch dann nicht, wenn es auf der Systemplatte den Ordner `/DATA/.docker` oder `/DATA/.media` nicht gibt. Über beiden liegt ein leerer Ordner (`tmpfs`), und den kann Docker auf der schreibgeschützten Platte nicht selbst anlegen.

1. Die Platte anschließen und einschalten.
2. In ZimaOS nachsehen, ob sie erscheint.
3. Danach die App in ZimaOS starten.

Kommt eine Platte dauerhaft dazu oder weg, erzeugt Claude Startbeschreibung und Einstellungen neu (Abschnitt 13). Zur Erklärung: Soll eine Platte dauerhaft weg, muss sie aus zwei Stellen heraus: aus der Startbeschreibung der App (`docker-compose.zimaos.yml`, Abschnitt `volumes`) und aus der Einstellung `PLATTEN` in der Einstellungsdatei auf dem Server. Claude hilft dabei.

Wird eine Platte im laufenden Betrieb abgezogen und wieder angesteckt, sieht die App sie erst nach einem Neustart der App. Danach „Jetzt neu einlesen“ drücken.

## 13. Startbeschreibung mit den echten Platten erzeugen

Das Repo ist öffentlich, deshalb stehen in `docker-compose.zimaos.yml` nur Platzhalter (`/media/Platte1`) zwischen den Marken `# >>> Platten` und `# <<< Platten`. Markus trägt nichts ein: Claude erzeugt die fertige Datei auf dem Mac und legt sie **außerhalb des Repos** ab.

```bash
ssh heimserver cat /proc/self/mountinfo |
  sh scripts/server/startbeschreibung.sh > <Ablage außerhalb des Repos>/speicher-zimaos.yml
```

- Als Platte zählt jede Einhängung direkt unter `/media`, außer der EFI-Startpartition und Netzlaufwerken. Die gefundenen Namen meldet das Skript; vor dem Weitergeben mit ZimaOS vergleichen (ein eingesteckter Stick zählt auch).
- Meldet das Skript eine „WARNUNG“, ist in einer Platte zusätzlich etwas eingehängt, das im Container beschreibbar wäre: erst klären, dann installieren.
- Vorher die aktuelle Version in der Zeile `image:` eintragen.
- Neue oder entfernte Platte: zusätzlich die Zeilen für die `.env` erzeugen (`… | sh scripts/server/startbeschreibung.sh --einstellungen <server-adresse>`) und die drei Zeilen dort ersetzen. Die Freigabe einer Platte muss dafür so heißen wie die Platte.
- Das Programm sucht die Platten bewusst nicht selbst: Dafür müsste der ganze Ordner `/media` in den Container, und die Platten darin wären bei ZimaOS nicht mehr schreibgeschützt (Abschnitt 9).

**Geänderte Startbeschreibung, App schon installiert:** Die neue Version nur als Tag einzutragen reicht dann nicht, Rechte und Ordner blieben die alten. Löschen und neu installieren ist aber nicht nötig: Claude stellt die vorhandene App mit `casaos-cli app-management apply <App> -f <Datei>` um (erprobt am 25.12.2026 mit v0.2.0). `<App>` ist der Name, unter dem `casaos-cli app-management list apps` sie führt; in einer Kopie der Datei muss die Zeile `name:` genau so lauten. Vorher die gespeicherte alte Startbeschreibung als Rückweg sichern und Markus fragen.

## 14. Messwerte der Platten (Temperatur, Lebensdauer)

Die App darf die Platten nicht selbst fragen; dazu bräuchte sie Zugriff auf die Geräte. Stattdessen läuft auf dem Server ein kleines Skript als Administrator (Entscheidung von Markus am 23.12.2026):

| Teil | Wo | Was |
|---|---|---|
| `scripts/server/vitalwerte/vitalwerte.sh` | auf dem Server unter `/etc/speicher-vitalwerte/`, nur vom Administrator änderbar | fragt jede Platte mit `smartctl` (nur automatische Erkennung und `-d sat`, nur lesend, ruhende Platten werden möglichst nicht geweckt, höchstens 30 Sekunden je Abfrage) und schreibt je Platte `<gerät>.json` nach `/var/lib/speicher-vitalwerte`, ohne Kennungen der Platte. Antwortet eine Platte nicht mehr, steht das statt der alten Werte in der Datei |
| systemd-Dienst und Zeitgeber `speicher-vitalwerte` | `/etc/systemd/system/` | alle 30 Minuten; ohne Netz, nur die Rechte zum Fragen der Platten |
| Einbindung `/vitalwerte` | beide Startbeschreibungen | derselbe Ordner für die App, schreibgeschützt |

`/var` liegt bei ZimaOS im Arbeitsspeicher: Nach einem Neustart ist der Ordner leer, bis das Skript wieder gelaufen ist.

**Einrichten** (einmal pro Server, für Testfassung und echten Betrieb gemeinsam): Claude kopiert `einrichten.sh` und `vitalwerte.sh` in den Ordner `vitalwerte` im Datenordner der Testfassung und gibt Markus den fertigen Befehl mit den Prüfsummen aus dem Repo (`sha256sum`). Markus führt ihn auf dem Server aus:

```bash
sudo sh -c 'd=$(mktemp -d) && cp /DATA/AppData/speichervisualisierung-test/vitalwerte/einrichten.sh /DATA/AppData/speichervisualisierung-test/vitalwerte/vitalwerte.sh "$d" && cd "$d" && printf "%s  einrichten.sh\n%s  vitalwerte.sh\n" <Prüfsumme 1> <Prüfsumme 2> | sha256sum -c && sh einrichten.sh'
```

Die Dateien werden zuerst in einen Ordner kopiert, den nur der Administrator ändern kann, dort verglichen und erst dann ausgeführt. Mit `sh einrichten.sh entfernen` am Ende nimmt derselbe Befehl alles wieder weg. Ändert sich `vitalwerte.sh`, muss Markus ihn noch einmal ausführen.

**Nach einem ZimaOS-Update** nachsehen, ob die Karten noch Temperatur und Zustand zeigen. Steht dort „Keine Messwerte“, `einrichten.sh` erneut ausführen.

Braucht eine Platte eine andere Angabe als `sat`, wird das Skript dafür angepasst; es probiert keine herstellereigenen Befehle auf Verdacht aus.

Die Einstellung `VITALWERTE_ORDNER` (Standard `/vitalwerte`) muss normalerweise nicht gesetzt werden.
