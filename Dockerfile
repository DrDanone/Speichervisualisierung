# Bauanleitung für den Container (docs/Container.md).
#
# Zwei Stufen: Die erste baut das Programm mit dem offiziellen Go-Bild, die
# zweite enthält nur das fertige Programm auf einem winzigen Grundbild. Vier
# Dinge bleiben dabei gleich (docs/Container.md, Abschnitt 2):
#   - das Programm hört im Container auf Port 8080,
#   - es läuft ohne Administratorrechte,
#   - es liefert sein Logo unter /logo.svg aus (für die Kachel in ZimaOS),
#   - es hat eine Selbstprüfung (HEALTHCHECK).

# Stufe 1: Bauen. Feste Version samt Prüfsumme, damit sich das Bild nie von
# selbst ändert. Neue Versionen meldet GitHub einmal im Monat
# (.github/dependabot.yml).
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS bau

WORKDIR /bau
# Das Programm braucht nur die Standardbibliothek; es gibt keine Bausteine zu laden.
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/ web/

# Die Fassung (zum Beispiel pr-12 oder v0.1.0) gibt pruefen.sh beim Bau mit;
# das Bild wird nur einmal gebaut und danach nur noch umbenannt.
ARG FASSUNG=lokal
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.version=${FASSUNG}" \
      -o /speicher ./cmd/speicher
# Die Programmdatei darf gesperrte Ordner lesen (nicht schreiben). Wirksam ist
# das nur, wenn die Startbeschreibung es mit cap_add erlaubt.
RUN go run ./cmd/dateirecht /speicher

# Stufe 2: Laufzeit. Busybox statt distroless oder scratch, weil der
# Start-Test (scripts/container/pruefen.sh) im Container `id` und `sh`
# aufruft. Es hat keine Paketverwaltung, deshalb entfällt das Einspielen
# von Sicherheitsupdates des Grundsystems; der Bau-Stoff bleibt in Stufe 1.
FROM busybox:1.38.0@sha256:850f8d5ddea5167d5818f023fbbf809d9dcffc9d3c844e597e26b27b401ab7d5

COPY --from=bau /speicher /speicher

# Ohne Administratorrechte. Die Startbeschreibungen setzen stattdessen den
# Benutzer, dem der Datenordner auf dem Server gehört.
USER 65534:65534

EXPOSE 8080

# Selbstprüfung ohne Shell: Das Programm ruft seine eigene Seite /healthz ab.
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/speicher", "healthcheck"]

# Das Programm beendet sich bei SIGTERM sauber (höchstens 10 Sekunden).
STOPSIGNAL SIGTERM

ENTRYPOINT ["/speicher"]
