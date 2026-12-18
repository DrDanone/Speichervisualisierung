#!/bin/sh
# Tests für namen-pruefen.sh. Laufen ohne Docker und ohne Netz:
#   sh scripts/container/namen-pruefen.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

skript="$(dirname "$0")/namen-pruefen.sh"
wurzel="$(dirname "$0")/../.."
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

fehlschlaege=0

# erwarte <Beschreibung> <erwarteter Code> <erwarteter Text> <Befehl ...>
erwarte() {
  beschreibung="$1"
  code_soll="$2"
  text_soll="$3"
  shift 3
  code_ist=0
  ausgabe=$("$@" 2>&1) || code_ist=$?
  if [ "$code_ist" -ne "$code_soll" ]; then
    echo "FEHLER: $beschreibung (Code $code_ist statt $code_soll)"
    echo "$ausgabe" | sed 's/^/   /'
    fehlschlaege=$((fehlschlaege + 1))
  elif ! printf '%s' "$ausgabe" | grep -q -- "$text_soll"; then
    echo "FEHLER: $beschreibung (Text „$text_soll“ fehlt)"
    echo "$ausgabe" | sed 's/^/   /'
    fehlschlaege=$((fehlschlaege + 1))
  else
    echo "ok: $beschreibung"
  fi
}

# Legt in einem neuen Ordner zwei Startbeschreibungen für den Kurznamen an.
anlegen() {
  ziel="$arbeit/$1"
  kurzname="$2"
  mkdir -p "$ziel"
  cat > "$ziel/docker-compose.zimaos.yml" <<DATEI
# Kommentar mit /DATA/AppData/irgendwas zählt nicht
name: $kurzname
services:
  $kurzname:
    image: ghcr.io/drdanone/$kurzname:v1.2.3
    container_name: $kurzname
    env_file:
      - /DATA/AppData/$kurzname/.env
    volumes:
      - type: bind
        source: /DATA/AppData/$kurzname/daten
        target: /daten
x-casaos:
  main: $kurzname
DATEI
  cat > "$ziel/docker-compose.test.yml" <<DATEI
name: $kurzname-test
services:
  app:
    image: ghcr.io/drdanone/$kurzname:\${VERSION:?Bitte VERSION angeben}
    container_name: "$kurzname-test" # Testfassung
    volumes:
      - ./daten:/daten
DATEI
  mkdir -p "$ziel/scripts/server/testfassung"
  cat > "$ziel/scripts/server/testfassung/docker-compose.yml" <<DATEI
name: $kurzname-test
services:
  $kurzname-test:
    image: ghcr.io/drdanone/$kurzname:v0.1.0
    container_name: $kurzname-test
    env_file:
      - /DATA/AppData/$kurzname-test/.env
    volumes:
      - type: bind
        source: /DATA/AppData/$kurzname-test/daten
        target: /daten
x-casaos:
  main: $kurzname-test
DATEI
}

anlegen passend wetter
erwarte "passende Namen werden angenommen" 0 "Kurzname wetter" \
  sh "$skript" DrDanone/wetter "$arbeit/passend"

erwarte "Großschreibung im Repo-Namen spielt keine Rolle" 0 "passen zum Repo" \
  sh "$skript" DRDANONE/Wetter "$arbeit/passend"

erwarte "Name eines anderen Projekts wird abgelehnt" 1 "erwartet wird „regen“" \
  sh "$skript" DrDanone/regen "$arbeit/passend"

erwarte "fremdes Bild wird abgelehnt" 1 "erwartet wird „ghcr.io/drdanone/regen:<Version>“" \
  sh "$skript" DrDanone/regen "$arbeit/passend"

erwarte "fremder Datenordner wird abgelehnt" 1 "erwartet wird „/DATA/AppData/regen“" \
  sh "$skript" DrDanone/regen "$arbeit/passend"

erwarte "anderer Besitzer wird abgelehnt" 1 "ghcr.io/jemand/wetter" \
  sh "$skript" jemand/wetter "$arbeit/passend"

anlegen ohne-test wetter
sed -i.bak 's/container_name: "wetter-test"/container_name: "wetter"/' "$arbeit/ohne-test/docker-compose.test.yml"
erwarte "Testfassung mit dem Namen des echten Containers wird abgelehnt" 1 "erwartet wird „wetter-test“" \
  sh "$skript" DrDanone/wetter "$arbeit/ohne-test"

