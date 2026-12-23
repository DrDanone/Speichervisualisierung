#!/bin/sh
# Tests für pruefen.sh: Einbinden von projekt.sh, Namen in den
# Startbeschreibungen, Meldungen bei einem Abbruch und die Liste der Seiten.
# Laufen ohne Docker und ohne Netz: Ein Ersatz für docker schreibt nur auf,
# womit er aufgerufen wurde. So lässt sich prüfen, ob pruefen.sh bei
# unpassenden Namen abbricht, bevor irgendetwas gebaut oder gestartet wird.
#   sh scripts/container/pruefen.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

fehlschlaege=0

fehler() {
  echo "FEHLER: $1"
  echo "$2" | sed 's/^/   /'
  fehlschlaege=$((fehlschlaege + 1))
}

# Ersatz für docker und curl: schreibt den Aufruf ins Protokoll, antwortet
# ohne Ausgabe und meldet Erfolg.
mkdir "$arbeit/bin"
for werkzeug in docker curl; do
  cat > "$arbeit/bin/$werkzeug" <<'DATEI'
#!/bin/sh
echo "$(basename "$0") $*" >> "$PROTOKOLL"
DATEI
  chmod +x "$arbeit/bin/$werkzeug"
done

# Legt ein Mini-Repo mit den beiden Skripten und Startbeschreibungen für den
# Kurznamen an, ohne projekt.sh (die Datei ist für pruefen.sh freiwillig).
anlegen() {
  ziel="$arbeit/$1"
  kurzname="$2"
  mkdir -p "$ziel/scripts/container"
  cp "$quelle/pruefen.sh" "$quelle/namen-pruefen.sh" "$ziel/scripts/container/"
  : > "$ziel/.env.example"
  cat > "$ziel/docker-compose.zimaos.yml" <<DATEI
name: $kurzname
services:
  $kurzname:
    image: ghcr.io/drdanone/$kurzname:v0.1.0
    container_name: $kurzname
    volumes:
      - /DATA/AppData/$kurzname/daten:/daten
DATEI
  cat > "$ziel/docker-compose.test.yml" <<DATEI
name: $kurzname-test
services:
  app:
    image: ghcr.io/drdanone/$kurzname:\${VERSION:?Bitte VERSION angeben}
    container_name: $kurzname-test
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

# starten <Mini-Repo> <Repo oder leer>: setzt code, ausgabe und protokoll.
starten() {
  PROTOKOLL="$arbeit/$1.protokoll"
  : > "$PROTOKOLL"
  export PROTOKOLL
  code=0
  if [ -n "$2" ]; then
    ausgabe=$(PATH="$arbeit/bin:$PATH" GITHUB_REPOSITORY="$2" sh "$arbeit/$1/scripts/container/pruefen.sh" 2>&1) || code=$?
  else
    ausgabe=$(env -u GITHUB_REPOSITORY PATH="$arbeit/bin:$PATH" sh "$arbeit/$1/scripts/container/pruefen.sh" 2>&1) || code=$?
  fi
  protokoll=$(cat "$PROTOKOLL")
}

# Fall 1: In den Startbeschreibungen steht noch der Name eines anderen Projekts.
anlegen falsch projekt-vorlage
starten falsch DrDanone/wetter
if [ "$code" -ne 1 ]; then
  fehler "unpassende Namen brechen die Prüfung ab (Code $code statt 1)" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "passen nicht zum Repo"; then
  fehler "unpassende Namen brechen die Prüfung ab (deutsche Erklärung fehlt)" "$ausgabe"
elif printf '%s' "$ausgabe" | grep -q "^2\. "; then
  fehler "unpassende Namen brechen die Prüfung ab (sie läuft weiter zu Schritt 2)" "$ausgabe"
elif printf '%s' "$protokoll" | grep -v -x "docker info" | grep -q .; then
  fehler "unpassende Namen brechen die Prüfung ab (Docker wurde trotzdem benutzt)" "$protokoll"
else
  echo "ok: unpassende Namen brechen die Prüfung ab, bevor etwas gebaut wird"
fi

# Fall 2: Die Namen passen; die Prüfung geht zu Schritt 2 weiter.
anlegen passend wetter
starten passend DrDanone/wetter
if ! printf '%s' "$ausgabe" | grep -q "passen zum Repo DrDanone/wetter"; then
  fehler "passende Namen werden angenommen" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "^2\. "; then
  fehler "passende Namen werden angenommen (Schritt 2 fehlt)" "$ausgabe"
else
  echo "ok: passende Namen werden angenommen, die Prüfung läuft weiter"
fi

# Fall 3: Ohne bekanntes Repo wird der Schritt übersprungen, nicht verweigert.
starten passend ""
if ! printf '%s' "$ausgabe" | grep -q "Übersprungen"; then
  fehler "ohne bekanntes Repo wird die Namensprüfung übersprungen" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "^2\. "; then
  fehler "ohne bekanntes Repo läuft die Prüfung weiter (Schritt 2 fehlt)" "$ausgabe"
else
  echo "ok: ohne bekanntes Repo wird die Namensprüfung übersprungen"
fi

# Fall 4: Die Datei projekt.sh des Projekts wird eingebunden, bevor die
# Prüfung beginnt.
anlegen eigen wetter
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
echo "projekt.sh eingebunden"
PFADE="/healthz /anmelden/"
DATEI
starten eigen DrDanone/wetter
if ! printf '%s\n' "$ausgabe" | head -n 1 | grep -qx "projekt.sh eingebunden"; then
  fehler "projekt.sh wird vor der Prüfung eingebunden" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "^2\. "; then
  fehler "nach dem Einbinden von projekt.sh läuft die Prüfung weiter" "$ausgabe"
else
  echo "ok: projekt.sh wird vor der Prüfung eingebunden"
fi

# Fall 5: Ein Fehler in projekt.sh bricht die Prüfung ab, statt ihn zu
# übergehen.
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
false
DATEI
starten eigen DrDanone/wetter
if [ "$code" -eq 0 ] || printf '%s' "$ausgabe" | grep -q "^1\. "; then
  fehler "ein Fehler in projekt.sh bricht die Prüfung ab (Code $code)" "$ausgabe"
else
  echo "ok: ein Fehler in projekt.sh bricht die Prüfung ab"
fi

# Fall 6: Die mitgelieferte projekt.sh lässt sich ohne Fehler einbinden.
cp "$quelle/projekt.sh" "$arbeit/eigen/scripts/container/projekt.sh"
starten eigen DrDanone/wetter
if ! printf '%s' "$ausgabe" | grep -q "^2\. "; then
  fehler "die mitgelieferte projekt.sh lässt sich einbinden" "$ausgabe"
else
  echo "ok: die mitgelieferte projekt.sh lässt sich einbinden"
fi

# Für die übrigen Fälle läuft der ganze Start-Test: Ein ausführlicherer
# Ersatz für docker und curl spielt einen gesunden Container nach.
mkdir "$arbeit/voll"
cat > "$arbeit/voll/docker" <<'DATEI'
#!/bin/sh
echo "docker $*" >> "$PROTOKOLL"
case "$*" in
  *"config --images"*) echo "ghcr.io/drdanone/wetter:pruefung" ;;
  *"config --format json"*) echo '{"services": {"app": {"container_name": "wetter-test"}}}' ;;
  *"port app 8080"*) echo "0.0.0.0:12345" ;;
  *"State.Status"*) echo "running/healthy" ;;
  *"RestartPolicy"*) echo "unless-stopped" ;;
  *"exec wetter-test id -u"*) echo "999" ;;
  *"exec wetter-test cat /proc/1/status"*)
    printf 'CapPrm:\t0000000000000004\nCapEff:\t0000000000000004\nNoNewPrivs:\t1\nSeccomp_filters:\t2\n' ;;
  "logs wetter-test") echo "Protokollzeile des Containers" ;;
  *"/speicher schreibprobe"*) if [ -n "${ERSATZ_SCHREIBPROBE_SCHEITERT:-}" ]; then exit 1; fi ;;
