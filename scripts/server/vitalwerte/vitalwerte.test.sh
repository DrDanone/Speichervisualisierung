#!/bin/sh
# Tests für vitalwerte.sh und einrichten.sh. Laufen in einem Wegwerf-Ordner mit
# nachgestelltem smartctl und systemctl, ohne Server und ohne Rechte:
#   sh scripts/server/vitalwerte/vitalwerte.test.sh
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
arbeit=$(mktemp -d)
trap 'rm -rf "${arbeit:?}"' EXIT

fehlschlaege=0
pruefe() {
    meldung=$1
    shift
    if "$@"; then
        echo "ok: $meldung"
    else
        echo "FEHLER: $meldung"
        fehlschlaege=$((fehlschlaege + 1))
    fi
}
# Gelingt, wenn das Muster in der Datei nicht vorkommt.
ohne() { ! grep -Eq -- "$1" "$2"; }

mkdir -p "$arbeit/block/sda" "$arbeit/block/sdb" "$arbeit/block/sdc" "$arbeit/block/sdd" "$arbeit/block/sde" "$arbeit/block/sdf" \
    "$arbeit/block/nvme0n1" \
    "$arbeit/block/loop0" "$arbeit/block/nbd0" "$arbeit/werte"

# sda antwortet sofort, sdb erst mit „-d sat“, sdc ruht, sdd antwortet nicht
# mehr, sde antwortet nie, sdf hängt.
cat > "$arbeit/smartctl" <<'FAKE'
#!/bin/sh
echo "$*" >> "$AUFRUFE"
case "$*" in
    */dev/sdc) echo '{"smartctl": {"messages": [{"string": "Device is in STANDBY mode, exit(2)"}]}}'; exit 2 ;;
    *"-d sat"*/dev/sdb) echo '{"temperature": {"current": 30}}' ;;
    */dev/sdb | */dev/sdd | */dev/sde) echo '{"smartctl": {"exit_status": 2}}'; exit 2 ;;
    */dev/sdf) exec sleep 20 ;;
    *) printf '{\n  "smart_status": {"passed": true}\n}\n' ;;
esac
FAKE
cat > "$arbeit/systemctl" <<'FAKE'
#!/bin/sh
echo "$*" >> "$AUFRUFE"
FAKE
chmod +x "$arbeit/smartctl" "$arbeit/systemctl"
export AUFRUFE="$arbeit/aufrufe" VITAL_SYS_BLOCK="$arbeit/block" VITAL_SMARTCTL="$arbeit/smartctl"

echo '{"alt": 1}' > "$arbeit/werte/sdc.json"
echo '{"alt": 1}' > "$arbeit/werte/sdd.json"
echo '{"alt": 1}' > "$arbeit/werte/sdf.json"
echo '{"alt": 1}' > "$arbeit/werte/sdz.json"
export VITAL_ZEITGRENZE=1
sh "$quelle/vitalwerte.sh" "$arbeit/werte"

pruefe "Messwerte für sda" grep -q '"passed": true' "$arbeit/werte/sda.json"
pruefe "keine Kennungen abgefragt" ohne ' -i ' "$AUFRUFE"
pruefe "keine herstellereigenen Befehle" ohne 'snt' "$AUFRUFE"
pruefe "Platte ohne Antwort verliert die alten Werte" grep -q messung_gescheitert "$arbeit/werte/sdd.json"
pruefe "hängende Platte wird abgebrochen und vermerkt" grep -q messung_gescheitert "$arbeit/werte/sdf.json"
pruefe "Gerät, das nie antwortet, bekommt keine Datei" test ! -e "$arbeit/werte/sde.json"
pruefe "sdb mit -d sat" grep -q '"current": 30' "$arbeit/werte/sdb.json"
pruefe "NVMe" test -f "$arbeit/werte/nvme0n1.json"
pruefe "ruhende Platte behält die letzte Messung" grep -q '"alt"' "$arbeit/werte/sdc.json"
pruefe "ruhende Platte wird nicht weiter befragt" test "$(grep -c '/dev/sdc' "$AUFRUFE")" -eq 1
pruefe "abgezogene Platte wird entfernt" test ! -e "$arbeit/werte/sdz.json"
pruefe "immer ohne Wecken" test "$(grep -c -- '-n standby' "$AUFRUFE")" -eq "$(grep -c . "$AUFRUFE")"
pruefe "virtuelle Geräte ausgelassen" ohne 'loop0|nbd0' "$AUFRUFE"
pruefe "keine halben Dateien" test -z "$(find "$arbeit/werte" -name '.neu.*')"

ln -s "$arbeit/werte" "$arbeit/verweis"
verweis_abgelehnt() { ! sh "$quelle/vitalwerte.sh" "$arbeit/verweis" 2> /dev/null; }
pruefe "Verweis als Ziel wird abgelehnt" verweis_abgelehnt

export VITAL_WURZEL="$arbeit/wurzel" VITAL_SYSTEMCTL="$arbeit/systemctl"
sh "$quelle/einrichten.sh" > /dev/null
pruefe "Skript nur für den Administrator änderbar" test "$(stat -c %a "$arbeit/wurzel/etc/speicher-vitalwerte/vitalwerte.sh")" = 700
pruefe "Zeitplan eingeschaltet" grep -q 'enable --now speicher-vitalwerte.timer' "$AUFRUFE"
pruefe "Dienst ohne Netz" grep -q '^PrivateNetwork=yes' "$arbeit/wurzel/etc/systemd/system/speicher-vitalwerte.service"
touch "$arbeit/wurzel/var/lib/speicher-vitalwerte/.neu.rest"
sh "$quelle/einrichten.sh" entfernen > /dev/null
pruefe "Entfernen stoppt die laufende Messung" grep -q 'stop speicher-vitalwerte.service' "$AUFRUFE"
pruefe "Entfernen räumt Reste weg" test ! -e "$arbeit/wurzel/var/lib/speicher-vitalwerte/.neu.rest"
pruefe "Entfernen nimmt das Skript weg" test ! -e "$arbeit/wurzel/etc/speicher-vitalwerte"
pruefe "Entfernen nimmt den Zeitplan weg" test ! -e "$arbeit/wurzel/etc/systemd/system/speicher-vitalwerte.timer"

[ "$fehlschlaege" -eq 0 ]
