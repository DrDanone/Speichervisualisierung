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
zusatz_pruefen() {
  # Die Platte aus docker-compose.test.yml ist nur lesend eingebunden. Die
  # Schreibprobe gelingt nur, wenn das Anlegen einer Datei ausdrücklich an
  # einem schreibgeschützten Dateisystem scheitert; scheitert es aus einem
  # anderen Grund (zum Beispiel fehlendes Recht) oder gelingt es, endet sie
  # mit Fehler. Nur read_only schützt die Dateien auf dem Server, auf denen
  # der Container als derselbe Benutzer wie deren Besitzer läuft.
  # container kommt aus pruefen.sh.
  # shellcheck disable=SC2154
  if ! docker exec "$container" /speicher schreibprobe /platten/test; then
    fehlschlag "Der Container kann auf die eingebundene Platte /platten/test schreiben oder das Schreiben scheitert aus einem anderen Grund als „schreibgeschützt“."
  fi
  echo "   Die Platte /platten/test ist schreibgeschützt."

  # Der Grundstand der Testfassung startet im Container ein Einlesen; hier
  # läuft genau dasselbe Skript.
  if [ -f scripts/server/testfassung/grundstand.sh ] &&
    ! sh scripts/server/testfassung/grundstand.sh "$container"; then
    fehlschlag "grundstand.sh kann das Einlesen nicht starten."
  fi
}