esac
DATEI
cat > "$arbeit/voll/curl" <<'DATEI'
#!/bin/sh
echo "curl $*" >> "$PROTOKOLL"
printf '200'
DATEI
chmod +x "$arbeit/voll/docker" "$arbeit/voll/curl"

# voll <Mini-Repo>: wie starten, aber mit dem ausführlichen Ersatz.
voll() {
  PROTOKOLL="$arbeit/$1.protokoll"
  : > "$PROTOKOLL"
  export PROTOKOLL
  code=0
  ausgabe=$(PATH="$arbeit/voll:$PATH" GITHUB_REPOSITORY=DrDanone/wetter sh "$arbeit/$1/scripts/container/pruefen.sh" 2>&1) || code=$?
  protokoll=$(cat "$PROTOKOLL")
}

# Fall 7: Mit der mitgelieferten projekt.sh läuft der Start-Test bis zum Ende.
voll eigen
if [ "$code" -ne 0 ] || ! printf '%s' "$ausgabe" | grep -q "^Start-Test bestanden"; then
  fehler "der ganze Start-Test läuft mit dem Ersatz durch (Code $code)" "$ausgabe"
else
  echo "ok: der ganze Start-Test läuft mit dem Ersatz durch"
fi

# Fall 8: Bricht eine eigene Prüfung ohne Meldung ab, erklärt der Start-Test
# den Abbruch und zeigt das Protokoll des Containers.
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
zusatz_pruefen() {
  false
}
DATEI
voll eigen
if [ "$code" -eq 0 ]; then
  fehler "ein stiller Abbruch in zusatz_pruefen macht die Prüfung rot" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "ohne eigene Meldung abgebrochen"; then
  fehler "ein stiller Abbruch in zusatz_pruefen wird erklärt" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "Protokollzeile des Containers"; then
  fehler "nach einem stillen Abbruch steht das Protokoll des Containers da" "$ausgabe"
