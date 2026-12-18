#!/bin/sh
# Probe für den Serverzugang (Karte #3): startet einen winzigen Container,
# wartet auf ihn, liest sein Protokoll und entfernt ihn wieder. Gelingt das,
# kann Claude auf dem Server Container starten, beobachten und entfernen.
#
# Aufruf vom Mac aus (Claude Code), mit dem Zugang von Claude:
#   ssh heimserver 'sh -s' < scripts/server/probe-container.sh
#
# Der Container läuft ohne Administratorrechte, ohne Netz und ohne
# Schreibrechte auf sein Dateisystem. Er hinterlässt nichts: Das Bild wird
# nur entfernt, wenn es die Probe selbst geholt hat.
set -eu

NAME="claude-probe"
BILD="alpine:3.22"

if ! command -v docker >/dev/null 2>&1; then
  echo "Fehler: Auf dem Server fehlt docker."
  exit 1
fi
if ! docker info >/dev/null 2>&1; then
  echo "Fehler: Docker antwortet nicht. Vermutlich fehlt dem Benutzer die Gruppe docker (siehe docs/Serverzugang.md)."
  exit 1
fi
if docker ps -a --format '{{.Names}}' | grep -qx "$NAME"; then
  echo "Fehler: Ein Container namens $NAME ist schon da. Erst klären, wo er herkommt."
  exit 1
fi

bild_war_da="nein"
if docker image inspect "$BILD" >/dev/null 2>&1; then
  bild_war_da="ja"
fi

# Bei einem Abbruch bleibt kein Container zurück.
aufraeumen() { docker rm -f "$NAME" >/dev/null 2>&1 || true; }
trap aufraeumen EXIT

echo "1. Container $NAME starten (Bild $BILD)"
docker run -d --name "$NAME" --user 65534:65534 --read-only --network none "$BILD" \
  sh -c 'echo "Probe läuft im Container $(hostname) als Benutzer $(id -u)"; sleep 3' >/dev/null

echo "2. Warten, bis er fertig ist"
ergebnis=$(docker wait "$NAME")
if [ "$ergebnis" != "0" ]; then
  echo "Fehler: Der Container hat mit Code $ergebnis geendet."
  docker logs "$NAME" 2>&1 || true
  exit 1
fi

echo "3. Protokoll lesen"
docker logs "$NAME" 2>&1 | sed 's/^/   /'

echo "4. Container entfernen"
docker rm "$NAME" >/dev/null
trap - EXIT

echo "5. Bild aufräumen"
if [ "$bild_war_da" = "ja" ]; then
  echo "   Das Bild war schon vorher da und bleibt."
elif docker rmi "$BILD" >/dev/null 2>&1; then
  echo "   Das Bild ist wieder entfernt."
else
  echo "   Das Bild bleibt, es wird noch gebraucht."
fi

echo "Probe erfolgreich: starten, Protokoll lesen, entfernen funktioniert."
