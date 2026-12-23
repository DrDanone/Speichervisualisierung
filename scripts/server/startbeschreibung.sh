#!/bin/sh
# Füllt die Startbeschreibung mit den Festplatten, die am Server eingehängt sind.
# Im Repo stehen nur Platzhalter, weil es öffentlich ist. Das Skript ändert
# nichts am Server; es liest nur die Liste der Einhängungen von der Eingabe
# und schreibt das Ergebnis auf die Ausgabe (docs/Container.md, Abschnitt 13).
#
# Die fertige Startbeschreibung (auf dem Mac, im Ordner des Repos):
#   ssh heimserver cat /proc/self/mountinfo |
#     sh scripts/server/startbeschreibung.sh > <Ablage außerhalb des Repos>
# Die passenden Zeilen für die Einstellungsdatei .env:
#   … | sh scripts/server/startbeschreibung.sh --einstellungen <server-adresse>
#
# Als Platte zählt jede Einhängung direkt unter /media, außer der
# EFI-Startpartition und Netzlaufwerken. Die Systemplatte (/DATA) steht fest
# in der Vorlage.
# shellcheck disable=SC1111 # Deutsche Anführungszeichen in den Meldungen.
set -eu
export LC_ALL=C

vorlage="$(dirname "$0")/../../docker-compose.zimaos.yml"
server=""
if [ "${1:-}" = "--einstellungen" ]; then
    server="${2:?Nach --einstellungen fehlt die Serveradresse}"
    shift 2
fi
vorlage="${1:-$vorlage}"

fehler() {
    echo "Abbruch: $*" >&2
    exit 1
}

liste=$(cat)
# Feld 5 ist der Einhängepunkt; die Art des Dateisystems steht nach dem „-“.
namen=$(printf '%s\n' "$liste" | awk '
    $5 ~ /^\/media\/[^\/]+$/ {
        art = ""
        for (i = 7; i < NF; i++) if ($i == "-") { art = $(i + 1); break }
        if (art ~ /^(cifs|smb3|nfs|nfs4|fuse\.sshfs|fuse\.rclone)$/) next
        name = substr($5, 8)
        if (toupper(name) == "EFI") next
        if (!(name in gesehen)) { gesehen[name] = 1; print name }
    }
')
[ -n "$namen" ] || fehler "keine eingehängte Platte unter /media gefunden."

# ZimaOS schützt nur die oberste Ebene. Was in einer Platte zusätzlich
# eingehängt ist, wäre im Container beschreibbar; das wird gemeldet. Unter
# /DATA sind .media und .docker in der Vorlage verdeckt.
printf '%s\n' "$liste" | NAMEN="$namen" awk '
    BEGIN { n = split(ENVIRON["NAMEN"], zeilen, "\n") }
    {
        punkt = $5
        warnen = punkt ~ /^\/DATA\/./ && punkt !~ /^\/DATA\/\.(media|docker)(\/|$)/
        for (i = 1; i <= n; i++) {
            # ENVIRON lässt \040 stehen, so wie mountinfo es schreibt.
            if (index(punkt, "/media/" zeilen[i] "/") == 1) warnen = 1
        }
        if (warnen) {
            gsub(/\\040/, " ", punkt)
            print "WARNUNG: In einer Platte ist zusätzlich etwas eingehängt: " punkt \
                " (im Container wäre es beschreibbar, bitte vor dem Installieren klären)."
        }
    }
' >&2

block=""
platten=""
freigaben=""
pfade=""
kurznamen=" alle zimaos-hd "
while IFS= read -r roh; do
    # mountinfo schreibt ein Leerzeichen als \040.
    name=$(printf '%s\n' "$roh" | sed 's/\\040/ /g')
    case $name in
        *[\\\"\'\$=\;\#]*) fehler "der Plattenname „$name“ enthält ein Zeichen, das hier nicht geht. Bitte die Platte umbenennen." ;;
    esac
    # shellcheck disable=SC2018,SC2019 # Bewusst nur a bis z.
    kurz=$(printf '%s' "$name" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9_-' '-' | sed 's/^[_-]*//')
    [ -n "$kurz" ] || fehler "aus dem Plattennamen „$name“ lässt sich kein Kurzname bilden."
    case $kurznamen in
        *" $kurz "*) fehler "der Kurzname „$kurz“ (Platte „$name“) ist schon vergeben. Bitte die Platte umbenennen." ;;
    esac
    kurznamen="$kurznamen$kurz "

    quelle="/media/$name"
    case $name in
        *[!A-Za-z0-9._-]*) quelle="\"$quelle\"" ;;
    esac
    block="$block      # $name
      - type: bind
        source: $quelle
        target: /platten/$kurz
        read_only: true
        bind:
          create_host_path: false
"
    platten="$platten$kurz=$name=/platten/$kurz;"
    freigaben="$freigaben/platten/$kurz=smb://$server/$name;"
    pfade="$pfade/platten/$kurz=/media/$name;"
    echo "Gefunden: $name" >&2
done <<LISTE
$namen
LISTE

if [ -n "$server" ]; then
    printf 'PLATTEN=%szimaos-hd=ZimaOS-HD (Systemplatte)=/platten/zimaos-hd\n' "$platten"
    printf 'FREIGABEN=%s/platten/zimaos-hd=smb://%s/ZimaOS-HD\n' "$freigaben" "$server"
    printf 'SERVERPFADE=%s/platten/zimaos-hd=/DATA\n' "$pfade"
    exit 0
fi

[ -r "$vorlage" ] || fehler "die Vorlage „$vorlage“ lässt sich nicht lesen."
for marke in '# >>> Platten' '# <<< Platten'; do
    grep -q "$marke" "$vorlage" || fehler "in der Vorlage fehlt die Marke „$marke“."
done
BLOCK="$block" awk '
    /# <<< Platten/ { innen = 0 }
    !innen { print }
    /# >>> Platten/ { printf "%s", ENVIRON["BLOCK"]; innen = 1 }
' "$vorlage"