anlegen testfassung-falsch wetter
sed -i.bak 's#/DATA/AppData/wetter-test/daten#/DATA/AppData/wetter/daten#' "$arbeit/testfassung-falsch/scripts/server/testfassung/docker-compose.yml"
erwarte "feste Testfassung mit dem Datenordner des echten Betriebs wird abgelehnt" 1 "erwartet wird „/DATA/AppData/wetter-test“" \
  sh "$skript" DrDanone/wetter "$arbeit/testfassung-falsch"

anlegen testfassung-fehlt wetter
rm "$arbeit/testfassung-fehlt/scripts/server/testfassung/docker-compose.yml"
erwarte "fehlende Startbeschreibung der festen Testfassung wird gemeldet" 1 "scripts/server/testfassung/docker-compose.yml fehlt" \
  sh "$skript" DrDanone/wetter "$arbeit/testfassung-fehlt"

anlegen ohne-version wetter
sed -i.bak 's/:v1.2.3//' "$arbeit/ohne-version/docker-compose.zimaos.yml"
erwarte "Bild ohne Version wird abgelehnt" 1 "<Version>" \
  sh "$skript" DrDanone/wetter "$arbeit/ohne-version"

anlegen unvollstaendig wetter
rm "$arbeit/unvollstaendig/docker-compose.test.yml"
erwarte "fehlende Datei wird gemeldet" 1 "docker-compose.test.yml fehlt" \
  sh "$skript" DrDanone/wetter "$arbeit/unvollstaendig"

anlegen ohne-namen wetter
sed -i.bak '/container_name/d' "$arbeit/ohne-namen/docker-compose.zimaos.yml"
erwarte "fehlende Angabe container_name wird gemeldet" 1 "fehlt die Angabe container_name" \
  sh "$skript" DrDanone/wetter "$arbeit/ohne-namen"

anlegen falscher-gesamtname wetter
sed -i.bak 's/^name: wetter$/name: regen/' "$arbeit/falscher-gesamtname/docker-compose.zimaos.yml"
erwarte "falscher Name oben in der Startbeschreibung wird abgelehnt" 1 "steht oben der Name „regen“" \
  sh "$skript" DrDanone/wetter "$arbeit/falscher-gesamtname"

anlegen falsche-kachel wetter
sed -i.bak 's/main: wetter/main: regen/' "$arbeit/falsche-kachel/docker-compose.zimaos.yml"
erwarte "Kachel, die auf einen anderen Dienst zeigt, wird abgelehnt" 1 "steht bei main „regen“" \
  sh "$skript" DrDanone/wetter "$arbeit/falsche-kachel"

erwarte "Aufruf ohne Repo erklärt den Aufruf" 2 "Aufruf:" \
  sh "$skript"

erwarte "Repo ohne Besitzer wird abgelehnt" 2 "nicht die Form" \
  sh "$skript" wetter "$arbeit/passend"

# Die Startbeschreibungen dieses Repos müssen zu diesem Repo passen, nicht fest
# zur Vorlage; sonst würde die Prüfung nach „Projekt einrichten“ rot. Welches
# Repo es ist, weiß die automatische Prüfung (GITHUB_REPOSITORY). Auf dem Mac
# liest der Test es aus der Adresse des Repos; fehlt auch die, entfällt er.
repo="${GITHUB_REPOSITORY:-}"
if [ -z "$repo" ]; then
  adresse=$(git -C "$wurzel" remote get-url origin 2>/dev/null || true)
  repo=$(printf '%s' "$adresse" | sed -n 's#^.*github\.com[:/]\([^/]*/[^/]*\)$#\1#p' | sed 's/\.git$//')
fi
if [ -n "$repo" ]; then
  erwarte "die Startbeschreibungen dieses Repos passen zu $repo" 0 "passen zum Repo" \
    sh "$skript" "$repo" "$wurzel"
else
  echo "übersprungen: Das Repo ist hier nicht bekannt (GITHUB_REPOSITORY fehlt, keine GitHub-Adresse)."
fi

if [ "$fehlschlaege" -ne 0 ]; then
  echo
  echo "$fehlschlaege Test(s) fehlgeschlagen."
  exit 1
fi
echo
echo "Alle Tests bestanden."
