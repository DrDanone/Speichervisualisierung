# Serverzugang für Claude

Stand: 16.11.2026 · Karte #3 · Status: Zugang eingerichtet (Variante B), getestet und mit dem Probe-Container abgenommen

Diese Datei beschreibt, wie Claude auf den Heimserver kommt, wie der Zugang eingerichtet und gesperrt wird und was Claude auf dem Server bei „Projekt einrichten“ und „Version freigeben“ tut. Passwörter und Schlüssel stehen hier nie.

## 1. Der Weg auf den Server

| Punkt | Festlegung |
|---|---|
| Von wo | Nur aus Claude Code auf dem Mac. Aus dem Chat ist der Server nicht erreichbar (Befund vom 14.11.2026) |
| Wohin | Heimserver mit ZimaOS, `192.168.178.47`, per SSH |
| Wann | Nur wenn der Mac an ist und im Heimnetz hängt, unterwegs über Netbird |
| Wie | Mit dem Aufruf `ssh heimserver`. Der Name `heimserver` ist ein Eintrag in `~/.ssh/config` auf dem Mac, der Adresse, Benutzer und Schlüssel zusammenfasst (Abschnitt 3, Schritt 2) |
| Als wer | Mit eigenem Zugang für Claude, den Markus jederzeit sperren kann (Abschnitt 2) |
| Was | Voller Zugriff auf die Container des jeweiligen Projekts. Bei allem anderen auf dem Server fragt Claude vorher und nennt den Grund. Das ist eine Regel, keine technische Sperre: Wer Container steuern darf, kommt technisch an fast alles |

## 2. Benutzer und Schlüssel

Claude bekommt einen eigenen SSH-Schlüssel. Er liegt nur auf dem Mac (`~/.ssh/heimserver_claude`), nie im Repo und nie im Gespräch. Auf dem Server steht nur der öffentliche Teil, gekennzeichnet mit dem Kommentar `claude-code`. Der private Schlüssel ist mit einer Passphrase geschützt, die im Schlüsselbund des Mac liegt, damit Claude Code sie nicht abfragen muss.

Für den Benutzer auf dem Server gibt es zwei Varianten. Welche gilt, zeigt die Erkundung (Abschnitt 6):

| Variante | Wann | Benutzer | Sperren |
|---|---|---|---|
| **A: eigener Benutzer `claude`** (bevorzugt) | ZimaOS lässt weitere Benutzer zu, die einen Neustart und ein Systemupdate überleben (`/etc` beschreibbar, `useradd` vorhanden) | `claude`, ohne Passwort, Mitglied der Gruppe `docker` | Schlüssel entfernen (`sperren`) oder Benutzer löschen |
| **B: eigener Schlüssel am Benutzer von Markus** | ZimaOS erlaubt keine weiteren Benutzer | der Benutzer, mit dem Markus sich anmeldet | Schlüssel entfernen (`sperren`); der Zugang von Markus bleibt unberührt |

Das Skript `scripts/server/claude-zugang.sh` erledigt beides: `einrichten` trägt den Schlüssel ein (Variante A legt vorher den Benutzer an), `pruefen` zeigt den Stand, `sperren` entfernt nur die Schlüssel mit der Kennzeichnung `claude-code`.

Sperren kann Markus jederzeit selbst, im Terminal des Mac:

```bash
ssh <benutzer>@192.168.178.47 'sh -s -- sperren' < scripts/server/claude-zugang.sh
```

Bei Variante A steht davor `sudo BENUTZER=claude`.

## 3. Einrichtung Schritt für Schritt

Ort: Claude Code auf dem Mac, im Ordner des Repos `projekt-vorlage`, neue Unterhaltung, stärkstes Modell. Claude fragt vor jedem Schritt auf dem Server, weil die Einrichtung über die Container des Projekts hinausgeht.

