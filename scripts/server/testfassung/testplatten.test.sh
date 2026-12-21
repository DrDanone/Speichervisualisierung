#!/bin/sh
# Tests für testplatten.sh. Laufen in einem Wegwerf-Ordner mit kleinen
# Dateien (TESTPLATTEN_KLEIN=1), ohne Server:
#   sh scripts/server/testfassung/testplatten.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
arbeit=$(mktemp -d)
aufraeumen() {
    chmod -R u+rwx "$arbeit" 2> /dev/null || true
    rm -rf "$arbeit"
}
trap aufraeumen EXIT

fehlschlaege=0
fehler() {
    echo "FEHLER: $1"
    echo "$2" | sed 's/^/   /'
    fehlschlaege=$((fehlschlaege + 1))
}
ok() { echo "ok: $1"; }

export TESTPLATTEN_KLEIN=1
ziel="$arbeit/testplatten"
code=0
ausgabe=$(sh "$quelle/testplatten.sh" "$ziel" 2>&1) || code=$?

# Fall 1: Anlegen klappt.
if [ "$code" -ne 0 ]; then
    fehler "das Anlegen endet mit 0 (Code $code)" "$ausgabe"
else
    ok "das Anlegen endet mit 0"
fi

# Fall 2: Inhalt.
tiefste=$(find "$ziel/platte1/Projekte" -name ganz-unten.txt | head -n 1)
tiefe=$(printf '%s' "${tiefste#"$ziel/platte1/"}" | tr -cd '/' | wc -c | tr -d ' ')
# Projekte/Ebene 1/…/Ebene 8/ganz-unten.txt: Projekte + 8 Ebenen = 9 Schrägstriche.
if [ -z "$tiefste" ] || [ "$tiefe" -ne 9 ]; then
    fehler "Ordner bis Tiefe 8 (gefunden: ${tiefste:-nichts}, Schrägstriche $tiefe)" ""
else
    ok "Ordner bis Tiefe 8"
fi

if [ ! -f "$ziel/platte1/Urlaub & Familie 2024/Strand & Meer.txt" ] ||
    [ ! -f "$ziel/platte1/Bücher Äpfel Öl/Über uns.txt" ]; then
    fehler "Namen mit Leerzeichen, Umlauten und &" ""
else
    ok "Namen mit Leerzeichen, Umlauten und &"
fi