elif ! printf '%s' "$protokoll" | grep -q "compose .* down"; then
  fehler "nach einem stillen Abbruch wird der Container abgeräumt" "$protokoll"
else
  echo "ok: ein stiller Abbruch in zusatz_pruefen wird erklärt"
fi

# Fall 9: Eine Meldung über fehlschlag erscheint nur einmal, ohne die
# allgemeine Meldung und ohne doppeltes Protokoll.
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
zusatz_pruefen() {
  fehlschlag "Im Datenordner fehlt die Datenbank."
}
DATEI
voll eigen
if [ "$code" -ne 1 ] || ! printf '%s' "$ausgabe" | grep -q "^Fehler: Im Datenordner fehlt die Datenbank.$"; then
  fehler "fehlschlag aus zusatz_pruefen bricht mit der eigenen Meldung ab (Code $code)" "$ausgabe"
elif printf '%s' "$ausgabe" | grep -q "ohne eigene Meldung"; then
  fehler "nach fehlschlag kommt keine zweite, allgemeine Meldung" "$ausgabe"
elif [ "$(printf '%s\n' "$ausgabe" | grep -c "Protokollzeile des Containers")" -ne 1 ]; then
  fehler "nach fehlschlag steht das Protokoll genau einmal da" "$ausgabe"
else
  echo "ok: fehlschlag aus zusatz_pruefen meldet sich genau einmal"
fi

# Fall 10: Ein Eintrag in PFADE mit * wird als Seite abgerufen, nicht als
# Dateimuster auf dem Prüfrechner aufgelöst.
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
# shellcheck disable=SC2034
PFADE="/*"
DATEI
voll eigen
if [ "$code" -ne 0 ]; then
  fehler "ein Eintrag mit * lässt den Start-Test durchlaufen (Code $code)" "$ausgabe"
