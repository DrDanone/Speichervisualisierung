#!/bin/sh
# Tests für startbeschreibung.sh, mit erfundenen Plattennamen.
# Aufruf: sh scripts/server/startbeschreibung.test.sh
# Die Hilfsfunktionen ruft „pruefe“ indirekt auf.
# shellcheck disable=SC2317,SC2329,SC1111
set -u

hier=$(dirname "$0")
skript="$hier/startbeschreibung.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fehler=0

pruefe() { # pruefe <Beschreibung> <Befehl …>
    was=$1
    shift
    if "$@"; then
        echo "ok: $was"
    else
        echo "FEHLER: $was"
        fehler=1
    fi
}
enthaelt() { grep -qF -- "$2" "$1"; }
fehlt() { ! grep -qF -- "$2" "$1"; }

zeile() { # zeile <Einhängepunkt> <Dateisystem>
    printf '36 35 8:1 / %s rw,relatime shared:1 - %s /dev/x rw\n' "$1" "$2"
}

{
    zeile / squashfs
    zeile /DATA ext4
    zeile /media ext4
    zeile /media/Alpha exfat
    zeile '/media/Zwei\040Worte' btrfs
    zeile /media/Alpha/unterordner btrfs
    zeile /media/EFI vfat
    zeile /media/netz cifs
    zeile /DATA/.media/Alpha exfat
    zeile /media/Alpha exfat
} >"$tmp/mountinfo"

sh "$skript" <"$tmp/mountinfo" >"$tmp/fertig.yml" 2>/dev/null
pruefe "läuft durch" test $? -eq 0
pruefe "Platte eingebunden" enthaelt "$tmp/fertig.yml" 'source: /media/Alpha'
pruefe "Name mit Leerzeichen in Anführungszeichen" enthaelt "$tmp/fertig.yml" 'source: "/media/Zwei Worte"'
pruefe "Kurzname ohne Leerzeichen" enthaelt "$tmp/fertig.yml" 'target: /platten/zwei-worte'
pruefe "jede Platte nur einmal" test "$(grep -c 'source: /media/Alpha' "$tmp/fertig.yml")" -eq 1
pruefe "kein EFI" fehlt "$tmp/fertig.yml" '/media/EFI'
pruefe "kein Netzlaufwerk" fehlt "$tmp/fertig.yml" '/media/netz'
pruefe "kein Unterordner" fehlt "$tmp/fertig.yml" 'unterordner'
pruefe "Platzhalter ersetzt" fehlt "$tmp/fertig.yml" '/media/Platte'
pruefe "Systemplatte bleibt" enthaelt "$tmp/fertig.yml" 'source: /DATA'
pruefe "Verdeckung bleibt" enthaelt "$tmp/fertig.yml" 'target: /platten/zimaos-hd/.media'
# Jede einzelne Einbindung unter /platten ist schreibgeschützt. Kommentare
# zählen nicht; die Datei hat auch andere schreibgeschützte Einbindungen.
platten_schreibgeschuetzt() {
    awk '
        function auswerten() { if (platte) { n++; if (!ro) schlecht = 1 } platte = 0; ro = 0 }
        /^ *#/ { next }
        /^ *- type:/ { auswerten() }
        /^ *target: \/platten\// { platte = 1 }
        /^ *read_only: true/ { ro = 1 }
        END { auswerten(); exit (schlecht || n == 0) }
    ' "$1"
}
pruefe "alles schreibgeschützt" platten_schreibgeschuetzt "$tmp/fertig.yml"

sh "$skript" --einstellungen server.test <"$tmp/mountinfo" >"$tmp/env" 2>/dev/null
pruefe "PLATTEN" enthaelt "$tmp/env" \
    'PLATTEN=alpha=Alpha=/platten/alpha;zwei-worte=Zwei Worte=/platten/zwei-worte;zimaos-hd=ZimaOS-HD (Systemplatte)=/platten/zimaos-hd'
pruefe "FREIGABEN" enthaelt "$tmp/env" '/platten/alpha=smb://server.test/Alpha;'
pruefe "SERVERPFADE" enthaelt "$tmp/env" '/platten/alpha=/media/Alpha;'

# Zusätzliche Einhängungen innerhalb einer Platte werden gemeldet.
{
    zeile /media/Alpha ext4
    zeile '/media/Zwei\040Worte' ext4
    zeile /media/Alpha/innen ext4
    zeile '/media/Zwei\040Worte/innen' ext4
    zeile /DATA/AppData/innen ext4
    zeile /DATA/.media/Alpha ext4
    zeile /DATA/.docker/overlay2/x/merged overlay
    zeile /media/Alpha2/fremd ext4
} >"$tmp/innen"
sh "$skript" <"$tmp/innen" >/dev/null 2>"$tmp/warnung"
pruefe "Warnung in einer Platte" enthaelt "$tmp/warnung" 'eingehängt: /media/Alpha/innen '
pruefe "Warnung bei Name mit Leerzeichen" enthaelt "$tmp/warnung" 'eingehängt: /media/Zwei Worte/innen '
pruefe "Warnung auf der Systemplatte" enthaelt "$tmp/warnung" 'eingehängt: /DATA/AppData/innen '
pruefe "genau diese drei Warnungen" test "$(grep -c WARNUNG "$tmp/warnung")" -eq 3

# Fehlerfälle: Es darf nie eine halbe Datei entstehen.
bricht_ab() { # bricht_ab <Einhängepunkt …>
    for punkt in "$@"; do zeile "$punkt" ext4; done | sh "$skript" >"$tmp/aus" 2>/dev/null && return 1
    test ! -s "$tmp/aus"
}
pruefe "keine Platte" bricht_ab /DATA
pruefe "zwei gleiche Kurznamen" bricht_ab /media/Neu /media/neu
pruefe "Kurzname der Systemplatte" bricht_ab /media/ZimaOS-HD
# shellcheck disable=SC2016 # Das Dollarzeichen ist Teil des Namens.
pruefe "Dollarzeichen im Namen" bricht_ab '/media/a$b'
pruefe "Semikolon im Namen" bricht_ab '/media/a;b'

printf 'services: {}\n' >"$tmp/ohne-marken.yml"
# shellcheck disable=SC2016 # $1 bis $3 setzt erst die innere Shell ein.
pruefe "Vorlage ohne Marken" sh -c '! sh "$1" "$2" <"$3" >/dev/null 2>&1' sh \
    "$skript" "$tmp/ohne-marken.yml" "$tmp/mountinfo"

exit $fehler
