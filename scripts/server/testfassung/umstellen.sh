#!/bin/sh
# Stellt die Testfassung auf eine andere Fassung aus der GitHub-Ablage um und
# setzt ihre Daten zurück (docs/Container.md, Abschnitt 7).
# Liegt auf dem Server im Ordner der Testfassung, neben docker-compose.yml,
# und läuft dort:
#   ssh heimserver 'sh /DATA/AppData/<kurzname>-test/umstellen.sh pr-<Nummer>'
# Erlaubt sind pr-<Nummer> und vX.Y.Z. Name, Bild und Port liest das Skript
# aus docker-compose.yml; es braucht pro Projekt keine Anpassung.
#
# Ablauf: Bild holen, Container anhalten und entfernen (die Daten liegen
# außerhalb), Daten nach daten.vorher legen (ein Stand davor wird gelöscht),
# App in ZimaOS installieren (beim ersten Mal) oder umstellen, warten bis
# gesund und mit genau dem geholten Bild gestartet, dann den Grundstand
# anlegen, wenn das Projekt eine Datei grundstand.sh hat.
# Die .env bleibt unverändert.
set -eu

FASSUNG="${1:-}"
# Erst nur erlaubte Zeichen (grep allein prüft zeilenweise und ließe einen
# Zeilenumbruch durch), dann das Muster.
case "$FASSUNG" in
    "" | *[!a-z0-9.-]*) FASSUNG=ungueltig ;;
esac
if ! printf '%s\n' "$FASSUNG" | grep -Eq '^(pr-[0-9]+|v[0-9]+\.[0-9]+\.[0-9]+)$'; then
    echo "Aufruf: $0 pr-<Nummer> (oder vX.Y.Z)"
    exit 1
fi

ORDNER="${TESTFASSUNG_ORDNER:-$(cd "$(dirname "$0")" && pwd)}"
# Für die Tests (umstellen.test.sh) änderbar.
WARTEN="${TESTFASSUNG_WARTEN:-90}"
# docker auf dem Server braucht einen eigenen Einstellungsordner (docs/Serverzugang.md, Abschnitt 6).
export DOCKER_CONFIG="${DOCKER_CONFIG:-/DATA/AppData/.claude-docker}"
cd "$ORDNER"

# Angaben aus der Startbeschreibung: Name oben, Container, Bild ohne Fassung, Port.
wert() {
    sed -n "s/^[[:space:]]*$1:[[:space:]]*//p" docker-compose.yml | head -n 1 | sed 's/[[:space:]]*#.*$//; s/^["'"'"']//; s/["'"'"']$//'
}
APP="$(sed -n 's/^name:[[:space:]]*//p' docker-compose.yml | head -n 1)"
CONTAINER="$(wert container_name)"
BILD="$(wert image)"
BILD="${BILD%:*}"
PORT="$(wert published)"
if [ -z "$APP" ] || [ -z "$CONTAINER" ] || [ -z "$BILD" ] || [ -z "$PORT" ]; then
    echo "FEHLER: In $ORDNER/docker-compose.yml fehlen name, container_name, image oder published."
    exit 1
fi

echo "» Bild $BILD:$FASSUNG holen …"
docker pull -q "$BILD:$FASSUNG"
# Kennung des geholten Bildes: Die Fassung pr-<Nummer> wird bei jedem neuen
# Stand überschrieben, der Name allein sagt also nicht, welcher Stand läuft.
BILDID="$(docker image inspect -f '{{.Id}}' "$BILD:$FASSUNG")"
if [ -z "$BILDID" ]; then
    echo "FEHLER: Die Kennung des Bildes $BILD:$FASSUNG ist nicht lesbar."
    exit 1
fi

# docker stop wartet, bis der Container steht; „casaos-cli … stop“ arbeitet im
# Hintergrund, und die Daten dürfen erst danach verschoben werden.
BEGINN="$(date -u +%Y-%m-%dT%H:%M:%S)"
echo "» Testfassung anhalten, Daten zurücksetzen …"
docker stop -t 30 "$CONTAINER" > /dev/null 2>&1 || true
if [ "$(docker inspect -f '{{.State.Running}}' "$CONTAINER" 2> /dev/null || true)" = true ]; then
    echo "FEHLER: Die Testfassung lässt sich nicht anhalten; Daten bleiben unverändert."
    exit 1
