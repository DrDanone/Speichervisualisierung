#!/bin/sh
# Tests für umstellen.sh. Laufen ohne Docker, ohne ZimaOS und ohne Netz:
# Ersatzprogramme für docker und casaos-cli schreiben nur auf, womit sie
# aufgerufen wurden, und melden einen gesunden Container mit dem Bild, das in
# der Startbeschreibung steht.
#   sh scripts/server/testfassung/umstellen.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

fehlschlaege=0

# Name, Kurzname und Port aus der Startbeschreibung des Projekts lesen, damit
# die Tests in jedem Projekt ohne Anpassung laufen.
APP_NAME="$(sed -n 's/^name:[[:space:]]*//p' "$quelle/docker-compose.yml" | head -n 1)"
KURZNAME="${APP_NAME%-test}"
TEST_PORT="$(sed -n 's/^[[:space:]]*published:[[:space:]]*"\{0,1\}\([0-9]*\)"\{0,1\}.*/\1/p' "$quelle/docker-compose.yml" | head -n 1)"
export APP_NAME KURZNAME

fehler() {
  echo "FEHLER: $1"
  echo "$2" | sed 's/^/   /'
  fehlschlaege=$((fehlschlaege + 1))
}

mkdir "$arbeit/bin"
# ERSATZ_APPS: Ausgabe von „list apps“ (Standard: die App ist schon installiert).
cat > "$arbeit/bin/casaos-cli" <<'DATEI'
#!/bin/sh
echo "casaos-cli $*" >> "$PROTOKOLL"
case "$*" in
  *"list apps"*)
    [ -z "${ERSATZ_LISTE_SCHEITERT:-}" ] || exit 1
    echo "${ERSATZ_APPS:-$APP_NAME}" ;;
esac
DATEI
# docker inspect meldet das Bild aus der Startbeschreibung, einen Start in der
# Zukunft und „healthy“. ERSATZ_GESUND=nein: Der Container wird nie gesund.
# ERSATZ_LAEUFT=true: Der Container lässt sich nicht anhalten.
# ERSATZ_CONTAINERID: Kennung des Bildes, mit dem der Container läuft; das
# frisch geholte Bild hat die Kennung sha256:neu.
cat > "$arbeit/bin/docker" <<'DATEI'
#!/bin/sh
echo "docker $*" >> "$PROTOKOLL"
case "$1" in
  image)
    case "$*" in
      *RepoDigests*) echo "ghcr.io/drdanone/$KURZNAME@sha256:abc" ;;
      *) echo sha256:neu ;;
    esac ;;
  inspect)
    case "$*" in *State.Running*) echo "${ERSATZ_LAEUFT:-false}"; exit 0 ;; esac
    bild=$(sed -n 's/^    image: //p' "$TESTFASSUNG_ORDNER/docker-compose.yml")
    if [ "${ERSATZ_GESUND:-ja}" = ja ]; then gesund=healthy; else gesund=starting; fi
    [ -z "${ERSATZ_KURZER_NAME:-}" ] || bild="${bild%@*}"
    echo "$bild ${ERSATZ_CONTAINERID:-sha256:neu} 2999-01-01T00:00:00.000000000Z $gesund" ;;
esac
DATEI
cat > "$arbeit/bin/sleep" <<'DATEI'
#!/bin/sh
DATEI
chmod +x "$arbeit/bin/"*

# Legt einen Ordner wie auf dem Server an, mit altem Datenstand.
anlegen() {
  ordner="$arbeit/$1"
  mkdir -p "$ordner/daten"
  echo alt > "$ordner/daten/datei"
  cp "$quelle/docker-compose.yml" "$ordner/"
}

# erwarte <Beschreibung> <Exit-Code> <Text in der Ausgabe> -- <Befehl …>
erwarte() {
  beschreibung="$1"; code="$2"; text="$3"; shift 4
  set +e
  ausgabe=$("$@" 2>&1)
  ist=$?
  set -e
  if [ "$ist" -ne "$code" ]; then
    fehler "$beschreibung: Exit-Code $ist statt $code" "$ausgabe"
  elif ! printf '%s' "$ausgabe" | grep -qF -- "$text"; then
    fehler "$beschreibung: „$text“ fehlt in der Ausgabe" "$ausgabe"
  else
    echo "ok: $beschreibung"
  fi
}

# lauf <Ordner> <Fassung> [NAME=Wert …]: umstellen.sh mit den Ersatzprogrammen
lauf() {
  ordner="$1"; fassung="$2"; shift 2
  env TESTFASSUNG_WARTEN=3 "$@" TESTFASSUNG_ORDNER="$arbeit/$ordner" PROTOKOLL="$arbeit/$ordner.protokoll" \
    PATH="$arbeit/bin:$PATH" sh "$quelle/umstellen.sh" "$fassung"
}

