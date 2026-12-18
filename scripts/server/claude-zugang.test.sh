#!/bin/sh
# Tests für claude-zugang.sh. Laufen ohne Server und ohne Root in einem
# Wegwerf-Ordner:  sh scripts/server/claude-zugang.test.sh
set -eu

hier=$(cd "$(dirname "$0")" && pwd)
CLAUDE_ZUGANG_NUR_LADEN=1
export CLAUDE_ZUGANG_NUR_LADEN
# shellcheck source=scripts/server/claude-zugang.sh
. "$hier/claude-zugang.sh"

ordner=$(mktemp -d)
trap 'rm -rf "$ordner"' EXIT
datei="$ordner/ssh/authorized_keys"
fremd="ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFremderSchluesselNurZumTesten markus@mac"
claude="ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIClaudeSchluesselNurZumTesten claude@mac"
fehlgeschlagen=0

pruefe() {
  if [ "$2" = "$3" ]; then
    echo "ok      $1"
  else
    echo "FEHLER  $1: erwartet '$3', bekommen '$2'"
    fehlgeschlagen=1
  fi
}

# Ausgangslage: ein fremder Schlüssel ist schon da.
mkdir -p "$ordner/ssh"
echo "$fremd" >"$datei"

ausgabe=$(schluessel_eintragen "$datei" "$claude")
pruefe "Eintragen meldet Erfolg" "$ausgabe" "Der Schlüssel ist eingetragen (Markierung claude-code)."
pruefe "Datei hat zwei Zeilen" "$(wc -l <"$datei" | tr -d ' ')" "2"
pruefe "Kommentar ist durch die Markierung ersetzt" "$(tail -1 "$datei")" "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIClaudeSchluesselNurZumTesten claude-code"
pruefe "Datei hat Rechte 600" "$(stat -c %a "$datei" 2>/dev/null || stat -f %Lp "$datei")" "600"
pruefe "Ordner hat Rechte 700" "$(stat -c %a "$ordner/ssh" 2>/dev/null || stat -f %Lp "$ordner/ssh")" "700"

ausgabe=$(schluessel_eintragen "$datei" "$claude")
pruefe "Zweites Eintragen ändert nichts" "$ausgabe" "Der Schlüssel ist schon eingetragen."
pruefe "Datei hat weiterhin zwei Zeilen" "$(wc -l <"$datei" | tr -d ' ')" "2"
pruefe "Zählen findet einen Schlüssel von Claude" "$(schluessel_zaehlen "$datei")" "1"

ausgabe=$(schluessel_sperren "$datei")
pruefe "Sperren meldet die Anzahl" "$ausgabe" "1 Schlüssel mit Markierung claude-code entfernt. Claude kommt nicht mehr auf den Server."
pruefe "Fremder Schlüssel bleibt erhalten" "$(cat "$datei")" "$fremd"
pruefe "Zählen findet keinen Schlüssel mehr" "$(schluessel_zaehlen "$datei")" "0"

ausgabe=$(schluessel_sperren "$datei")
pruefe "Nochmal sperren ist harmlos" "$ausgabe" "Kein Schlüssel mit Markierung claude-code eingetragen."
pruefe "Sperren ohne Datei ist harmlos" "$(schluessel_sperren "$ordner/gibt-es-nicht")" "Keine Datei $ordner/gibt-es-nicht, nichts zu sperren."

# Unbrauchbare Eingaben werden abgewiesen, ohne die Datei anzufassen.
for kaputt in "" "kein schluessel" "ssh-ed25519" "ssh-ed25519 AAAA;rm -rf /" "ssh-dss AAAAB3Nza veraltet"; do
  if (schluessel_eintragen "$datei" "$kaputt" >/dev/null 2>&1); then
    pruefe "Abweisen von '$kaputt'" "angenommen" "abgewiesen"
  else
    pruefe "Abweisen von '$kaputt'" "abgewiesen" "abgewiesen"
  fi
done
pruefe "Datei nach Fehleingaben unverändert" "$(cat "$datei")" "$fremd"

# Ein Schlüssel mit Platz im Kommentar: nur Typ und Daten zählen.
schluessel_eintragen "$datei" "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIClaudeSchluesselNurZumTesten Claude Code auf dem Mac" >/dev/null
pruefe "Kommentar mit Leerzeichen wird ersetzt" "$(tail -1 "$datei")" "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIClaudeSchluesselNurZumTesten claude-code"

if [ "$fehlgeschlagen" = "0" ]; then
  echo "Alle Tests bestanden."
else
  echo "Es gab Fehler."
  exit 1
fi
