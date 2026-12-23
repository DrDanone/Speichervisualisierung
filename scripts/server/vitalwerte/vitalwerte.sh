#!/bin/sh
# Liest die Messwerte aller Platten mit smartctl und legt je Platte eine Datei
# <gerät>.json ab, die die App nur liest. Läuft auf dem Server als
# Administrator, alle fünf Minuten (einrichten.sh). Es liest die Platten nur;
# geschrieben wird ausschließlich in den Zielordner.
#   sh vitalwerte.sh [Zielordner]
set -eu

ZIEL="${1:-/var/lib/speicher-vitalwerte}"
# Für die Tests (vitalwerte.test.sh) änderbar.
SYS_BLOCK="${VITAL_SYS_BLOCK:-/sys/block}"
SMARTCTL="${VITAL_SMARTCTL:-smartctl}"

# Als Administrator nie in einen untergeschobenen Verweis schreiben.
if [ -L "$ZIEL" ]; then
    echo "FEHLER: $ZIEL ist ein Verweis; es wird nichts geschrieben." >&2
    exit 1
fi
mkdir -p "$ZIEL"
chmod 755 "$ZIEL"

# Liest ein Gerät; weitere Angaben (zum Beispiel -d sat) gehen an smartctl.
# -n standby: Eine ruhende Platte wird nicht geweckt.
lesen() {
    geraet="$1"
    shift
    "$SMARTCTL" -j -n standby -i -H -A "$@" "/dev/$geraet" 2> /dev/null || true
}

hat_werte() {
    printf '%s' "$1" | grep -Eq '"(temperature|smart_status)"'
}

vorhanden=" "
for pfad in "$SYS_BLOCK"/*; do
    name=${pfad##*/}
    case "$name" in
        sd[a-z] | sd[a-z][a-z] | nvme[0-9]n[0-9] | nvme[0-9][0-9]n[0-9]) ;;
        *) continue ;;
    esac
    vorhanden="$vorhanden$name "

    # Manche USB-Gehäuse brauchen die Angabe, wie man durch sie hindurchfragt.
    case "$name" in
        nvme*) arten="auto" ;;
        *) arten="auto sat sntrealtek sntasmedia sntjmicron" ;;
    esac
    ausgabe=""
    for art in $arten; do
        if [ "$art" = auto ]; then
            ausgabe=$(lesen "$name")
        else
            ausgabe=$(lesen "$name" -d "$art")
        fi
        if hat_werte "$ausgabe" || printf '%s' "$ausgabe" | grep -q 'STANDBY'; then
            break
        fi
    done
    # Ruht die Platte oder gibt sie nichts her, bleibt die letzte Messung.
    hat_werte "$ausgabe" || continue

    neu=$(mktemp "$ZIEL/.neu.XXXXXX")
    # Die Seriennummer braucht niemand.
    printf '%s\n' "$ausgabe" | sed 's/\("serial_number": *\)"[^"]*"/\1""/' > "$neu"
    chmod 644 "$neu"
    mv -f "$neu" "$ZIEL/$name.json"
done

# Messungen abgezogener Platten entfernen.
for datei in "$ZIEL"/*.json; do
    [ -e "$datei" ] || continue
    name=${datei##*/}
    case "$vorhanden" in
        *" ${name%.json} "*) ;;
        *) rm -f "${datei:?}" ;;
    esac
done
