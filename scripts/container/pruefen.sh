#!/bin/sh
# Bau des Containers und Start-Test (CONTRIBUTING.md, „Automatische Tests“).
#
# Baut das Bild aus dem Dockerfile, startet es mit der Startbeschreibung der
# Testfassung in einem Wegwerf-Ordner und prüft:
#   - Die Startbeschreibungen passen zum Repo (nur wenn das Repo bekannt ist)
#     und enthalten keine Formfehler.
#   - Der Container startet und meldet sich als gesund.
#   - Er läuft ohne Administratorrechte und startet nach einem Neustart
#     des Servers von selbst wieder.
#   - Die Seiten aus scripts/container/projekt.sh und das Logo sind über
#     den Port erreichbar.
#   - Der Datenordner ist beschreibbar.
#   - Die eigenen Prüfungen des Projekts aus scripts/container/projekt.sh
#     sind erfüllt.
# Beim Bau gibt es die Fassung (pr-<Nummer>, vX.Y.Z oder lokal) als
# --build-arg FASSUNG mit; das Programm zeigt sie unten auf der Seite.
# Danach räumt das Skript den Container und den Wegwerf-Ordner wieder ab.
# Das gebaute Bild bleibt stehen, damit die Ablage es hochladen kann.
#
# Aufruf im Ordner des Repos, in der automatischen Prüfung oder auf dem Mac:
#   sh scripts/container/pruefen.sh
# Nicht für den Server gedacht: Dort läuft die Testfassung als App in ZimaOS
# (docs/Container.md, Abschnitt 7).
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

MARKE="pruefung"
WARTEZEIT=90 # Sekunden, bis der Container sich als gesund melden muss
DATEI="docker-compose.test.yml"
DATEI_ECHT="docker-compose.zimaos.yml"
# Seiten, die im Start-Test mit 200 antworten müssen. Das Logo prüft der
# Start-Test immer zusätzlich (docs/Container.md, Abschnitt 2).
PFADE="/"

wurzel=$(cd "$(dirname "$0")/../.." && pwd)
cd "$wurzel"

# Besonderheiten des Projekts: scripts/container/projekt.sh darf PFADE ändern
# und mit der Funktion zusatz_pruefen eigene Prüfungen ergänzen
# (docs/Container.md, Abschnitt 6).
if [ -f scripts/container/projekt.sh ]; then
  # shellcheck disable=SC1091
  . scripts/container/projekt.sh
fi

for werkzeug in docker curl; do
  if ! command -v "$werkzeug" >/dev/null 2>&1; then
    echo "Fehler: Das Werkzeug $werkzeug fehlt."
    exit 1
  fi
done
if ! docker info >/dev/null 2>&1; then
  echo "Fehler: Docker antwortet nicht. Läuft Docker auf diesem Rechner?"
  exit 1
fi

echo "1. Namen in den Startbeschreibungen prüfen"
if [ -n "${GITHUB_REPOSITORY:-}" ]; then
  # Ausgabe und Ergebnis getrennt behandeln: Hinge die Ausgabe direkt an sed,
  # zählte nur das Ergebnis von sed, und ein Fehler bliebe unbemerkt.
  ergebnis=0
  meldung=$(sh scripts/container/namen-pruefen.sh "$GITHUB_REPOSITORY" 2>&1) || ergebnis=$?
  echo "$meldung" | sed 's/^/   /'
  if [ "$ergebnis" -ne 0 ]; then
    exit 1
  fi
else
  echo "   Übersprungen: Das Repo ist hier nicht bekannt (GITHUB_REPOSITORY fehlt)."
fi

echo "2. Startbeschreibung für den echten Betrieb auf Formfehler prüfen"
# --no-env-resolution: Die Zugangsdaten-Datei liegt nur auf dem Server und
# muss hier nicht vorhanden sein.
if ! meldung=$(docker compose -f "$DATEI_ECHT" config --quiet --no-env-resolution 2>&1); then
  echo "Fehler: $DATEI_ECHT enthält einen Formfehler:"
  echo "$meldung" | sed 's/^/   /'
  exit 1