| Schritt | Was passiert | Wer |
|---|---|---|
| 1 | Voraussetzungen: SSH auf dem Server ist eingeschaltet, der Mac ist im Heimnetz, Markus kommt mit seinem eigenen Zugang auf den Server (am 14.11.2026 getestet) | Markus |
| 2 | Schlüsselpaar `~/.ssh/heimserver_claude` auf dem Mac anlegen und den Eintrag `heimserver` in `~/.ssh/config` schreiben (Vorlage unten). Der öffentliche Schlüssel wird gezeigt, der private nie | Claude |
| 3 | Erkundung: `scripts/server/erkunden.sh` mit dem Zugang von Markus laufen lassen. Das Skript liest nur und blendet Geheimnisse aus. Ergebnis in Abschnitt 6 eintragen | Claude, nach Rückfrage |
| 4 | Variante A oder B wählen und mit `claude-zugang.sh einrichten` den Schlüssel eintragen | Claude, nach Rückfrage |
| 5 | Zugangstest: `ssh heimserver 'id && docker ps'` muss den Benutzer und die laufenden Container zeigen | Claude |
| 6 | Probe: `scripts/server/probe-container.sh` startet einen winzigen Container, liest sein Protokoll und entfernt ihn. Damit ist die Karte abgenommen | Claude |
| 7 | Netbird: Markus verbindet den Mac außerhalb des Heimnetzes (zum Beispiel über das Handy) mit Netbird; `ssh heimserver 'echo erreichbar'` muss auch dann klappen | Markus und Claude |
| 8 | Ergebnisse eintragen: Benutzer, Variante, Ablageort und Ports in `CLAUDE.md` und Abschnitt 6 hier. Pull Request auf „Ready Pull Request“ | Claude |

Vorlage für den Eintrag in `~/.ssh/config` auf dem Mac (`<benutzer>` ist `claude` bei Variante A, sonst der Benutzer von Markus):

```
Host heimserver
    HostName 192.168.178.47
    User <benutzer>
    IdentityFile ~/.ssh/heimserver_claude
    IdentitiesOnly yes
    UseKeychain yes
    AddKeysToAgent yes
```

`UseKeychain` und `AddKeysToAgent` sorgen dafür, dass der Mac die Passphrase auch nach einem Neustart selbst aus dem Schlüsselbund holt. Ohne die beiden Zeilen scheitert `ssh heimserver` nach jedem Neustart, bis jemand die Passphrase von Hand eingibt.

Befehle für Schritt 2 (`ssh-add --apple-use-keychain` legt die Passphrase im Schlüsselbund ab):

```bash
ssh-keygen -t ed25519 -f ~/.ssh/heimserver_claude -C claude-code
```

```bash
ssh-add --apple-use-keychain ~/.ssh/heimserver_claude
```

Befehle für die Schritte 3 bis 6:

```bash
ssh <benutzer>@192.168.178.47 'sh -s' < scripts/server/erkunden.sh
```

```bash
ssh <benutzer>@192.168.178.47 "sh -s -- einrichten '$(cat ~/.ssh/heimserver_claude.pub)'" < scripts/server/claude-zugang.sh
```

```bash
ssh heimserver 'id && docker ps'
```

```bash
ssh heimserver 'sh -s' < scripts/server/probe-container.sh
```

## 4. Ablauf „Projekt einrichten“, Teil Server

Ort: Claude Code. Voraussetzung: Der GitHub-Teil ist gelaufen (Labels, `.github/board.json`), die Spezifikation nennt Kurzname und Erreichbarkeit. Die Dateien für den Container (Bauanleitung, Startbeschreibungen `docker-compose.zimaos.yml` und `scripts/server/testfassung/docker-compose.yml`, Beispieldatei `.env.example`) beschreibt `docs/Container.md`.

