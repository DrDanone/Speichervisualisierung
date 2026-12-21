#!/bin/sh
# Erkundet den Heimserver, ohne etwas zu ändern. Beantwortet die offenen
# Fragen aus docs/Serverzugang.md: Benutzer und Rechte, SSH, Docker, belegte
# Ports, NGINX, ZimaOS-Kacheln, Ablageort für Daten, Netbird.
#
# Aufruf vom Mac aus (Claude Code), mit dem bestehenden Zugang von Markus:
#   ssh <benutzer>@<server-adresse> 'sh -s' < scripts/server/erkunden.sh
#
# Das Skript liest nur. Fehlt ein Werkzeug, steht das in der Ausgabe, das
# Skript läuft weiter. Werte, die nach Geheimnissen aussehen (Passwörter,
# Schlüssel, Token, Umgebungsvariablen in Compose-Dateien), werden vor der
# Ausgabe ausgeblendet. Die Ausgabe trotzdem prüfen, bevor sie in ein Issue
# oder eine Datei im Repo kommt (SECURITY.md).
set -u

abschnitt() { printf '\n==== %s ====\n' "$1"; }
zeile() { printf -- '-- %s\n' "$1"; }

# Führt einen Befehl aus. Fehlt er oder schlägt er fehl, steht das in der
# Ausgabe statt eines Abbruchs.
zeige() {
  zeile "$*"
  if ! "$@" 2>&1; then
    echo "(nicht verfügbar)"
  fi
}

# Blendet Werte aus, die nach Geheimnissen aussehen:
# - Schlüsselwörter wie PASSWORD, SECRET, TOKEN, KEY gefolgt von = oder :
# - Einträge der Form "- NAME=wert" (Umgebungsvariablen in Compose-Dateien)
ausblenden() {
  awk '{
    zeile = $0
    klein = tolower(zeile)
    if (klein ~ /(^|[^a-z])(pass|passwd|password|secret|token|key|apikey|api_key|credential)[a-z0-9_]*[[:space:]]*[=:]/) {
      sub(/[=:].*$/, ": <ausgeblendet>", zeile)
    } else if (zeile ~ /^[[:space:]]*-[[:space:]]*[A-Z][A-Z0-9_]*=/) {
      sub(/=.*$/, "=<ausgeblendet>", zeile)
    }
    print zeile
  }'
}

system() {
  abschnitt "1. System"
  zeige hostname
  zeige uname -a
  zeige cat /etc/os-release
  zeige uptime
  zeige date
  zeile "Wurzel-Dateisystem (ro = nur lesbar, dann überleben Änderungen an /etc keinen Neustart)"
  findmnt -no SOURCE,FSTYPE,OPTIONS / 2>/dev/null || mount | grep ' / ' || echo "(nicht verfügbar)"
  zeige df -h / /DATA
}

benutzer() {
  abschnitt "2. Benutzer und Rechte"
  zeige id
  echo "Home: ${HOME:-unbekannt}"
  zeile "Sind /etc und /home beschreibbar?"
  for pfad in /etc /home; do
    if [ -w "$pfad" ]; then echo "$pfad: beschreibbar"; else echo "$pfad: nicht beschreibbar"; fi
  done
  zeile "Vorhandene Benutzer ab Nummer 1000 (nur Namen)"
  getent passwd 2>/dev/null | awk -F: '$3 >= 1000 && $3 < 65000 {print "  " $1 " (Home: " $6 ", Shell: " $7 ")"}'
  zeile "Werkzeuge für die Benutzerverwaltung"
  for werkzeug in useradd adduser usermod passwd sudo; do
    if command -v "$werkzeug" >/dev/null 2>&1; then echo "  [vorhanden] $werkzeug"; else echo "  [fehlt]     $werkzeug"; fi
  done
  zeile "sudo ohne Passwort möglich?"
  if sudo -n true 2>/dev/null; then echo "ja"; else echo "nein oder sudo fehlt"; fi
  zeile "Gruppe docker"
  getent group docker 2>/dev/null || echo "(keine Gruppe docker)"
}

ssh_zugang() {
  abschnitt "3. SSH"
  zeile "Ordner ~/.ssh (nur Namen und Rechte)"
  ls -la "${HOME:-/nonexistent}/.ssh" 2>&1 || echo "(kein Ordner .ssh)"
  zeile "Einträge in authorized_keys (Typ und Kommentar, keine Schlüsseldaten)"
  if [ -f "${HOME:-/nonexistent}/.ssh/authorized_keys" ]; then
    awk 'NF && $1 !~ /^#/ {print "  Schlüssel " NR ": " $1 ", Kommentar: " ($3 == "" ? "(keiner)" : $3)}' "$HOME/.ssh/authorized_keys"
  else
    echo "(keine Datei authorized_keys)"
  fi
  zeile "Einstellungen des SSH-Dienstes (soweit lesbar)"
  grep -E '^(Port|PasswordAuthentication|PubkeyAuthentication|PermitRootLogin|AuthorizedKeysFile|AllowUsers|AllowGroups)' /etc/ssh/sshd_config 2>/dev/null || echo "(sshd_config nicht lesbar)"
  ls /etc/ssh/sshd_config.d 2>/dev/null && echo "(weitere Einstellungen in /etc/ssh/sshd_config.d)"
}