elif ! printf '%s' "$protokoll" | grep -q "http://127.0.0.1:12345/\*$"; then
  fehler "ein Eintrag mit * wird wörtlich abgerufen" "$protokoll"
else
  echo "ok: ein Eintrag mit * wird wörtlich abgerufen"
fi

# Fälle 11 bis 15: Die Fassung, die beim Bau mitgegeben wird, folgt aus
# GITHUB_REF.
cat > "$arbeit/eigen/scripts/container/projekt.sh" <<'DATEI'
#!/bin/sh
DATEI

# fassung_pruefen <Beschreibung> <GITHUB_REF oder leer> <erwartete Fassung>
fassung_pruefen() {
  PROTOKOLL="$arbeit/eigen.protokoll"
  : > "$PROTOKOLL"
  export PROTOKOLL
  code=0
  if [ -n "$2" ]; then
    ausgabe=$(PATH="$arbeit/voll:$PATH" GITHUB_REPOSITORY=DrDanone/wetter GITHUB_REF="$2" sh "$arbeit/eigen/scripts/container/pruefen.sh" 2>&1) || code=$?
  else
    ausgabe=$(env -u GITHUB_REF PATH="$arbeit/voll:$PATH" GITHUB_REPOSITORY=DrDanone/wetter sh "$arbeit/eigen/scripts/container/pruefen.sh" 2>&1) || code=$?
  fi
  protokoll=$(cat "$PROTOKOLL")
  if ! printf '%s\n' "$protokoll" | grep -q "^docker build .*--build-arg FASSUNG=$3 "; then
    fehler "$1 (erwartet FASSUNG=$3)" "$protokoll"
  else
    echo "ok: $1"
  fi
}

fassung_pruefen "ein Pull Request gibt pr-<Nummer> als Fassung mit" refs/pull/12/merge pr-12
fassung_pruefen "ein Tag gibt vX.Y.Z als Fassung mit" refs/tags/v1.2.3 v1.2.3
fassung_pruefen "ein Zweig ergibt die Fassung lokal" refs/heads/main lokal
fassung_pruefen "ohne GITHUB_REF ergibt sich die Fassung lokal" "" lokal
fassung_pruefen "ein Tag mit fremdem Inhalt ergibt die Fassung lokal" "refs/tags/v1.2.3;rm" lokal
fassung_pruefen "eine Pull-Request-Nummer mit fremdem Inhalt ergibt die Fassung lokal" "refs/pull/1x2/merge" lokal

# Fall 16: Mit der mitgelieferten projekt.sh macht der Start-Test die
# Schreibprobe, und eine gescheiterte Probe macht ihn rot.
cp "$quelle/projekt.sh" "$arbeit/eigen/scripts/container/projekt.sh"
PROTOKOLL="$arbeit/eigen.protokoll"
: > "$PROTOKOLL"
export PROTOKOLL
code=0
ausgabe=$(ERSATZ_SCHREIBPROBE_SCHEITERT=1 PATH="$arbeit/voll:$PATH" GITHUB_REPOSITORY=DrDanone/wetter sh "$arbeit/eigen/scripts/container/pruefen.sh" 2>&1) || code=$?
protokoll=$(cat "$PROTOKOLL")
if [ "$code" -ne 1 ] || ! printf '%s' "$ausgabe" | grep -q "^Fehler: Der Container kann auf die eingebundene Platte"; then
  fehler "eine gescheiterte Schreibprobe macht den Start-Test rot (Code $code)" "$ausgabe"
elif ! printf '%s' "$protokoll" | grep -q "exec wetter-test /speicher schreibprobe /platten/test"; then
  fehler "der Start-Test ruft die Schreibprobe auf" "$protokoll"
else
  echo "ok: eine gescheiterte Schreibprobe macht den Start-Test rot"
fi

if [ "$fehlschlaege" -ne 0 ]; then
  echo
  echo "$fehlschlaege Test(s) fehlgeschlagen."
  exit 1
fi
echo
echo "Alle Tests bestanden."