fi
echo "   $DATEI_ECHT ist in Ordnung."

# Wegwerf-Ordner mit allem, was die Testfassung auf dem Server auch vorfindet:
# Startbeschreibung, Zugangsdaten-Datei (hier ohne Werte) und Datenordner.
arbeit=$(mktemp -d)
cp "$DATEI" "$arbeit/$DATEI"
cp .env.example "$arbeit/.env"
mkdir "$arbeit/daten"
# Auf dem Server gehört der Datenordner dem Benutzer, unter dem der Container
# läuft. Hier gehört er dem, der die Prüfung startet; deshalb für alle offen.
chmod 777 "$arbeit/daten"

compose() {
  VERSION="$MARKE" docker compose --project-directory "$arbeit" -f "$arbeit/$DATEI" "$@"
}

bild=$(compose config --images | head -n 1)
container=$(compose config --format json | sed -n 's/.*"container_name": *"\([^"]*\)".*/\1/p' | head -n 1)
if [ -z "$bild" ] || [ -z "$container" ]; then
  echo "Fehler: Bild oder Name des Containers lassen sich aus $DATEI nicht lesen."
  rm -rf "$arbeit"
  exit 1
fi

if docker ps -a --format '{{.Names}}' | grep -qx "$container"; then
  echo "Fehler: Ein Container namens $container ist schon da. Erst klären, wo er herkommt."
  rm -rf "$arbeit"
  exit 1
fi

gestartet="nein"
gemeldet="nein"
aufraeumen() {
  ergebnis=$?
  # Bricht ein Befehl ohne eigene Meldung ab (zum Beispiel in
  # zusatz_pruefen außerhalb eines „if … fehlschlag“), soll der Abbruch
  # trotzdem erklärt sein und das Protokoll des Containers zeigen.
  if [ "$ergebnis" -ne 0 ] && [ "$gestartet" = "ja" ] && [ "$gemeldet" = "nein" ]; then
    echo "Fehler: Der Start-Test ist bei einer Prüfung ohne eigene Meldung abgebrochen (Ergebnis $ergebnis)."
    echo "Der letzte Schritt oben zeigt, wo."
    protokoll_zeigen
  fi
  if [ "$gestartet" = "ja" ]; then
    compose down --volumes --remove-orphans >/dev/null 2>&1 || true
  fi
  rm -rf "$arbeit" 2>/dev/null || true
}
trap aufraeumen EXIT

protokoll_zeigen() {
  echo
  echo "Protokoll des Containers:"
  docker logs "$container" 2>&1 | tail -n 50 | sed 's/^/   /' || true
}

fehlschlag() {
  gemeldet="ja"
  echo "Fehler: $1"
  protokoll_zeigen
  exit 1
}

