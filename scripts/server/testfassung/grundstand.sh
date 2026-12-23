#!/bin/sh
# Grundstand der Testfassung (docs/Container.md, Abschnitt 7): legt einen
# erfundenen Verlauf an, damit die Verlaufsgrafik gleich etwas zeigt, und
# startet ein Einlesen der Testplatten. umstellen.sh ruft die Datei mit dem
# Namen des Containers auf. Nur für die Testfassung, nie im echten Betrieb.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

if [ $# -ne 1 ] || [ -z "$1" ]; then
    echo "Aufruf: sh grundstand.sh <Name des Containers>"
    exit 2
fi

# Läuft im Container: Nur dort stehen PLATTEN und der Füllstand der Platten.
# Ein vorhandener Verlauf bleibt unberührt.
docker exec -i "$1" sh -s <<'IM_CONTAINER'
set -eu
ziel=/daten/verlauf.jsonl
[ ! -e "$ziel" ] || exit 0
jetzt=$(date +%s)
# Zeitpunkte in Tagen vor heute, die ältesten zuerst (wöchentlich, dann dichter).
for tage in 364 336 308 280 252 224 196 168 140 112 98 84 70 56 42 35 28 24 20 16 12 9 6 4 2 1; do
    zeit=$(date -u -d "@$((jetzt - tage * 86400))" +%Y-%m-%dT%H:%M:%SZ)
    platten=""
    nummer=0
    alte_ifs=$IFS
    IFS=';'
    for eintrag in $PLATTEN; do
        IFS=$alte_ifs
        name=${eintrag%%=*}
        pfad=${eintrag##*=}
        # shellcheck disable=SC2046
        set -- $(df -Pk "$pfad" | tail -n 1)
        belegt=$(($3 * 1024))
        # Vor einem Jahr 60 %, gestern fast 95 % des heutigen Werts.
        damals=$((belegt / 1000 * (950 - tage * 350 / 364)))
        mb=1000000
        if [ $((nummer % 2)) -eq 0 ]; then
            ordner="\"Filme\":$(((1100 - tage * 2) * mb)),\"Dokumente\":$((tage / 4 * mb))"
        else
            ordner="\"Backups\":$(((600 + tage) * mb)),\"Fotos\":$(((150 - tage / 4) * mb))"
        fi
        platten="$platten${platten:+,}{\"name\":\"$name\",\"gesamt\":$(($2 * 1024)),\"belegt\":$damals,\"frei\":$(($4 * 1024)),\"ordner\":{$ordner}}"
        nummer=$((nummer + 1))
    done
    IFS=$alte_ifs
    printf '{"zeit":"%s","platten":[%s]}\n' "$zeit" "$platten" >> "$ziel.neu"
done
mv "$ziel.neu" "$ziel"
echo "Erfundenen Verlauf für die Testfassung angelegt."
IM_CONTAINER

docker exec "$1" wget -q -O /dev/null --post-data= http://127.0.0.1:8080/api/einlesen
echo "Einlesen der Testplatten gestartet."