| Schritt | Was Claude tut |
|---|---|
| 1 | Verbindung prüfen: `ssh heimserver 'docker ps'` |
| 2 | Freie Ports suchen (belegte zeigt `erkunden.sh`, Abschnitt 5). Vorschlag: echter Betrieb der nächste freie Port ab 8100, Testfassung derselbe Port plus 1000. Beide in `CLAUDE.md`, Abschnitt „Projektspezifisch“, und in `docs/Spezifikation.md` eintragen |
| 3 | Ordner anlegen: `/DATA/AppData/<kurzname>` und `/DATA/AppData/<kurzname>-test`, jeweils mit Unterordner `daten` (der übliche Ablageort von ZimaOS; die Erkundung bestätigt den Pfad) |
| 4 | Zugangsdaten-Datei `.env` in beiden Ordnern aus der Beispieldatei des Repos anlegen, nur mit Platzhaltern, Rechte `600`. Markus trägt die Werte selbst ein, im Terminal des Mac über SSH, nicht über Claude |
| 5 | Die zwei Startbeschreibungen aus dem Repo bereitstellen; Kurzname, Ports und Bild (`ghcr.io/drdanone/<kurzname>`) stehen seit dem GitHub-Teil darin: `docker-compose.zimaos.yml` für den echten Betrieb, die Markus in ZimaOS als eigene App installiert, und die Testfassung aus `scripts/server/testfassung/`, die Claude selbst als App in ZimaOS installiert, sobald es das erste Bild gibt (`docs/Container.md`, Abschnitt 7, „Einrichten“) |
| 6 | Kachel vorbereiten: Der `x-casaos`-Block (Titel, Port, Logo-Adresse) steht schon in `docker-compose.zimaos.yml`; prüfen, ob die Angaben zum Projekt passen. Das Programm liefert sein Logo selbst unter `/logo.svg` aus (Abschnitt 6) |
| 7 | Durch Markus: Paket in der GitHub-Ablage auf öffentlich stellen, dann die YML-Datei in ZimaOS als eigene App installieren. So hat Markus es bisher gemacht; eine Anmeldung des Servers an der GitHub-Ablage (`docker login`) entfällt |
| 8 | Bericht: Ordner, Ports, offene Punkte. Übergabezeile |

## 5. Ablauf „Version freigeben“

Ort: Claude Code. Voraussetzung: Markus hat die Testfassung geprüft und den Pull Request zusammengeführt. Erst dann entsteht die Version.

| Schritt | Was Claude tut |
|---|---|
| 1 | Versionsnummer nach `vX.Y.Z` festlegen, Eintrag in `CHANGELOG.md` prüfen, Tag und GitHub-Release anlegen. GitHub baut daraufhin das Bild `ghcr.io/drdanone/<kurzname>:vX.Y.Z`, prüft es mit dem Start-Test und legt es in der GitHub-Ablage ab (Automatik „Ablage“) |
| 2 | Warten, bis der Bau fertig ist |
| 3 | Vorherige Version notieren (`docker ps` zeigt das laufende Bild). Sie bleibt auf dem Server, damit ein Rückweg möglich ist |
| 4 | Markus stößt das Update in ZimaOS selbst an: Claude nennt ihm die neue Versionsnummer (`ghcr.io/drdanone/<kurzname>:vX.Y.Z`), Markus trägt sie in den Einstellungen der App ein und speichert. Claude wartet auf seine Rückmeldung. Grund: ZimaOS verwaltet die App, an ihre Startbeschreibung kommt `markus` ohne Administratorrechte nicht heran |
| 5 | Prüfen: Container läuft, Protokoll ohne Fehler, Seite antwortet auf dem Port |
| 6 | Die Testfassung bleibt stehen; sie wird nicht abgeräumt und bei der nächsten Abnahme umgestellt (`docs/Container.md`, Abschnitt 7) |
| 7 | Bericht an Markus: Version, vorherige Version, was geprüft wurde. Übergabezeile |

Rückweg, falls die neue Version nicht läuft: Markus setzt in ZimaOS die vorherige Versionsnummer wieder ein, Claude prüft wie in Schritt 5 und legt den Fehler als Karte an. Hat die Version das Datenformat geändert (Warnung im Pull Request), vorher mit Markus klären, ob die Daten zurückpassen.

## 6. Befunde vom Server

Erkundung am 16.11.2026 mit `erkunden.sh` und einigen Nachfragen von Hand (ZimaOS v1.8.0 auf dem ZimaCube). Die Rohausgabe kommt nicht ins Repo.

