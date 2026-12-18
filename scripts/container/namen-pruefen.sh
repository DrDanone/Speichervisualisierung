#!/bin/sh
# Prüft, ob die Startbeschreibungen zum Repo passen: Ein Projekt hat genau
# einen Kurznamen für Repo, Container und Datenordner (docs/Container.md).
# Steht in den Startbeschreibungen noch der Name eines anderen Projekts oder
# der Vorlage, würden auf dem Server zwei Projekte denselben Container,
# denselben Datenordner und dasselbe Bild verwenden.
#
# Aufruf:
#   sh scripts/container/namen-pruefen.sh <Besitzer>/<Repo> [Ordner]
# Beispiel:
#   sh scripts/container/namen-pruefen.sh DrDanone/wetter
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

if [ $# -lt 1 ] || [ -z "$1" ]; then
  echo "Aufruf: sh scripts/container/namen-pruefen.sh <Besitzer>/<Repo> [Ordner]"
  exit 2
fi

repo=$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')
ordner="${2:-.}"
besitzer="${repo%%/*}"
kurzname="${repo#*/}"

if [ "$besitzer" = "$repo" ] || [ -z "$besitzer" ] || [ -z "$kurzname" ]; then
  echo "Fehler: „$1“ hat nicht die Form <Besitzer>/<Repo>."
  exit 2
fi

bild="ghcr.io/$besitzer/$kurzname"
fehler=0

melden() {
  echo "Fehler: $1"
  fehler=1
}

# Liefert die Werte hinter einem Schlüssel wie „container_name:“, ohne
# Kommentare, Anführungszeichen und Leerzeichen.
werte() {
  grep -v '^[[:space:]]*#' "$2" |
    sed -n "s/^[[:space:]]*-\{0,1\}[[:space:]]*$1:[[:space:]]*//p" |
    sed 's/[[:space:]]\{1,\}#.*$//; s/[[:space:]]*$//; s/^["'"'"']//; s/["'"'"']$//'
}

# Prüft eine Startbeschreibung: Datei, erwarteter Name des Containers.
# Die Werte werden zeilenweise gelesen, weil sie Leerzeichen enthalten können.
pruefen() {
  datei="$ordner/$1"
  erwartet="$2"

  if [ ! -f "$datei" ]; then
    melden "Die Datei $1 fehlt."
    return
  fi

  # Name der Startbeschreibung (oberste Ebene, ohne Einrückung).
  gesamtname=$(grep '^name:' "$datei" | sed 's/^name:[[:space:]]*//; s/[[:space:]]\{1,\}#.*$//; s/[[:space:]]*$//' || true)
  if [ "$gesamtname" != "$erwartet" ]; then
    melden "In $1 steht oben der Name „$gesamtname“, erwartet wird „$erwartet“."
  fi

  # Die Kachel in ZimaOS verweist mit „main“ auf den Dienst; er trägt den Kurznamen.
  haupt=$(werte main "$datei")
  if [ -n "$haupt" ] && [ "$haupt" != "$erwartet" ]; then
    melden "In $1 steht bei main „$haupt“, erwartet wird „$erwartet“."
  fi

  namen=$(werte container_name "$datei")
  if [ -z "$namen" ]; then
    melden "In $1 fehlt die Angabe container_name."
  else
    while IFS= read -r name; do
      if [ "$name" != "$erwartet" ]; then
        melden "In $1 heißt der Container „$name“, erwartet wird „$erwartet“."
      fi
    done <<ENDE
$namen
ENDE
  fi

  bilder=$(werte image "$datei")
  if [ -z "$bilder" ]; then
    melden "In $1 fehlt die Angabe image."
  else
    while IFS= read -r eintrag; do
      case "$eintrag" in
        "$bild":?*) ;;
        *) melden "In $1 steht das Bild „$eintrag“, erwartet wird „$bild:<Version>“." ;;
      esac
    done <<ENDE
$bilder
ENDE
  fi

  # Jeder Ordner unter /DATA/AppData muss der Datenordner dieses Containers sein.
  pfade=$(grep -v '^[[:space:]]*#' "$datei" | grep -o '/DATA/AppData/[^/[:space:]"]*' | sort -u || true)
  if [ -n "$pfade" ]; then
    while IFS= read -r pfad; do
      if [ "$pfad" != "/DATA/AppData/$erwartet" ]; then
        melden "In $1 steht der Ordner „$pfad“, erwartet wird „/DATA/AppData/$erwartet“."
      fi
    done <<ENDE
$pfade
ENDE
  fi
}

pruefen docker-compose.zimaos.yml "$kurzname"
pruefen docker-compose.test.yml "$kurzname-test"
pruefen scripts/server/testfassung/docker-compose.yml "$kurzname-test"

if [ "$fehler" -ne 0 ]; then
  echo
  echo "Die Startbeschreibungen passen nicht zum Repo $1."
  echo "Abhilfe: „Projekt einrichten“ ausführen; dabei trägt Claude den Kurznamen ein (docs/Container.md)."
  exit 1
fi

echo "Die Startbeschreibungen passen zum Repo $1 (Kurzname $kurzname)."