# Ungültige Fassungen: Abbruch, bevor irgendetwas aufgerufen wird.
for falsch in "" "pr-" "pr-12a" "main" "latest" "v1.2" 'pr-1;rm -rf /' "pr-1
v1.0.0"; do
  anlegen ungueltig
  erwarte "ungültige Fassung „$falsch“ wird abgelehnt" 1 "Aufruf:" -- lauf ungueltig "$falsch"
  if [ -e "$arbeit/ungueltig.protokoll" ]; then
    fehler "bei „$falsch“ wurde trotzdem etwas aufgerufen" "$(cat "$arbeit/ungueltig.protokoll")"
  fi
  rm -rf "$arbeit/ungueltig" "$arbeit/ungueltig.protokoll"
done

# Umstellen auf einen Pull Request; Name, Bild und Port kommen aus der Startbeschreibung.
anlegen pr
erwarte "Umstellen auf pr-12 klappt und nennt den Port der Testfassung" 0 "Port $TEST_PORT zeigt jetzt pr-12" -- lauf pr pr-12
[ "$(grep -c '^    image:' "$arbeit/pr/docker-compose.yml")" -eq 1 ] \
  || fehler "Startbeschreibung hat nicht genau eine Zeile image:" "$(grep image: "$arbeit/pr/docker-compose.yml")"
[ "$(cat "$arbeit/pr/daten.vorher/datei")" = alt ] \
  || fehler "alter Datenstand liegt nicht in daten.vorher" "$(ls -la "$arbeit/pr")"
[ -d "$arbeit/pr/daten" ] && [ -z "$(ls -A "$arbeit/pr/daten")" ] \
  || fehler "daten ist nach dem Umstellen nicht leer" "$(ls -la "$arbeit/pr/daten" 2>&1)"
grep -q "docker stop -t 30 $APP_NAME" "$arbeit/pr.protokoll" \
  || fehler "Container wurde nicht angehalten" "$(cat "$arbeit/pr.protokoll")"
grep -q "casaos-cli app-management apply $APP_NAME -f $arbeit/pr/docker-compose.yml" "$arbeit/pr.protokoll" \
  || fehler "ZimaOS wurde nicht mit der Startbeschreibung umgestellt" "$(cat "$arbeit/pr.protokoll")"

# ZimaOS führt nur Apps mit Container. Ohne ihn würde die App beim nächsten Mal
# ein zweites Mal installiert; er bleibt deshalb stehen.
if grep -q "docker rm" "$arbeit/pr.protokoll"; then
  fehler "Container der installierten App wurde entfernt" "$(cat "$arbeit/pr.protokoll")"
fi
# Die Kennung des Standes in der Zeile image: sorgt dafür, dass ZimaOS den
# Container auch bei gleichem Namen pr-<Nummer> neu anlegt.
grep -q "^    image: ghcr.io/drdanone/$KURZNAME:pr-12@sha256:abc\$" "$arbeit/pr/docker-compose.yml" \
  || fehler "Startbeschreibung nennt den Stand des Bildes nicht" "$(grep image: "$arbeit/pr/docker-compose.yml")"
if grep -q "app-management install" "$arbeit/pr.protokoll"; then
  fehler "bei bereits installierter App wurde neu installiert" "$(cat "$arbeit/pr.protokoll")"
fi

# Erste Einrichtung: Die App ist noch nicht in ZimaOS, also wird sie installiert, nicht umgestellt.
anlegen neu
erwarte "erste Einrichtung installiert die App" 0 "wird installiert" -- lauf neu pr-7 ERSATZ_APPS=andere-app
grep -q "casaos-cli app-management install -f $arbeit/neu/docker-compose.yml" "$arbeit/neu.protokoll" \
  || fehler "App wurde nicht installiert" "$(cat "$arbeit/neu.protokoll")"
if grep -q "app-management apply" "$arbeit/neu.protokoll"; then
  fehler "bei fehlender App wurde apply aufgerufen" "$(cat "$arbeit/neu.protokoll")"
fi
grep -q "^    image: ghcr.io/drdanone/$KURZNAME:pr-7@sha256:abc\$" "$arbeit/neu/docker-compose.yml" \
  || fehler "vor der Installation zeigt die Startbeschreibung nicht auf pr-7" "$(grep image: "$arbeit/neu/docker-compose.yml")"