# Die Fassung, die das Programm unten auf der Seite zeigt. Das Bild wird nur
# einmal gebaut und danach von ablage.yml umbenannt; beim Bau muss die
# Fassung deshalb schon feststehen. Sie folgt aus GITHUB_REF:
# refs/pull/<N>/merge ergibt pr-<N>, refs/tags/vX.Y.Z ergibt vX.Y.Z, alles
# andere (auch ein Bau auf dem Mac) ergibt „lokal“. Das Muster ist streng,
# weil der Wert in den Bau eingeht.
fassung="lokal"
case "${GITHUB_REF:-}" in
  refs/pull/*/merge)
    nummer="${GITHUB_REF#refs/pull/}"
    nummer="${nummer%/merge}"
    case "$nummer" in
      "" | *[!0-9]*) ;;
      *) fassung="pr-$nummer" ;;
    esac
    ;;
  refs/tags/v*)
    version="${GITHUB_REF#refs/tags/}"
    if printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$'; then
      fassung="$version"
    fi
    ;;
esac

echo "3. Bild bauen: $bild (Fassung $fassung)"
if [ -n "${GITHUB_REPOSITORY:-}" ]; then
  # Die Angabe verknüpft das Bild in der GitHub-Ablage mit dem Repo.
  docker build --quiet \
    --label "org.opencontainers.image.source=https://github.com/$GITHUB_REPOSITORY" \
    --label "org.opencontainers.image.revision=${GITHUB_SHA:-unbekannt}" \
    --build-arg "FASSUNG=$fassung" \
    -t "$bild" . >/dev/null
else
  docker build --quiet --build-arg "FASSUNG=$fassung" -t "$bild" . >/dev/null
fi

echo "4. Container $container starten"
gestartet="ja"
# --pull never: Es zählt das eben gebaute Bild, nicht eines aus der Ablage.
compose up --detach --pull never >/dev/null 2>&1 || fehlschlag "Der Container lässt sich nicht starten."

echo "5. Warten, bis er sich als gesund meldet (höchstens $WARTEZEIT Sekunden)"
gewartet=0
while :; do
  zustand=$(docker inspect --format '{{.State.Status}}/{{if .State.Health}}{{.State.Health.Status}}{{else}}ohne Selbstprüfung{{end}}' "$container" 2>/dev/null || echo "fehlt")
  case "$zustand" in
    running/healthy) break ;;
    running/starting) ;;
    "running/ohne Selbstprüfung") fehlschlag "Der Container hat keine Selbstprüfung (HEALTHCHECK im Dockerfile)." ;;
    *) fehlschlag "Der Container läuft nicht richtig (Zustand: $zustand)." ;;
  esac
  if [ "$gewartet" -ge "$WARTEZEIT" ]; then
    fehlschlag "Der Container hat sich nach $WARTEZEIT Sekunden nicht als gesund gemeldet."
  fi
  sleep 2
  gewartet=$((gewartet + 2))
done
echo "   Gesund nach etwa $gewartet Sekunden."

echo "6. Rechte und Neustart-Verhalten prüfen"
benutzer=$(docker exec "$container" id -u 2>/dev/null || echo "unbekannt")
case "$benutzer" in
  0) fehlschlag "Der Container läuft mit Administratorrechten (Benutzer 0)." ;;
  unbekannt) fehlschlag "Der Benutzer im Container lässt sich nicht feststellen." ;;
esac
neustart=$(docker inspect --format '{{.HostConfig.RestartPolicy.Name}}' "$container")
case "$neustart" in
  unless-stopped | always) ;;
  *) fehlschlag "Der Container startet nach einem Neustart des Servers nicht von selbst (restart: $neustart)." ;;
esac
echo "   Läuft als Benutzer $benutzer, Neustart: $neustart."

echo "7. Seiten und Logo abrufen"
adresse=$(compose port app 8080 2>/dev/null | head -n 1)
port="${adresse##*:}"
if [ -z "$port" ]; then
  fehlschlag "Der Port des Containers lässt sich nicht feststellen."
fi
# PFADE wird an den Leerzeichen getrennt. set -f verhindert, dass ein
# Eintrag mit * oder ? als Dateimuster auf dem Prüfrechner gelesen wird.
set -f
for pfad in $PFADE /logo.svg; do
  code=$(curl --silent --output /dev/null --max-time 10 --write-out '%{http_code}' "http://127.0.0.1:$port$pfad" || true)
  if [ "$code" != "200" ]; then
    fehlschlag "http://127.0.0.1:$port$pfad antwortet mit „$code“ statt 200."
  fi
  echo "   $pfad antwortet (Port $port)."
done
set +f

echo "8. Datenordner beschreiben"
if ! docker exec "$container" sh -c 'echo probe > /daten/.schreibprobe && rm /daten/.schreibprobe' >/dev/null 2>&1; then
  fehlschlag "Der Container kann nicht in seinen Datenordner /daten schreiben."
fi
echo "   Schreiben und Löschen klappt."

if command -v zusatz_pruefen >/dev/null 2>&1; then
  echo "8a. Eigene Prüfungen des Projekts"
  zusatz_pruefen
fi

echo "9. Aufräumen"
compose down --volumes --remove-orphans >/dev/null 2>&1
gestartet="nein"

echo "Start-Test bestanden. Das Bild $bild steht bereit."
