#!/bin/sh
# Besonderheiten dieses Projekts für den Start-Test. pruefen.sh bindet diese
# Datei ein; sie wird angepasst, sobald die Programmiersprache feststeht
# (docs/Container.md, Abschnitt 6). Die übrigen Prüfungen in pruefen.sh
# bleiben in jedem Projekt gleich.
# Deutsche Anführungszeichen in den Meldungen sind Absicht.
# shellcheck disable=SC1111

# Seiten, die der Start-Test abruft; jede muss ohne Anmeldung mit 200
# antworten. Das Logo prüft der Start-Test immer zusätzlich. Verlangt die
# Startseite eine Anmeldung, hier eine Seite eintragen, die ohne Anmeldung
# erreichbar ist, zum Beispiel die Selbstprüfung oder die Anmeldeseite.
# Mehrere Seiten mit Leerzeichen trennen: PFADE="/healthz /anmelden/"
# shellcheck disable=SC2034
PFADE="/"

# Eigene Prüfungen: Ist die Funktion zusatz_pruefen vorhanden, ruft
# pruefen.sh sie nach den allgemeinen Prüfungen auf, solange der Container
# noch läuft. Zur Verfügung stehen:
#   container        Name des Containers, für docker exec
#   port             Port auf dem Prüfrechner, für curl http://127.0.0.1:$port/…
#   fehlschlag "…"   bricht den Start-Test mit der Meldung und dem Protokoll ab
# Jede Prüfung gehört in ein „if … fehlschlag“ wie im Beispiel. Bricht ein
# Befehl außerhalb davon ab, endet der Start-Test nur mit einer allgemeinen
# Meldung.
# Beispiel (Zeichen # am Zeilenanfang entfernen):
#
# zusatz_pruefen() {
#   if ! docker exec "$container" test -f /daten/datenbank.sqlite3; then
#     fehlschlag "Im Datenordner fehlt die Datenbank."
#   fi
#   echo "   Die Datenbank liegt im Datenordner."
# }