dateien=$(find "$ziel/platte2/Viele Dateien" -maxdepth 1 -type f | wc -l | tr -d ' ')
ordner=$(find "$ziel/platte2/Viele Dateien" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')
if [ "$dateien" -ne 2000 ] || [ "$ordner" -ne 300 ]; then
    fehler "2000 Dateien und 300 Unterordner (gefunden: $dateien und $ordner)" ""
else
    ok "2000 Dateien und 300 Unterordner"
fi

if [ ! -f "$ziel/platte1/Filme/film-eins.mkv" ] || [ ! -f "$ziel/platte2/Backups/sicherung.img" ]; then
    fehler "große Dateien sind da" ""
else
    ok "große Dateien sind da"
fi

if [ ! -L "$ziel/platte1/Filme-Abkürzung" ] || [ "$(readlink "$ziel/platte1/Filme-Abkürzung")" != "Filme" ]; then
    fehler "symbolische Verknüpfung auf den Ordner Filme" ""
else
    ok "symbolische Verknüpfung auf den Ordner Filme"
fi

if [ -z "$(find "$ziel/platte1/Filme/film-eins.mkv" -samefile "$ziel/platte1/Filme/film-eins-zweiter-name.mkv")" ]; then
    fehler "harte Verknüpfung (gleiche Datei unter zwei Namen)" ""
else
    ok "harte Verknüpfung (gleiche Datei unter zwei Namen)"
fi

if [ -z "$(find "$ziel/platte1" -maxdepth 1 -name Gesperrt -type d -perm 0)" ]; then
    fehler "Ordner ohne Leserecht" ""
else
    ok "Ordner ohne Leserecht"
fi

# Fall 3: ein zweiter Lauf tut nichts.
vorher=$(find "$ziel" 2> /dev/null | wc -l | tr -d ' ')
code=0
ausgabe=$(sh "$quelle/testplatten.sh" "$ziel" 2>&1) || code=$?
nachher=$(find "$ziel" 2> /dev/null | wc -l | tr -d ' ')
if [ "$code" -ne 0 ] || [ "$vorher" != "$nachher" ] || ! printf '%s' "$ausgabe" | grep -q "schon angelegt"; then
    fehler "ein zweiter Lauf tut nichts (Code $code)" "$ausgabe"
else
    ok "ein zweiter Lauf tut nichts"
fi

# Fall 4: Fremde Inhalte führen zum Abbruch, ohne etwas anzulegen.
fremd="$arbeit/fremd"
mkdir "$fremd"
echo "wichtig" > "$fremd/meine-datei.txt"
code=0
ausgabe=$(sh "$quelle/testplatten.sh" "$fremd" 2>&1) || code=$?
if [ "$code" -ne 1 ] || [ "$(ls -A "$fremd")" != "meine-datei.txt" ]; then
    fehler "fremde Inhalte führen zum Abbruch (Code $code)" "$ausgabe"
else
    ok "fremde Inhalte führen zum Abbruch, ohne etwas anzulegen"
fi

# Fall 4b: Bricht das Anlegen mittendrin ab, gilt der Ordner danach nicht als fertig.
abbruch="$arbeit/abbruch"
falsch="$arbeit/falsch-bin"
mkdir "$falsch"
printf '#!/bin/sh\nexit 1\n' > "$falsch/fallocate"
chmod +x "$falsch/fallocate"
code=0
PATH="$falsch:$PATH" sh "$quelle/testplatten.sh" "$abbruch" > /dev/null 2>&1 || code=$?
if [ "$code" -eq 0 ] || [ -f "$abbruch/.testplatten" ]; then
    fehler "Abbruch mittendrin setzt keine Marke (Code $code)" ""
else
    ok "Abbruch mittendrin setzt keine Marke"
fi
code=0
ausgabe=$(sh "$quelle/testplatten.sh" "$abbruch" 2>&1) || code=$?
if [ "$code" -ne 1 ] || printf '%s' "$ausgabe" | grep -q "nichts zu tun"; then
    fehler "nach einem Abbruch kein „nichts zu tun“ (Code $code)" "$ausgabe"
else
    ok "nach einem Abbruch kein „nichts zu tun“"
fi

# Fall 5: Ein leerer, vorhandener Ordner ist erlaubt.
leer="$arbeit/leer"
mkdir "$leer"
code=0
ausgabe=$(sh "$quelle/testplatten.sh" "$leer" 2>&1) || code=$?
if [ "$code" -ne 0 ] || [ ! -d "$leer/platte2" ]; then
    fehler "ein leerer Ordner ist erlaubt (Code $code)" "$ausgabe"
else
    ok "ein leerer Ordner ist erlaubt"
fi

# Fall 6: Ungeeignete Angaben werden abgelehnt, ohne etwas anzulegen.
for angabe in "relativ/pfad" "/" "$arbeit/mit/../umweg" "$arbeit/ende/" "$arbeit/gibt-es-nicht/unterordner"; do
    code=0
    ausgabe=$(sh "$quelle/testplatten.sh" "$angabe" 2>&1) || code=$?
    if [ "$code" -eq 0 ]; then
        fehler "„$angabe“ wird abgelehnt" "$ausgabe"
    else
        ok "„$angabe“ wird abgelehnt"
    fi
done
if [ -e "$arbeit/gibt-es-nicht" ] || [ -e "$arbeit/mit" ] || [ -e "$arbeit/ende" ]; then
    fehler "abgelehnte Angaben legen nichts an" ""
fi

code=0
ausgabe=$(sh "$quelle/testplatten.sh" 2>&1) || code=$?
if [ "$code" -ne 2 ]; then
    fehler "ohne Angabe endet das Skript mit 2 (Code $code)" "$ausgabe"
else
    ok "ohne Angabe endet das Skript mit 2"
fi

if [ "$fehlschlaege" -ne 0 ]; then
    echo
    echo "$fehlschlaege Test(s) fehlgeschlagen."
    exit 1
fi
echo
echo "Alle Tests bestanden."
