#!/bin/sh
# Richtet den SSH-Zugang für Claude auf dem Server ein, prüft ihn oder sperrt
# ihn. Der öffentliche Schlüssel von Claude bekommt in authorized_keys den
# Kommentar "claude-code". So lässt er sich jederzeit gezielt entfernen, ohne
# andere Schlüssel anzufassen.
#
# Aufruf vom Mac aus (Claude Code). Der öffentliche Schlüssel liegt auf dem
# Mac in ~/.ssh/heimserver_claude.pub; der private Schlüssel verlässt den Mac nie.
#
#   Variante B, Schlüssel am Benutzer von Markus (kein Root nötig):
#     ssh <benutzer>@<server-adresse> "sh -s -- einrichten '$(cat ~/.ssh/heimserver_claude.pub)'" < scripts/server/claude-zugang.sh
#     ssh <benutzer>@<server-adresse> 'sh -s -- pruefen' < scripts/server/claude-zugang.sh
#     ssh <benutzer>@<server-adresse> 'sh -s -- sperren' < scripts/server/claude-zugang.sh
#
#   Variante A, eigener Benutzer claude (braucht Root über sudo; legt den
#   Benutzer an, falls er fehlt, ohne Passwort, mit Gruppe docker):
#     ssh <benutzer>@<server-adresse> "sudo BENUTZER=claude sh -s -- einrichten '$(cat ~/.ssh/heimserver_claude.pub)'" < scripts/server/claude-zugang.sh
#
# Welche Variante gilt, entscheidet die Erkundung (docs/Serverzugang.md, Abschnitt 2).
set -eu

MARKIERUNG="claude-code"

fehler() {
  echo "Fehler: $1" >&2
  exit 1
}

# Prüft, ob die Zeichenkette wie ein öffentlicher SSH-Schlüssel aussieht
# (Typ und Schlüsseldaten; ein Kommentar darf folgen).
schluessel_pruefen_format() {
  schluessel="$1"
  typ=$(printf '%s' "$schluessel" | awk '{print $1}')
  daten=$(printf '%s' "$schluessel" | awk '{print $2}')
  case "$typ" in
    ssh-ed25519|ssh-rsa|ecdsa-sha2-nistp256|ecdsa-sha2-nistp384|ecdsa-sha2-nistp521|sk-ssh-ed25519@openssh.com) ;;
    *) return 1 ;;
  esac
  [ -n "$daten" ] || return 1
  case "$daten" in
    *[!A-Za-z0-9+/=]*) return 1 ;;
  esac
  return 0
}

# Trägt den Schlüssel mit der Markierung in die Datei ein. Steht er schon
# drin, ändert sich nichts. Die Datei bekommt die von SSH verlangten Rechte.
schluessel_eintragen() {
  datei="$1"
  schluessel="$2"
  schluessel_pruefen_format "$schluessel" || fehler "Das sieht nicht nach einem öffentlichen SSH-Schlüssel aus (erwartet: Typ und Schlüsseldaten, zum Beispiel aus ~/.ssh/heimserver_claude.pub)."
  typ=$(printf '%s' "$schluessel" | awk '{print $1}')
  daten=$(printf '%s' "$schluessel" | awk '{print $2}')
  ordner=$(dirname "$datei")
  mkdir -p "$ordner"
  chmod 700 "$ordner"
  touch "$datei"
  chmod 600 "$datei"
  if grep -qF "$daten" "$datei"; then
    echo "Der Schlüssel ist schon eingetragen."
    return 0
  fi
  printf '%s %s %s\n' "$typ" "$daten" "$MARKIERUNG" >>"$datei"
  echo "Der Schlüssel ist eingetragen (Markierung $MARKIERUNG)."
}