fi
# Den angehaltenen Container entfernen: Ein alter Container behielte sein altes
# Bild, ein neuer wird mit dem frisch geholten angelegt. Die Daten liegen im
# Ordner daten und bleiben unberührt.
docker rm "$CONTAINER" > /dev/null 2>&1 || true
rm -rf daten.vorher
if [ -d daten ]; then mv daten daten.vorher; fi
mkdir -m 700 daten

echo "» App auf $FASSUNG umstellen …"
sed -E "s#^([[:space:]]*image:[[:space:]]*$BILD):.*#\\1:$FASSUNG#" docker-compose.yml > docker-compose.yml.neu
mv docker-compose.yml.neu docker-compose.yml
# Beim ersten Mal in einem neuen Projekt gibt es die App noch nicht.
if casaos-cli app-management list apps 2> /dev/null | grep -qw -- "$APP"; then
    casaos-cli app-management apply "$APP" -f "$ORDNER/docker-compose.yml"
else
    echo "  (App ist noch nicht in ZimaOS: wird installiert)"
    casaos-cli app-management install -f "$ORDNER/docker-compose.yml"
fi

# ZimaOS stellt im Hintergrund um. Weiter geht es erst, wenn der Container mit
# dem geholten Bild (gleiche Kennung) nach Beginn des Umstellens gestartet und
# gesund ist.
echo "» Warten, bis die neue Testfassung läuft und gesund ist …"
i=0
while :; do
    zustand="$(docker inspect -f '{{.Config.Image}} {{.Image}} {{.State.StartedAt}} {{if .State.Health}}{{.State.Health.Status}}{{end}}' "$CONTAINER" 2> /dev/null || true)"
    bild="${zustand%% *}"
    rest="${zustand#* }"
    bildid="${rest%% *}"
    rest="${rest#* }"
    gestartet="${rest%% *}"
    gesund="${rest##* }"
    if [ "$bild" = "$BILD:$FASSUNG" ] && [ "$bildid" = "$BILDID" ] && expr "$gestartet" \> "$BEGINN" > /dev/null && [ "$gesund" = healthy ]; then
        break
    fi
    i=$((i + 1))
    # Bleibt das Bild gleich, startet ZimaOS den angehaltenen Container nicht
    # immer von selbst: dann einmal ausdrücklich starten.
    if [ "$i" -eq 10 ] && [ "$(docker inspect -f '{{.State.Running}}' "$CONTAINER" 2> /dev/null || true)" != true ]; then
        casaos-cli app-management start "$APP" > /dev/null 2>&1 || true
    fi
    if [ "$i" -gt "$WARTEN" ]; then
        echo "FEHLER: Die Testfassung ist nach $((WARTEN * 2)) Sekunden nicht gesund ($zustand)."
        if [ -n "$bildid" ] && [ "$bildid" != "$BILDID" ]; then
            echo "Der Container läuft noch mit einem anderen Stand des Bildes als dem eben geholten. Nichts abnehmen, bevor das geklärt ist."
        fi
        docker logs --tail 30 "$CONTAINER" 2>&1 || true
        exit 1
    fi
    sleep 2
done
echo "  Bild: $bild"

# Projektbaustein: Beispieldaten oder Konto anlegen (docs/Container.md, Abschnitt 7).
if [ -f "$ORDNER/grundstand.sh" ]; then
    echo "» Grundstand anlegen …"
    if ! ausgabe="$(sh "$ORDNER/grundstand.sh" "$CONTAINER" 2>&1)"; then
        printf '%s\n' "$ausgabe" | sed 's/^/  /'
        echo "FEHLER: grundstand.sh ist gescheitert; die Testfassung läuft, aber ohne Grundstand."
        exit 1
    fi
    printf '%s\n' "$ausgabe" | sed 's/^/  /'
fi
echo "Fertig: http://192.168.178.47:$PORT zeigt jetzt $FASSUNG."
