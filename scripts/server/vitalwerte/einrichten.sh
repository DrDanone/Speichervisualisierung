#!/bin/sh
# Richtet die Messung der Plattenwerte auf dem Server ein. Markus führt das
# einmal mit Administratorrechten aus:
#   sudo sh einrichten.sh            einrichten oder erneuern
#   sudo sh einrichten.sh entfernen  alles wieder wegnehmen
# Angelegt werden nur:
#   /etc/speicher-vitalwerte/vitalwerte.sh  (nur für den Administrator änderbar)
#   /etc/systemd/system/speicher-vitalwerte.service und .timer
#   /var/lib/speicher-vitalwerte            (die Messwerte, für alle lesbar)
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111
set -eu

QUELLE="$(cd "$(dirname "$0")" && pwd)"
# Für die Tests (vitalwerte.test.sh) änderbar.
WURZEL="${VITAL_WURZEL:-}"
SYSTEMCTL="${VITAL_SYSTEMCTL:-systemctl}"
SKRIPTORDNER="$WURZEL/etc/speicher-vitalwerte"
EINHEITEN="$WURZEL/etc/systemd/system"
WERTE="$WURZEL/var/lib/speicher-vitalwerte"
NAME=speicher-vitalwerte

if [ -z "$WURZEL" ] && [ "$(id -u)" -ne 0 ]; then
    echo "Bitte mit Administratorrechten starten: sudo sh $0 $*"
    exit 1
fi

if [ "${1:-}" = entfernen ]; then
    "$SYSTEMCTL" disable --now "$NAME.timer" 2> /dev/null || true
    # Auch eine gerade laufende Messung beenden, sonst legte sie noch etwas ab.
    "$SYSTEMCTL" stop "$NAME.service" 2> /dev/null || true
    rm -f "${EINHEITEN:?}/${NAME:?}.service" "${EINHEITEN:?}/${NAME:?}.timer"
    "$SYSTEMCTL" daemon-reload
    rm -f "${SKRIPTORDNER:?}/vitalwerte.sh"
    rmdir "${SKRIPTORDNER:?}" 2> /dev/null || true
    rm -f "${WERTE:?}"/*.json "${WERTE:?}"/.neu.*
    echo "Entfernt. Die App zeigt nur noch, was sie selbst sehen kann."
    echo "Der leere Ordner /var/lib/$NAME bleibt, weil die App ihn eingebunden hat."
    exit 0
fi

SMARTCTL="$(command -v "${VITAL_SMARTCTL:-smartctl}" || true)"
if [ -z "$SMARTCTL" ]; then
    echo "FEHLER: smartctl ist auf diesem Server nicht vorhanden. Nichts wurde geändert."
    exit 1
fi

if ! command -v timeout > /dev/null; then
    echo "FEHLER: Der Befehl timeout fehlt auf diesem Server. Nichts wurde geändert."
    exit 1
fi

# Eine Kopie, die nur der Administrator ändern kann: Liefe das Skript aus
# einem Ordner, in den andere schreiben, bekämen sie damit seine Rechte.
mkdir -p "$SKRIPTORDNER" "$EINHEITEN" "$WERTE"
chmod 755 "$SKRIPTORDNER" "$WERTE"
cp "$QUELLE/vitalwerte.sh" "$SKRIPTORDNER/vitalwerte.sh"
chmod 700 "$SKRIPTORDNER/vitalwerte.sh"

cat > "$EINHEITEN/$NAME.service" <<EINHEIT
[Unit]
Description=Messwerte der Festplatten für die App Speicher ablegen

[Service]
Type=oneshot
# Auch wenn alles hängt, endet der Lauf, und der Zeitplan startet neu.
TimeoutStartSec=6min
ExecStart=/bin/sh /etc/speicher-vitalwerte/vitalwerte.sh
# So wenig wie möglich: nur die Rechte zum Fragen der Platten, kein Netz,
# Schreiben nur in den Ordner der Messwerte.
CapabilityBoundingSet=CAP_SYS_RAWIO CAP_SYS_ADMIN
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateNetwork=yes
StateDirectory=speicher-vitalwerte
StateDirectoryMode=0755
EINHEIT

cat > "$EINHEITEN/$NAME.timer" <<EINHEIT
[Unit]
Description=Messwerte der Festplatten alle 30 Minuten

[Timer]
OnBootSec=30s
# Ab dem Ende des letzten Laufs, auch wenn er gescheitert ist. Selten, damit
# die Platten einschlafen können.
OnUnitInactiveSec=30min

[Install]
WantedBy=timers.target
EINHEIT
chmod 644 "$EINHEITEN/$NAME.service" "$EINHEITEN/$NAME.timer"

"$SYSTEMCTL" daemon-reload
"$SYSTEMCTL" enable --now "$NAME.timer"
"$SYSTEMCTL" start "$NAME.service"

echo "Eingerichtet. Messwerte liegen für diese Geräte vor:"
gefunden=0
for datei in "$WERTE"/*.json; do
    [ -e "$datei" ] || continue
    gefunden=1
    name=${datei##*/}
    echo "  ${name%.json}"
done
[ "$gefunden" -eq 1 ] || echo "  keine; bitte Claude Bescheid geben."
