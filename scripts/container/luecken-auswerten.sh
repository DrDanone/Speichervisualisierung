#!/bin/sh
# Wertet das Ergebnis der Suche nach bekannten Sicherheitslücken aus
# (Werkzeug Trivy, Ergebnis im Format JSON; docs/Container.md, Abschnitt 11).
#
#   sh scripts/container/luecken-auswerten.sh <ergebnis.json> <bild>
#
# - Jede gefundene Lücke erscheint als Fehlermeldung an der Prüfung auf
#   GitHub (GitHub zeigt davon höchstens zehn je Schritt).
# - Steht die Zusammenfassung des Laufs bereit (GITHUB_STEP_SUMMARY), kommt
#   dort eine Tabelle mit allen Funden hinein.
# - Ergebnis: 0 ohne Fund, 1 mit Fund, 2 wenn das Ergebnis fehlt oder nicht
#   von Trivy stammt. Eine fehlende Auswertung zählt nie als „kein Fund“.
#
# Gesucht wird nur nach Lücken der Schwere „hoch“ oder „kritisch“, für die es
# eine behobene Fassung gibt; das legt der Aufruf von Trivy fest.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

datei="${1:-}"
bild="${2:-unbekannt}"

if ! command -v jq >/dev/null 2>&1; then
  echo "Fehler: Das Werkzeug jq fehlt."
  exit 2
fi
if [ -z "$datei" ] || [ ! -s "$datei" ]; then
  echo "Fehler: Das Ergebnis der Suche nach Sicherheitslücken fehlt („$datei“)."
  exit 2
fi
if ! jq -e 'type == "object" and has("SchemaVersion")' "$datei" >/dev/null 2>&1; then
  echo "Fehler: „$datei“ ist kein Ergebnis von Trivy."
  exit 2
fi

anzahl=$(jq '[.Results[]?.Vulnerabilities[]?] | length' "$datei")

if [ "$anzahl" -eq 0 ]; then
  echo "In Ordnung: $bild hat keine behebbaren Sicherheitslücken (hoch oder kritisch)."
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo "In Ordnung: \`$bild\` hat keine behebbaren Sicherheitslücken (hoch oder kritisch)." >> "$GITHUB_STEP_SUMMARY"
  fi
  exit 0
fi

# Eine Zeile je Fund im Format, das GitHub als Fehlermeldung anzeigt.
# Prozentzeichen und Zeilenumbrüche müssen dafür umschrieben werden.
jq -r '
  def zeile: tostring | gsub("%"; "%25") | gsub("\r"; "%0D") | gsub("\n"; "%0A");
  .Results[]? | .Target as $ziel | .Vulnerabilities[]? |
  "::error title=\(.VulnerabilityID | zeile) (\(.Severity | zeile))::\(.PkgName | zeile) \(.InstalledVersion | zeile) → \(.FixedVersion | zeile) in \($ziel | zeile) [\(.PkgPath // "-" | zeile)]: \(.Title // "" | zeile)"
' "$datei"

echo "Fund: $bild hat $anzahl behebbare Sicherheitslücke(n) (hoch oder kritisch)."
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  {
    echo "Fund: \`$bild\` hat $anzahl behebbare Sicherheitslücke(n) (hoch oder kritisch)."
    echo
    echo "| Sicherheitslücke | Schwere | Baustein | Vorhanden | Behoben in |"
    echo "|---|---|---|---|---|"
    jq -r '
      def zelle: tostring | gsub("\\|"; "/") | gsub("\n"; " ");
      .Results[]?.Vulnerabilities[]? |
      "| \(.VulnerabilityID | zelle) | \(.Severity | zelle) | \(.PkgName | zelle) | \(.InstalledVersion | zelle) | \(.FixedVersion | zelle) |"
    ' "$datei"
    echo
    echo "Was zu tun ist: \`CONTRIBUTING.md\`, Abschnitt „Wartung und Pflege“."
  } >> "$GITHUB_STEP_SUMMARY"
fi
exit 1
