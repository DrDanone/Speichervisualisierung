#!/bin/sh
# Grundstand der Testfassung (docs/Container.md, Abschnitt 7): startet nach dem
# Umstellen gleich ein Einlesen der Testplatten, damit beim Testen schon Daten
# da sind. umstellen.sh ruft die Datei mit dem Namen des Containers auf.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

if [ $# -ne 1 ] || [ -z "$1" ]; then
    echo "Aufruf: sh grundstand.sh <Name des Containers>"
    exit 2
fi
docker exec "$1" wget -q -O /dev/null --post-data= http://127.0.0.1:8080/api/einlesen
echo "Einlesen der Testplatten gestartet."
