#!/bin/sh
# Legt die zwei Testplatten für die Testfassung an: Ordner mit lauter
# ausgedachten Dateien, an denen sich das Einlesen und die Anzeige prüfen
# lassen (Karte 2, #4). Läuft einmal auf dem Server:
#   ssh heimserver 'sh /DATA/AppData/speichervisualisierung-test/testplatten.sh /DATA/AppData/speichervisualisierung-test/testplatten'
#
# Es legt nur unterhalb des angegebenen Ordners etwas an und löscht nichts.
# Liegt dort schon etwas, das nicht von diesem Skript stammt, bricht es ab.
# Hat es den Ordner schon angelegt, tut es nichts mehr.
#
# Im Ordner entstehen platte1 und platte2 mit
#   - verschachtelten Ordnern bis Tiefe 8,
#   - Namen mit Leerzeichen, Umlauten und &,
#   - einem Ordner mit 2000 kleinen Dateien und 300 Unterordnern
#     (die Begrenzung auf 300 Einträge in Karte 6, #8),
#   - einigen großen Dateien, zusammen höchstens 2 GB, mit fallocate, damit
#     der Platz wirklich belegt ist,
#   - einer symbolischen Verknüpfung auf einen großen Ordner,
#   - einer harten Verknüpfung (zwei Namen für dieselbe Datei),
#   - einem Ordner ohne Leserecht (chmod 000).
#
# TESTPLATTEN_KLEIN=1 macht die großen Dateien nur 1 MB groß (für die Tests).
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

MARKE=".testplatten"

if [ $# -ne 1 ] || [ -z "$1" ]; then
    echo "Aufruf: sh testplatten.sh <Ordner>"
    exit 2
fi
ORDNER="$1"
case "$ORDNER" in
    /*) ;;
    *)
        echo "FEHLER: „$ORDNER“ ist kein absoluter Pfad (er muss mit / beginnen)."
        exit 2
        ;;
esac
# Den Ordner ohne Umwege schreiben: kein .., kein Schrägstrich am Ende, nicht die Wurzel.
case "$ORDNER" in
    / | */ | *..*)
        echo "FEHLER: „$ORDNER“ ist kein brauchbarer Ordner (kein /, kein .., kein Schrägstrich am Ende)."
        exit 2
        ;;
esac

PARENT="$(dirname "$ORDNER")"
if [ ! -d "$PARENT" ]; then
    echo "FEHLER: Der übergeordnete Ordner $PARENT gibt es nicht. Tippfehler?"
    exit 1
fi

if [ -e "$ORDNER" ] && [ ! -d "$ORDNER" ]; then
    echo "FEHLER: $ORDNER ist kein Ordner."
    exit 1
fi
if [ -d "$ORDNER" ]; then
    if [ -f "$ORDNER/$MARKE" ]; then
        echo "Die Testplatten in $ORDNER sind schon angelegt; nichts zu tun."
        exit 0
    fi
    if [ -n "$(ls -A "$ORDNER")" ]; then
        echo "FEHLER: In $ORDNER liegt schon etwas, das nicht von diesem Skript stammt. Es wird nichts angelegt."
        exit 1
    fi
fi

KLEIN=1
if [ -z "${TESTPLATTEN_KLEIN:-}" ]; then
    KLEIN=0
fi

# groesse <Megabyte>: bei TESTPLATTEN_KLEIN immer 1.
groesse() {
    if [ "$KLEIN" -eq 1 ]; then echo 1; else echo "$1"; fi
}

# gross <Datei> <Megabyte>: legt eine Datei an, deren Platz wirklich belegt ist.
gross() {
    mb="$(groesse "$2")"
    if command -v fallocate > /dev/null 2>&1; then
        fallocate -l "${mb}M" "$1"
    else
        # Ersatz, wo es fallocate nicht gibt (zum Beispiel auf dem Mac).
        dd if=/dev/zero of="$1" bs=1048576 count="$mb" 2> /dev/null
    fi
}

klein() {
    printf 'Testinhalt von %s\n' "$1" > "$1"
}

mkdir -p "$ORDNER"

echo "» Testplatte 1 …"
P1="$ORDNER/platte1"
mkdir -p "$P1/Filme" "$P1/Dokumente"
# 700 + 500 MB
gross "$P1/Filme/film-eins.mkv" 700
gross "$P1/Filme/film-zwei.mkv" 500
# Harte Verknüpfung: zwei Namen, eine Datei (zählt nur einmal).
ln "$P1/Filme/film-eins.mkv" "$P1/Filme/film-eins-zweiter-name.mkv"
# Symbolische Verknüpfung auf einen großen Ordner (zeigt innerhalb der Platte).
ln -s Filme "$P1/Filme-Abkürzung"

# Verschachtelt bis Tiefe 8 (die Platte selbst ist Tiefe 0).
tief="$P1/Projekte"
for ebene in 1 2 3 4 5 6 7 8; do
    tief="$tief/Ebene $ebene"
done
mkdir -p "$tief"
klein "$tief/ganz-unten.txt"
klein "$P1/Projekte/Ebene 1/Ebene 2/zwischendrin.txt"

# Namen mit Leerzeichen, Umlauten und &.
mkdir -p "$P1/Urlaub & Familie 2024" "$P1/Bücher Äpfel Öl" "$P1/Müll & Übrig"
klein "$P1/Urlaub & Familie 2024/Strand & Meer.txt"
klein "$P1/Bücher Äpfel Öl/Über uns.txt"
klein "$P1/Müll & Übrig/Größe ändern.txt"

# Ohne Leserecht: Der Container läuft als derselbe Benutzer wie der
# Besitzer, also kann er den Ordner auch nicht lesen.
mkdir -p "$P1/Gesperrt"
klein "$P1/Gesperrt/versteckt.txt"
chmod 000 "$P1/Gesperrt"

echo "» Testplatte 2 …"
P2="$ORDNER/platte2"
mkdir -p "$P2/Backups" "$P2/Fotos" "$P2/Viele Dateien"
# 600 + 150 MB; zusammen mit Platte 1 höchstens 2 GB (1950 MB).
gross "$P2/Backups/sicherung.img" 600
gross "$P2/Fotos/sammlung.bin" 150

# 2000 kleine Dateien und 300 Unterordner in einem Ordner.
i=1
while [ "$i" -le 2000 ]; do
    klein "$P2/Viele Dateien/datei-$i.txt"
    i=$((i + 1))
done
i=1
while [ "$i" -le 300 ]; do
    mkdir "$P2/Viele Dateien/ordner-$i"
    klein "$P2/Viele Dateien/ordner-$i/inhalt.txt"
    i=$((i + 1))
done

# Die Marke zuletzt: Bricht das Skript vorher ab, fehlt sie, und der nächste
# Aufruf meldet klar, dass schon etwas liegt, statt halbe Daten als fertig zu werten.
: > "$ORDNER/$MARKE"
echo "Fertig: Testplatten in $ORDNER angelegt (platte1, platte2)."
