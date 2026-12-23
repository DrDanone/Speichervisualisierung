#!/bin/sh
# Besonderheiten dieses Projekts für den Start-Test. pruefen.sh bindet diese
# Datei ein; sie wird angepasst, sobald die Programmiersprache feststeht
# (docs/Container.md, Abschnitt 6). Die übrigen Prüfungen in pruefen.sh
# bleiben in jedem Projekt gleich.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111

# Seiten, die der Start-Test abruft; jede muss ohne Anmeldung mit 200
# antworten. Das Logo prüft der Start-Test immer zusätzlich.
# shellcheck disable=SC2034
PFADE="/ /alle /groesste /healthz /api/status /api/uebersicht /api/verlauf"

# Eigene Prüfungen: pruefen.sh ruft zusatz_pruefen nach den allgemeinen
# Prüfungen auf, solange der Container noch läuft (docs/Container.md,
# Abschnitt 6).
# container und bild kommen aus pruefen.sh.
# shellcheck disable=SC2154
zusatz_pruefen() {
  # Die Platte aus docker-compose.test.yml ist nur lesend eingebunden. Die
  # Schreibprobe gelingt nur, wenn das Anlegen einer Datei ausdrücklich an
  # einem schreibgeschützten Dateisystem scheitert; scheitert es aus einem
  # anderen Grund (zum Beispiel fehlendes Recht) oder gelingt es, endet sie
  # mit Fehler. Nur read_only schützt die Dateien auf dem Server, auf denen
  # der Container als derselbe Benutzer wie deren Besitzer läuft.
  if ! docker exec "$container" /speicher schreibprobe /platten/test; then
    fehlschlag "Der Container kann auf die eingebundene Platte /platten/test schreiben oder das Schreiben scheitert aus einem anderen Grund als „schreibgeschützt“."
  fi
  echo "   Die Platte /platten/test ist schreibgeschützt."

  # Das Programm darf zusätzlich alles lesen, sonst nichts: genau das Recht
  # „DAC_READ_SEARCH“ (Wert 4), dazu seine eigene Sperre (ein zweiter Filter
  # neben dem von Docker) und das Verbot neuer Rechte.
  stand=$(docker exec "$container" cat /proc/1/status)
  for zeile in "CapEff:.0000000000000004" "CapPrm:.0000000000000004" "NoNewPrivs:.1" "Seccomp_filters:.2"; do
    if ! printf '%s\n' "$stand" | grep -qx "$zeile"; then
      fehlschlag "Die Rechte des Programms stimmen nicht: erwartet $zeile. Ist: $(printf '%s\n' "$stand" | grep -E '^(Cap|NoNewPrivs|Seccomp)' | tr '\n' ' ')"
    fi
  done
  # Eine Datei mit Sonderrechten im Bild wäre ein Weg, an mehr zu kommen.
  # Gesucht wird als Administrator in einem Hilfs-Container, damit kein Ordner
  # ausgelassen wird.
  if [ -n "$(docker run --rm --user 0 --entrypoint find "$bild" / -xdev -type f \( -perm -4000 -o -perm -2000 \))" ]; then
    fehlschlag "Im Bild liegen Programme mit Sonderrechten (setuid/setgid)."
  fi
  echo "   Zusätzliches Recht: nur alles lesen."

  # Ein Ordner des Administrators, den sonst niemand öffnen darf, muss
  # mitgezählt werden. Er entsteht über einen Hilfs-Container, weil die Platte
  # im geprüften Container nur lesbar ist.
  if ! docker run --rm --user 0 -v speichervisualisierung-test_testplatte:/p --entrypoint sh "$bild" \
    -c 'mkdir -m 700 /p/gesperrt && echo probe > /p/gesperrt/datei'; then
    fehlschlag "Der gesperrte Testordner lässt sich nicht anlegen."
  fi

  # Der Grundstand der Testfassung startet im Container ein Einlesen; hier
  # läuft genau dasselbe Skript.
  if [ -f scripts/server/testfassung/grundstand.sh ] &&
    ! sh scripts/server/testfassung/grundstand.sh "$container"; then
    fehlschlag "grundstand.sh kann das Einlesen nicht starten."
  fi

  versuche=0
  until docker exec "$container" wget -q -O /dev/null "http://127.0.0.1:8080/api/baum?platte=test&pfad=gesperrt" 2>/dev/null; do
    versuche=$((versuche + 1))
    if [ "$versuche" -gt 30 ]; then
      fehlschlag "Der gesperrte Ordner wird nicht mitgezählt."
    fi
    sleep 1
  done
  echo "   Der gesperrte Ordner wird mitgezählt."
}
