#!/bin/sh
# Nennt die neueste freigegebene Version des Repos, für die wöchentliche
# Sicherheitsprüfung (.github/workflows/sicherheit.yml, docs/Container.md,
# Abschnitt 11).
#
#   sh scripts/container/neueste-version.sh <besitzer/repo>
#
# Ergebnis:
#   - Es gibt eine Version: Sie steht in der Ausgabe (zum Beispiel v0.1.0),
#     Code 0.
#   - GitHub meldet „nicht gefunden“ (HTTP 404): Es gibt noch keine Version.
#     Die Ausgabe bleibt leer, Code 0; es gibt nichts zu prüfen.
#   - Jeder andere Fehler (Netzstörung, Überlastung, fehlende Rechte) oder
#     eine leere Antwort: Fehlermeldung, Code 1. Ein fehlendes Ergebnis
#     zählt als Fehler, nie als „nichts zu prüfen“.
# Braucht das Werkzeug gh mit einem Zugang in GH_TOKEN.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

repo="${1:?Bitte das Repo angeben, zum Beispiel DrDanone/wetter}"
fehlerdatei=$(mktemp)
trap 'rm -f "$fehlerdatei"' EXIT

# Meldung für GitHub: Zeilenumbrüche und Prozentzeichen umschreiben, damit
# fremder Text keine eigenen Befehle an GitHub absetzen kann.
umschreiben() {
  sed -e 's/%/%25/g' -e 's/\r/%0D/g' | awk 'NR > 1 { printf "%%0A" } { printf "%s", $0 }'
}

if ! version=$(gh api "repos/$repo/releases/latest" --jq .tag_name 2>"$fehlerdatei"); then
  if grep -q "HTTP 404" "$fehlerdatei"; then
    echo "::notice title=Noch keine Version::Es gibt noch keine freigegebene Version; es gibt nichts zu prüfen." >&2
    exit 0
  fi
  echo "::error title=Neueste Version nicht abrufbar::Die neueste Version ließ sich bei GitHub nicht abfragen, deshalb wurde nichts geprüft. Antwort: $(umschreiben < "$fehlerdatei")" >&2
  exit 1
fi

if [ -z "$version" ]; then
  echo "::error title=Neueste Version nicht abrufbar::GitHub hat eine Version ohne Namen geliefert, deshalb wurde nichts geprüft." >&2
  exit 1
fi
printf '%s\n' "$version"