# Entfernt alle Zeilen mit der Markierung. Andere Schlüssel bleiben unberührt.
schluessel_sperren() {
  datei="$1"
  if [ ! -f "$datei" ]; then
    echo "Keine Datei $datei, nichts zu sperren."
    return 0
  fi
  vorher=$(grep -c "$MARKIERUNG\$" "$datei" || true)
  if [ "$vorher" = "0" ]; then
    echo "Kein Schlüssel mit Markierung $MARKIERUNG eingetragen."
    return 0
  fi
  zwischendatei="$datei.neu"
  grep -v "$MARKIERUNG\$" "$datei" >"$zwischendatei" || true
  chmod 600 "$zwischendatei"
  mv "$zwischendatei" "$datei"
  echo "$vorher Schlüssel mit Markierung $MARKIERUNG entfernt. Claude kommt nicht mehr auf den Server."
}

# Zeigt, ob und wie viele Schlüssel von Claude eingetragen sind.
schluessel_zaehlen() {
  datei="$1"
  if [ -f "$datei" ]; then
    grep -c "$MARKIERUNG\$" "$datei" || true
  else
    echo 0
  fi
}

# Legt den Benutzer an, falls er fehlt: ohne Passwort, mit Gruppe docker.
benutzer_sicherstellen() {
  name="$1"
  if getent passwd "$name" >/dev/null 2>&1; then
    return 0
  fi
  [ "$(id -u)" = "0" ] || fehler "Der Benutzer $name fehlt. Ihn anzulegen braucht Root-Rechte (sudo)."
  command -v useradd >/dev/null 2>&1 || fehler "useradd fehlt. ZimaOS erlaubt hier wohl keine weiteren Benutzer; dann Variante B wählen (Schlüssel am Benutzer von Markus)."
  [ -w /etc ] || fehler "/etc ist nicht beschreibbar. Ein neuer Benutzer würde den nächsten Neustart nicht überleben; dann Variante B wählen."
  getent group docker >/dev/null 2>&1 || fehler "Die Gruppe docker fehlt. Ohne sie kann der Benutzer keine Container steuern."
  useradd --create-home --shell /bin/sh --groups docker "$name"
  passwd -l "$name" >/dev/null 2>&1 || true
  echo "Benutzer $name angelegt: ohne Passwort, Anmeldung nur mit Schlüssel, Mitglied der Gruppe docker."
}

hauptprogramm() {
  modus="${1:-}"
  benutzer="${BENUTZER:-$(id -un)}"

  case "$modus" in
    einrichten)
      schluessel="${2:-}"
      [ -n "$schluessel" ] || fehler "Bitte den öffentlichen Schlüssel als zweites Argument angeben."
      benutzer_sicherstellen "$benutzer"
      ;;
    pruefen|sperren) ;;
    *) fehler "Aufruf: einrichten '<öffentlicher Schlüssel>' | pruefen | sperren" ;;
  esac

  home=$(getent passwd "$benutzer" | cut -d: -f6)
  [ -n "$home" ] || fehler "Der Benutzer $benutzer ist nicht bekannt."
  datei="$home/.ssh/authorized_keys"

  case "$modus" in
    einrichten)
      schluessel_eintragen "$datei" "$schluessel"
      if [ "$(id -u)" = "0" ] && [ "$benutzer" != "$(id -un)" ]; then
        chown -R "$benutzer:" "$home/.ssh"
      fi
      ;;
    sperren)
      schluessel_sperren "$datei"
      ;;
    pruefen)
      anzahl=$(schluessel_zaehlen "$datei")
      echo "Benutzer: $benutzer · Schlüssel von Claude eingetragen: $anzahl"
      if id -nG "$benutzer" 2>/dev/null | tr ' ' '\n' | grep -qx docker; then
        echo "Gruppe docker: ja"
      else
        echo "Gruppe docker: nein (dann kann Claude keine Container steuern)"
      fi
      ;;
  esac
}

# Beim Laden durch den Test (CLAUDE_ZUGANG_NUR_LADEN=1) werden nur die
# Funktionen bereitgestellt, es läuft nichts.
if [ "${CLAUDE_ZUGANG_NUR_LADEN:-0}" != "1" ]; then
  hauptprogramm "$@"
fi
