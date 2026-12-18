#!/bin/sh
# Tests für neueste-version.sh. Laufen ohne Netz: Ein Ersatz für gh antwortet
# so, wie in der Variable ANTWORT angegeben.
#   sh scripts/container/neueste-version.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
skript="$quelle/neueste-version.sh"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

fehlschlaege=0
fehler() {
  echo "FEHLER: $1"
  echo "$2" | sed 's/^/   /'
  fehlschlaege=$((fehlschlaege + 1))
}

# Ersatz für gh: antwortet wie die echte Fassung in den drei Fällen.
mkdir "$arbeit/bin"
cat > "$arbeit/bin/gh" <<'DATEI'
#!/bin/sh
case "$ANTWORT" in
  version) echo "v1.2.3" ;;
  leer) echo "" ;;
  404) echo "gh: Not Found (HTTP 404)" >&2; exit 1 ;;
  stoerung) echo "gh: Server Error 100% (HTTP 502)" >&2; echo "zweite Zeile" >&2; exit 1 ;;
  netz) echo "error connecting to api.github.com" >&2; exit 1 ;;
esac
DATEI
chmod +x "$arbeit/bin/gh"

# abfragen <Antwort>: setzt code, ausgabe (nur Standardausgabe) und meldung.
abfragen() {
  code=0
  ausgabe=$(ANTWORT="$1" PATH="$arbeit/bin:$PATH" sh "$skript" DrDanone/wetter 2>"$arbeit/meldung") || code=$?
  meldung=$(cat "$arbeit/meldung")
}

# Fall 1: Es gibt eine Version.
abfragen version
if [ "$code" -ne 0 ] || [ "$ausgabe" != "v1.2.3" ]; then
  fehler "eine vorhandene Version wird genannt (Code $code, Ausgabe „$ausgabe“)" "$meldung"
else
  echo "ok: eine vorhandene Version wird genannt"
fi

# Fall 2: Noch keine Version (404) ist kein Fehler; die Ausgabe bleibt leer.
abfragen 404
if [ "$code" -ne 0 ] || [ -n "$ausgabe" ]; then
  fehler "ohne Version gibt es nichts zu prüfen (Code $code, Ausgabe „$ausgabe“)" "$meldung"
elif ! printf '%s' "$meldung" | grep -q "^::notice title=Noch keine Version::"; then
  fehler "ohne Version steht ein Hinweis an der Prüfung" "$meldung"
else
  echo "ok: ohne Version gibt es nichts zu prüfen"
fi

# Fall 3: Eine Störung bei GitHub ist ein Fehler, nicht „keine Version“.
abfragen stoerung
if [ "$code" -ne 1 ] || [ -n "$ausgabe" ]; then
  fehler "eine Störung bei GitHub macht die Prüfung rot (Code $code statt 1)" "$meldung"
elif ! printf '%s' "$meldung" | grep -q "^::error title=Neueste Version nicht abrufbar::.*HTTP 502"; then
  fehler "die Störung steht als Fehlermeldung an der Prüfung" "$meldung"
elif ! printf '%s' "$meldung" | grep -q "100%25"; then
  fehler "Prozentzeichen in der Antwort werden für GitHub umschrieben" "$meldung"
elif [ "$(printf '%s\n' "$meldung" | wc -l)" -ne 1 ]; then
  fehler "eine mehrzeilige Antwort bleibt eine einzige Fehlermeldung" "$meldung"
else
  echo "ok: eine Störung bei GitHub macht die Prüfung rot"
fi

# Fall 4: Keine Verbindung ist ebenfalls ein Fehler.
abfragen netz
if [ "$code" -ne 1 ]; then
  fehler "ohne Verbindung ist die Prüfung rot (Code $code statt 1)" "$meldung"
else
  echo "ok: ohne Verbindung ist die Prüfung rot"
fi

# Fall 5: Eine leere Antwort ist ein Fehler.
abfragen leer
if [ "$code" -ne 1 ]; then
  fehler "eine leere Antwort macht die Prüfung rot (Code $code statt 1)" "$meldung"
else
  echo "ok: eine leere Antwort macht die Prüfung rot"
fi

if [ "$fehlschlaege" -ne 0 ]; then
  echo
  echo "$fehlschlaege Test(s) fehlgeschlagen."
  exit 1
fi
echo
echo "Alle Tests bestanden."
