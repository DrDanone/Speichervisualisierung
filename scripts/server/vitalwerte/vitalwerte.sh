#!/bin/sh
# Liest die Messwerte aller Platten mit smartctl und legt je Platte eine Datei
# <gerät>.json ab, die die App nur liest. Läuft auf dem Server als
# Administrator, alle 30 Minuten (einrichten.sh). Es liest die Platten nur;
# geschrieben wird ausschließlich in den Zielordner.
#   sh vitalwerte.sh [Zielordner]
set -eu

ZIEL="${1:-/var/lib/speicher-vitalwerte}"
# Für die Tests (vitalwerte.test.sh) änderbar.
SYS_BLOCK="${VITAL_SYS_BLOCK:-/sys/block}"
SMARTCTL="${VITAL_SMARTCTL:-smartctl}"
ZEITGRENZE="${VITAL_ZEITGRENZE:-30}"

# Als Administrator nie in einen untergeschobenen Verweis schreiben.
if [ -L "$ZIEL" ]; then
    echo "FEHLER: $ZIEL ist ein Verweis; es wird nichts geschrieben." >&2
    exit 1
fi
mkdir -p "$ZIEL"
chmod 755 "$ZIEL"

# Liest ein Gerät; weitere Angaben (zum Beispiel -d sat) gehen an smartctl.
# -n standby: Eine ruhende Platte wird nicht geweckt. Ohne -i kommen keine
# Kennungen der Platte (Seriennummer und Ähnliches) in die Ausgabe. timeout:
# Eine Platte, die nicht antwortet, hält die Messung der anderen nicht auf.
lesen() {
    geraet="$1"
    shift
    timeout -k 5 "$ZEITGRENZE" "$SMARTCTL" -j -n standby -H -A "$@" "/dev/$geraet" 2> /dev/null || true
}

hat_werte() {
    printf '%s' "$1" | grep -Eq '"(temperature|smart_status)"'
}

ruht() {
    printf '%s' "$1" | grep -Eq 'Device is in (SLEEP|STANDBY)'
}

# Legt den Inhalt in einem Schritt ab, damit die App nie halbe Dateien sieht.
ablegen() {
    neu=$(mktemp "$ZIEL/.neu.XXXXXX")
    printf '%s\n' "$2" > "$neu"
    chmod 644 "$neu"
    mv -f "$neu" "$ZIEL/$1.json"
}

vorhanden=" "
for pfad in "$SYS_BLOCK"/*; do
    name=${pfad##*/}
    case "$name" in
        sd[a-z] | sd[a-z][a-z] | nvme[0-9]n[0-9] | nvme[0-9][0-9]n[0-9]) ;;
        *) continue ;;
    esac
    vorhanden="$vorhanden$name "

    # Nur die automatische Erkennung und der übliche Weg durch USB-Gehäuse
    # (sat). Herstellereigene Befehle werden nie auf Verdacht ausprobiert.
    ausgabe=$(lesen "$name")
    case "$name" in
        sd*)
            if ! hat_werte "$ausgabe" && ! ruht "$ausgabe"; then
                ausgabe=$(lesen "$name" -d sat)
            fi
            ;;
    esac

    if hat_werte "$ausgabe"; then
        ablegen "$name" "$ausgabe"
    elif ! ruht "$ausgabe" && [ -e "$ZIEL/$name.json" ]; then
        # Hat früher geantwortet und jetzt nicht mehr: Alte Werte dürfen nicht
        # als „gesund“ stehen bleiben.
        ablegen "$name" '{"messung_gescheitert": true}'
    fi
    # Eine ruhende Platte behält ihre letzte Messung.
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