docker_stand() {
  abschnitt "4. Docker"
  zeige docker version --format 'Client {{.Client.Version}}, Server {{.Server.Version}}'
  zeige docker compose version
  zeige docker info --format 'Ablage: {{.DockerRootDir}} · System: {{.OperatingSystem}} · Sicherheit: {{.SecurityOptions}}'
  zeige docker ps -a --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}'
  zeile "Neustartverhalten der Container (sollte unless-stopped oder always sein)"
  for name in $(docker ps -a --format '{{.Names}}' 2>/dev/null); do
    docker inspect --format '  {{.Name}}: {{.HostConfig.RestartPolicy.Name}}' "$name" 2>/dev/null
  done
  zeige docker network ls
  zeige docker volume ls
}

ports() {
  abschnitt "5. Belegte Ports"
  if command -v ss >/dev/null 2>&1; then
    ss -tulnpH 2>/dev/null | awk '{print "  " $1, $5, $7}' | sort -u
  elif command -v netstat >/dev/null 2>&1; then
    netstat -tulnp 2>/dev/null | awk 'NR > 2 {print "  " $1, $4, $7}' | sort -u
  else
    echo "(weder ss noch netstat vorhanden)"
  fi
  zeile "Von Docker nach außen gegebene Ports"
  docker ps --format '  {{.Names}}: {{.Ports}}' 2>/dev/null || echo "(nicht verfügbar)"
}

nginx_stand() {
  abschnitt "6. NGINX und Erreichbarkeit von außen"
  zeile "Container, die nach NGINX oder Proxy aussehen"
  docker ps -a --format '  {{.Names}}\t{{.Image}}\t{{.Ports}}' 2>/dev/null | grep -iE 'nginx|proxy|traefik|caddy' || echo "(keine)"
  zeile "NGINX direkt auf dem Server?"
  pgrep -a nginx 2>/dev/null || echo "(kein nginx-Prozess sichtbar)"
  ls -la /etc/nginx 2>/dev/null || echo "(kein /etc/nginx)"
  zeile "Ordner mit nginx oder proxy im Namen"
  find /DATA/AppData /var/lib/casaos/apps -maxdepth 2 \( -iname '*nginx*' -o -iname '*proxy*' \) 2>/dev/null || echo "(keine)"
  zeile "Einstellungsdateien darin (nur Pfade)"
  find /DATA/AppData /var/lib/casaos/apps -maxdepth 2 \( -iname '*nginx*' -o -iname '*proxy*' \) -type d 2>/dev/null \
    | while read -r ordner; do find "$ordner" -maxdepth 5 -name '*.conf' 2>/dev/null | head -40; done
}

zimaos_stand() {
  abschnitt "7. ZimaOS: Apps, Kacheln und Ablageort für Daten"
  zeige ls -la /DATA
  zeige ls -la /DATA/AppData
  zeile "Von ZimaOS verwaltete Apps"
  ls -la /var/lib/casaos/apps 2>/dev/null || echo "(kein /var/lib/casaos/apps)"
  ls /etc/casaos 2>/dev/null && echo "(Einstellungen in /etc/casaos)"
  zeile "Werkzeug casaos-cli"
  if command -v casaos-cli >/dev/null 2>&1; then casaos-cli --help 2>&1 | head -20; else echo "(fehlt)"; fi
  zeile "Compose-Dateien mit Kachel-Angaben (x-casaos)"
  grep -rl 'x-casaos' /var/lib/casaos/apps /DATA/AppData 2>/dev/null | head -20 || echo "(keine gefunden)"
  zeile "Beispiel: erste Compose-Datei einer verwalteten App (Werte von Umgebungsvariablen ausgeblendet)"
  beispiel=$(find /var/lib/casaos/apps -maxdepth 2 \( -name 'docker-compose.yml' -o -name 'docker-compose.yaml' \) 2>/dev/null | head -1)
  if [ -n "$beispiel" ]; then
    echo "Datei: $beispiel"
    cat "$beispiel"
  else
    echo "(keine gefunden)"
  fi
}

netz() {
  abschnitt "8. Netz und Netbird"
  zeile "Netzschnittstellen und Adressen"
  ip -br addr 2>/dev/null || ifconfig 2>/dev/null | grep -E '^[a-z]|inet ' || echo "(weder ip noch ifconfig vorhanden)"
  zeile "Netbird auf dem Server?"
  if command -v netbird >/dev/null 2>&1; then netbird status 2>&1 | head -15; else echo "(kein netbird-Programm)"; fi
  docker ps --format '  {{.Names}}\t{{.Image}}' 2>/dev/null | grep -i netbird || echo "(kein Netbird-Container)"
}

werkzeuge() {
  abschnitt "9. Weitere Werkzeuge"
  for werkzeug in bash docker git curl wget rsync jq python3 openssl; do
    if command -v "$werkzeug" >/dev/null 2>&1; then echo "  [vorhanden] $werkzeug"; else echo "  [fehlt]     $werkzeug"; fi
  done
}

hauptprogramm() {
  echo "Erkundung des Heimservers, $(date '+%d.%m.%Y %H:%M' 2>/dev/null)"
  echo "Nur Lesezugriffe. Geheimnisse sind ausgeblendet; Ausgabe trotzdem prüfen."
  system
  benutzer
  ssh_zugang
  docker_stand
  ports
  nginx_stand
  zimaos_stand
  netz
  werkzeuge
  abschnitt "Fertig"
  echo "Ergebnis in docs/Serverzugang.md, Abschnitt 6 eintragen."
}

hauptprogramm | ausblenden
