# Bauanleitung für den Container.
#
# In der Vorlage steckt nur ein Beispielprogramm: ein winziger Webserver, der
# die Seite aus dem Ordner app/ und das Logo ausliefert. Sobald die
# Programmiersprache eines Projekts feststeht, ersetzt Claude diese Datei.
# Dabei bleiben vier Dinge gleich (docs/Container.md):
#   - das Programm hört im Container auf Port 8080,
#   - es läuft ohne Administratorrechte,
#   - es liefert sein Logo unter /logo.svg aus (für die Kachel in ZimaOS),
#   - es hat eine Selbstprüfung (HEALTHCHECK).

# Feste Version samt Prüfsumme, damit sich das Grundbild nie von selbst ändert.
# Neue Versionen meldet GitHub einmal im Monat (.github/dependabot.yml).
FROM busybox:1.38.0@sha256:a46257e06c82ad85242d0d38077d0a52d9896389ca60a1a59d3463db586e5fa4

COPY app/ /srv/www/
COPY logo.svg /srv/www/logo.svg

# Ohne Administratorrechte. Die Startbeschreibungen setzen stattdessen den
# Benutzer, dem der Datenordner auf dem Server gehört.
USER 65534:65534

EXPOSE 8080

# Selbstprüfung: Antwortet die Startseite, gilt der Container als gesund.
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/ || exit 1

# Der kleine Webserver reagiert nicht auf die höfliche Bitte, sich zu beenden.
# Er hat nichts zu sichern, deshalb wird er beim Stoppen sofort beendet statt
# erst nach zehn Sekunden Wartezeit.
STOPSIGNAL SIGKILL

# Eine Zeile ins Protokoll, dann den Webserver im Vordergrund starten (-f).
CMD ["sh", "-c", "echo 'Beispielprogramm gestartet, es hört auf Port 8080.'; exec httpd -f -p 8080 -h /srv/www"]