| Frage | Erwartung | Befund | Folge |
|---|---|---|---|
| Lässt ZimaOS weitere Benutzer zu, die Neustart und Update überleben? | unklar | Nur bedingt. Das System selbst ist schreibgeschützt; `/etc` liegt als Schicht darüber und übersteht einen Neustart, ob auch ein Systemupdate, ist offen. `/home` ist schreibgeschützt, ein neuer Benutzer bekäme dort keinen Ordner. `sudo` verlangt das Passwort von Markus. Der Benutzer `markus` selbst hat seinen Ordner in `/DATA` | Variante A ist aufwendig und unsicher, Variante B passt |
| Benutzer für Claude und Variante | `claude`, Variante A | Variante B, von Markus am 16.11.2026 gewählt: Schlüssel `claude-code` am Benutzer `markus` (Ordner `/DATA/.ssh`, Gruppe `docker` vorhanden). Eingetragen und mit `ssh heimserver` getestet | `CLAUDE.md`, Abschnitt „Server“ |
| Ablageort für Daten | `/DATA/AppData/<kurzname>` | Bestätigt. Die eigenen Programme liegen schon so (`/DATA/AppData/squashplaner-test`, `teampoker`, `einladungsapp`); `markus` darf dort Ordner anlegen | `CLAUDE.md`, Ordnerschema |
| Welche Ports sind frei? | 8100 aufwärts frei | Bestätigt: 8100–8199 und 9100–9199 sind frei. Belegt sind unter anderem 81, 82, 446 (NGINX), 2283, 3003, 3004, 3080, 3220, 3333, 5432, 8081, 8082, 8088, 8090, 8200, 8581, 8601, 10081, 10380, 10444 | Regel aus Abschnitt 4 bleibt: echter Betrieb ab 8100, Testfassung plus 1000 |
| Wie ist NGINX aufgebaut, wie entsteht ein Eintrag für ein neues Projekt? | NGINX läuft als Container, Einträge über dessen Oberfläche oder Einstellungsdateien | Nginx Proxy Manager als Container `nginxproxymanager`: Oberfläche auf Port 81, Eingang von außen auf 446 (und 82 ohne Verschlüsselung). Einträge entstehen über die Oberfläche; die Dateien darunter (`/DATA/AppData/nginxproxymanager/data/nginx/proxy_host/`) erzeugt das Programm selbst | Einträge nur über die Oberfläche, nicht in den Dateien. Wer das macht (Markus oder Claude im Browser), klärt Karte #4 |
| Was verlangt ZimaOS für eine Kachel, und lädt sie das Logo aus einem privaten Repo? | Kachel über Angaben in der Startbeschreibung (`x-casaos`); Logo aus einem privaten Repo lädt die Oberfläche nicht, das Programm liefert sein Logo selbst aus | Kachel über einen `x-casaos`-Block in der Startbeschreibung (Titel, Port, Symbol als Internetadresse; Beispiel in `/DATA/AppData/squash-app/docker-compose.zimaos.yml`). Die eigenen Programme laufen als ZimaOS-Apps (`/var/lib/casaos/apps/custom__…`, nur für Root lesbar). Das Logo lädt der Browser über die angegebene Adresse; aus einem privaten Repo geht das nicht. Nicht ausprobiert | Programm liefert sein Logo selbst aus (`/logo.svg`). Die Vorlage bringt die Startbeschreibung `docker-compose.zimaos.yml` mit, die Markus in ZimaOS installiert (Karte #2); `casaos-cli` wird nicht gebraucht |
| Docker und Startbeschreibungen | `docker compose` steht bereit | `docker compose` ist vorhanden, scheitert aber, weil der Docker-Einstellungsordner von `markus` (`/DATA/.docker`) nur Root gehört. Mit `DOCKER_CONFIG` auf einen eigenen Ordner läuft es. Gleiches gilt für `docker login ghcr.io` | Nur für die Testfassung nötig: `umstellen.sh` setzt `DOCKER_CONFIG=/DATA/AppData/.claude-docker` selbst und braucht ihn nur zum Holen des Bildes. Der echte Betrieb läuft über ZimaOS, die Pakete sind öffentlich, `docker login` entfällt |
| Wie kommt eine neue Version in den echten Betrieb? | Claude stellt den Container um | Markus installiert die App über die YML-Datei in ZimaOS und stößt Updates dort selbst an (Entscheidung vom 16.11.2026). Die Pakete in der GitHub-Ablage sind öffentlich | Abschnitte 4 und 5 angepasst; `CLAUDE.md` und Karte #2 folgen dem |
| Funktioniert der Zugang unterwegs über Netbird? | ja, über die Heimnetzadresse | Netbird läuft als Container, der Server hat die Netbird-Adresse `100.74.176.236`. Unterwegs funktioniert der Zugang laut Markus (16.11.2026) | Hinweis in `CLAUDE.md` |
| SSH-Einstellungen | – | Anmeldung mit Schlüssel und mit Passwort erlaubt, Root-Anmeldung gesperrt. Bisher ein Schlüssel eingetragen (`markus@mac`) | Keine Änderung nötig. Anmeldung mit Passwort abzuschalten wäre sicherer, entscheidet Markus |
| Kann Claude Apps in ZimaOS selbst anlegen und ändern? | nein, nur Markus über die Oberfläche | Ja: `casaos-cli app-management` (`list apps`, `install -f`, `apply <App> -f`, `start`, `stop`, `show local`) funktioniert als `markus` ohne Root, und die App bekommt eine Kachel. `install`, `apply`, `start` und `stop` arbeiten im Hintergrund; wer danach etwas am Container erwartet, muss darauf warten. Die Startbeschreibungen der installierten Apps (`/var/lib/casaos/apps/…`) bleiben nur für Root lesbar. Befund vom 18.11.2026 | Genutzt für die feste Testfassung (`docs/Container.md`, Abschnitt 7). Den echten Betrieb installiert und aktualisiert weiter Markus |
| Probe-Container: starten, Protokoll lesen, entfernen | klappt | Klappt (16.11.2026, über `ssh heimserver`): Container lief als Benutzer 65534 ohne Netz, Protokoll gelesen, Container und Bild wieder entfernt, nichts zurückgeblieben | Karte abgenommen |

## 7. Die Skripte

Alle liegen in `scripts/server/`, laufen auf dem Server und werden vom Mac aus über SSH gestartet. Sie brauchen nur die Standard-Shell `sh`.

| Skript | Was es tut | Ändert etwas? |
|---|---|---|
| `erkunden.sh` | Beantwortet die Fragen aus Abschnitt 6; blendet Geheimnisse aus | nein |
| `claude-zugang.sh` | `einrichten`, `pruefen`, `sperren` für den Schlüssel von Claude; Variante A legt den Benutzer an | ja, nur `authorized_keys` und bei Variante A den Benutzer |
| `probe-container.sh` | Probe-Container starten, Protokoll lesen, entfernen | nein, hinterlässt nichts |
| `claude-zugang.test.sh` | Tests für `claude-zugang.sh`, laufen in der automatischen Prüfung | nein |
| `testfassung/umstellen.sh` | Liegt auf dem Server im Ordner der Testfassung und läuft dort: stellt sie auf `pr-<Nummer>` um und setzt ihre Daten zurück (`docs/Container.md`, Abschnitt 7) | ja, nur die Testfassung |
| `testfassung/umstellen.test.sh` | Tests für `umstellen.sh`, laufen in der automatischen Prüfung | nein |
| `testfassung/testplatten.sh` | Legt einmal die zwei Testplatten der Testfassung an (ausgedachte Ordner und Dateien); bricht ab, wenn im Zielordner schon Fremdes liegt | ja, nur unterhalb des angegebenen Ordners |
| `testfassung/testplatten.test.sh` | Tests für `testplatten.sh`, laufen in der automatischen Prüfung | nein |
