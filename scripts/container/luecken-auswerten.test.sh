#!/bin/sh
# Tests für luecken-auswerten.sh. Laufen ohne Netz und ohne Trivy mit
# nachgebauten Ergebnissen:
#   sh scripts/container/luecken-auswerten.test.sh
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

quelle="$(cd "$(dirname "$0")" && pwd)"
skript="$quelle/luecken-auswerten.sh"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

fehlschlaege=0
fehler() {
  echo "FEHLER: $1"
  echo "$2" | sed 's/^/   /'
  fehlschlaege=$((fehlschlaege + 1))
}

# auswerten <Datei>: setzt code, ausgabe und zusammenfassung.
auswerten() {
  : > "$arbeit/zusammenfassung"
  code=0
  ausgabe=$(GITHUB_STEP_SUMMARY="$arbeit/zusammenfassung" sh "$skript" "$1" ghcr.io/drdanone/wetter:pruefung 2>&1) || code=$?
  zusammenfassung=$(cat "$arbeit/zusammenfassung")
}

# Fall 1: Keine Lücke. Trivy liefert dann Ergebnisse ohne Funde oder gar keine.
cat > "$arbeit/leer.json" <<'DATEI'
{"SchemaVersion": 2, "ArtifactName": "ghcr.io/drdanone/wetter:pruefung",
 "Results": [{"Target": "ghcr.io/drdanone/wetter:pruefung (debian 13.2)", "Class": "os-pkgs"}]}
DATEI
auswerten "$arbeit/leer.json"
if [ "$code" -ne 0 ]; then
  fehler "ohne Fund ist die Prüfung grün (Code $code statt 0)" "$ausgabe"
elif ! printf '%s' "$zusammenfassung" | grep -q "keine behebbaren Sicherheitslücken"; then
  fehler "ohne Fund steht „In Ordnung“ in der Zusammenfassung" "$zusammenfassung"
else
  echo "ok: ohne Fund ist die Prüfung grün"
fi

printf '{"SchemaVersion": 2, "ArtifactName": "x"}' > "$arbeit/ohne-ergebnisse.json"
auswerten "$arbeit/ohne-ergebnisse.json"
if [ "$code" -ne 0 ]; then
  fehler "ohne Ergebnisliste ist die Prüfung grün (Code $code statt 0)" "$ausgabe"
else
  echo "ok: ohne Ergebnisliste ist die Prüfung grün"
fi

# Fall 2: Zwei Lücken in zwei Bausteinen, eine mit Prozentzeichen im Titel.
cat > "$arbeit/funde.json" <<'DATEI'
{"SchemaVersion": 2, "ArtifactName": "ghcr.io/drdanone/wetter:pruefung",
 "Results": [
  {"Target": "ghcr.io/drdanone/wetter:pruefung (debian 13.2)", "Class": "os-pkgs",
   "Vulnerabilities": [
    {"VulnerabilityID": "CVE-2026-0001", "PkgName": "zlib1g", "InstalledVersion": "1.3-1",
     "FixedVersion": "1.3-1+deb13u1", "Severity": "HIGH", "Title": "zlib: Überlauf bei 100% Last"}]},
  {"Target": "Python", "Class": "lang-pkgs",
   "Vulnerabilities": [
    {"VulnerabilityID": "GHSA-abcd", "PkgName": "beispiel", "PkgPath": "app/lib/beispiel",
     "InstalledVersion": "2.0", "FixedVersion": "2.0.1", "Severity": "CRITICAL", "Title": "Zeile eins\nZeile zwei | mit Strich"}]}
 ]}
DATEI
auswerten "$arbeit/funde.json"
if [ "$code" -ne 1 ]; then
  fehler "ein Fund macht die Prüfung rot (Code $code statt 1)" "$ausgabe"
elif [ "$(printf '%s\n' "$ausgabe" | grep -c '^::error ')" -ne 2 ]; then
  fehler "jeder Fund erscheint als Fehlermeldung (zwei erwartet)" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q '^::error title=CVE-2026-0001 (HIGH)::zlib1g 1.3-1 → 1.3-1+deb13u1'; then
  fehler "die Fehlermeldung nennt Lücke, Schwere, Baustein und behobene Fassung" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q '100%25 Last'; then
  fehler "Prozentzeichen werden für GitHub umschrieben" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q 'Zeile eins%0AZeile zwei'; then
  fehler "Zeilenumbrüche bleiben in einer Fehlermeldung" "$ausgabe"
elif ! printf '%s' "$ausgabe" | grep -q "2 behebbare Sicherheitslücke"; then
  fehler "die Anzahl der Funde steht in der Ausgabe" "$ausgabe"
elif ! printf '%s' "$zusammenfassung" | grep -q '^| GHSA-abcd | CRITICAL | beispiel | 2.0 | 2.0.1 |$'; then
  fehler "die Zusammenfassung listet jeden Fund in einer Zeile der Tabelle" "$zusammenfassung"
else
  echo "ok: Funde machen die Prüfung rot und stehen als Meldung und Tabelle bereit"
fi

# Fall 3: Kein verwertbares Ergebnis. Das darf nie als „kein Fund“ gelten.
auswerten "$arbeit/gibt-es-nicht.json"
if [ "$code" -ne 2 ]; then
  fehler "fehlendes Ergebnis ist ein Fehler (Code $code statt 2)" "$ausgabe"
else
  echo "ok: fehlendes Ergebnis ist ein Fehler"
fi

printf '[]' > "$arbeit/fremd.json"
auswerten "$arbeit/fremd.json"
if [ "$code" -ne 2 ]; then
  fehler "fremde Datei ist ein Fehler (Code $code statt 2)" "$ausgabe"
else
  echo "ok: eine Datei, die nicht von Trivy stammt, ist ein Fehler"
fi

if [ "$fehlschlaege" -ne 0 ]; then
  echo
  echo "$fehlschlaege Test(s) fehlgeschlagen."
  exit 1
fi
echo
echo "Alle Tests bestanden."