# Eintrag in ZimaOS noch da, aber nicht in der Liste: Ein Installieren legte
# ihn ein zweites Mal an. Abbruch, ohne etwas zu ändern.
anlegen verwaist
mkdir -p "$arbeit/apps/$APP_NAME"
erwarte "verwaister Eintrag führt zum Abbruch" 1 "ein zweites Mal" -- lauf verwaist pr-7 ERSATZ_APPS=andere-app TESTFASSUNG_APPS="$arbeit/apps"
anlegen ohneliste
erwarte "nicht abrufbare Liste führt zum Abbruch" 1 "Liste der Apps" -- lauf ohneliste pr-7 ERSATZ_LISTE_SCHEITERT=ja
for fall in verwaist ohneliste; do
  if grep -Eq "docker (stop|rm)|app-management (install|apply)" "$arbeit/$fall.protokoll" || [ -e "$arbeit/$fall/daten.vorher" ]; then
    fehler "trotz Abbruch ($fall) wurde etwas verändert" "$(cat "$arbeit/$fall.protokoll")"
  fi
done

# Nach einer Neuinstallation nennt der Container das Bild ohne @sha256; das
# richtige Bild (gleiche Kennung) gilt trotzdem als umgestellt.
anlegen kurz
erwarte "kurzer Bildname mit richtiger Kennung wird als fertig gemeldet" 0 "zeigt jetzt pr-9" -- lauf kurz pr-9 ERSATZ_APPS=andere-app TESTFASSUNG_APPS="$arbeit/keine" ERSATZ_KURZER_NAME=ja

# Läuft der Container noch mit einem anderen Stand des Bildes, scheitert das Skript.
anlegen altstand
erwarte "Container mit altem Stand des Bildes wird nicht als fertig gemeldet" 1 "anderen Stand des Bildes" -- lauf altstand pr-8 ERSATZ_CONTAINERID=sha256:alt

# Zweites Umstellen mit Grundstand: Nur der letzte Datenstand bleibt als daten.vorher.
echo neu > "$arbeit/pr/daten/datei"
cat > "$arbeit/pr/grundstand.sh" <<'DATEI'
echo "Grundstand für $1 angelegt"
DATEI
erwarte "Umstellen auf eine Version legt den Grundstand an" 0 "Grundstand für $APP_NAME angelegt" -- lauf pr v1.2.3
[ "$(cat "$arbeit/pr/daten.vorher/datei")" = neu ] \
  || fehler "daten.vorher enthält nicht den letzten Stand" "$(cat "$arbeit/pr/daten.vorher/datei")"

# Scheitert der Grundstand, endet das Skript mit Fehler.
echo "exit 3" > "$arbeit/pr/grundstand.sh"
erwarte "gescheiterter Grundstand wird gemeldet" 1 "grundstand.sh ist gescheitert" -- lauf pr pr-13

# Wird der Container nicht gesund, bricht das Skript ab und legt keinen Grundstand an.
anlegen krank
cat > "$arbeit/krank/grundstand.sh" <<'DATEI'
: > "$TESTFASSUNG_ORDNER/grundstand-gelaufen"
DATEI
erwarte "nicht gesunder Container führt zum Abbruch" 1 "nach 24 Sekunden nicht gesund" -- lauf krank pr-5 ERSATZ_GESUND=nein TESTFASSUNG_WARTEN=12
grep -q "app-management start $APP_NAME" "$arbeit/krank.protokoll" \
  || fehler "angehaltener Container wurde nicht ausdrücklich gestartet" "$(cat "$arbeit/krank.protokoll")"
if [ -e "$arbeit/krank/grundstand-gelaufen" ]; then
  fehler "trotz Abbruch wurde der Grundstand angelegt" "$(ls -la "$arbeit/krank")"
fi

# Lässt sich der Container nicht anhalten, bleiben die Daten unangetastet.
anlegen laeuft
erwarte "Container, der nicht anhält, führt zum Abbruch" 1 "lässt sich nicht anhalten" -- lauf laeuft pr-5 ERSATZ_LAEUFT=true
[ "$(cat "$arbeit/laeuft/daten/datei")" = alt ] && [ ! -e "$arbeit/laeuft/daten.vorher" ] \
  || fehler "Daten wurden trotz laufendem Container verändert" "$(ls -la "$arbeit/laeuft")"
if grep -Eq "app-management (install|apply)" "$arbeit/laeuft.protokoll"; then
  fehler "trotz Abbruch wurde ZimaOS umgestellt" "$(cat "$arbeit/laeuft.protokoll")"
fi

# Unvollständige Startbeschreibung: Abbruch, bevor etwas passiert.
anlegen kaputt
sed -i.bak '/container_name:/d' "$arbeit/kaputt/docker-compose.yml"
erwarte "fehlende Angaben in der Startbeschreibung werden gemeldet" 1 "fehlen name, container_name" -- lauf kaputt pr-5
if [ -e "$arbeit/kaputt.protokoll" ]; then
  fehler "trotz fehlender Angaben wurde etwas aufgerufen" "$(cat "$arbeit/kaputt.protokoll")"
fi

if [ "$fehlschlaege" -gt 0 ]; then
  echo "$fehlschlaege Test(s) fehlgeschlagen."
  exit 1
fi
echo "Alle Tests bestanden."
