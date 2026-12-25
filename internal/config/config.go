// Package config liest die Einstellungen des Programms aus Umgebungsvariablen.
package config

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Disk ist eine Festplatte, die das Programm anzeigen soll.
type Disk struct {
	Name  string // kurzer Name ohne Leerzeichen, zum Beispiel "hdd1"
	Label string // Anzeigename, zum Beispiel "HDD 1"
	Path  string // Pfad im Container, zum Beispiel "/platten/hdd1"
}

// Config sind alle Einstellungen. Fehlerhafte Angaben führen nicht zum
// Abbruch: Load liefert die brauchbaren Teile und die Fehler dazu.
type Config struct {
	Port    int
	DataDir string
	// VitalsDir: Ordner mit den Messwerten der Platten (nur gelesen).
	VitalsDir string
	Disks     []Disk
	Shares    map[string]string // Containerpfad -> Finder-Adresse
	ScanAt    string            // Uhrzeit "HH:MM"
	// ServerPaths: Containerpfad -> Ordner auf dem Server, für „Pfad kopieren“.
	ServerPaths map[string]string
	Location    *time.Location
	// ScanPause bremst das Einlesen nach jedem Ordner. Nur für die
	// Testfassung, damit man Fortschritt und Abbrechen ausprobieren kann.
	ScanPause time.Duration
}

const (
	defaultPort    = 8080
	defaultDataDir = "/daten"
	defaultVitals  = "/vitalwerte"
	defaultScanAt  = "03:00"
	defaultZone    = "Europe/Berlin"
	maxScanPauseMS = 1000
)

var (
	namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	timePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

// Load liest die Einstellungen. getenv entspricht os.Getenv und macht die
// Funktion testbar. Der zurückgegebene Fehler fasst alle Probleme zusammen
// (errors.Join); die Config enthält trotzdem alles, was gültig war.
func Load(getenv func(string) string) (Config, error) {
	var problems []error
	cfg := Config{
		Port:      defaultPort,
		DataDir:   defaultDataDir,
		VitalsDir: defaultVitals,
		ScanAt:    defaultScanAt,
		Shares:    map[string]string{},
	}

	if v := strings.TrimSpace(getenv("PORT")); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			problems = append(problems, fmt.Errorf("PORT „%s“ ist keine gültige Portnummer (1 bis 65535); es gilt %d", v, defaultPort))
		} else {
			cfg.Port = port
		}
	}

	if v := strings.TrimSpace(getenv("DATEN_ORDNER")); v != "" {
		if !path.IsAbs(v) {
			problems = append(problems, fmt.Errorf("DATEN_ORDNER „%s“ ist kein absoluter Pfad (er muss mit / beginnen); es gilt %s", v, defaultDataDir))
		} else {
			cfg.DataDir = path.Clean(v)
		}
	}

	if v := strings.TrimSpace(getenv("VITALWERTE_ORDNER")); v != "" {
		if !path.IsAbs(v) {
			problems = append(problems, fmt.Errorf("VITALWERTE_ORDNER „%s“ ist kein absoluter Pfad (er muss mit / beginnen); es gilt %s", v, defaultVitals))
		} else {
			cfg.VitalsDir = path.Clean(v)
		}
	}

	disks, err := ParseDisks(getenv("PLATTEN"))
	cfg.Disks = disks
	if err != nil {
		problems = append(problems, err)
	}

	shares, err := ParseShares(getenv("FREIGABEN"))
	cfg.Shares = shares
	if err != nil {
		problems = append(problems, err)
	}

	serverPaths, err := ParseServerPaths(getenv("SERVERPFADE"))
	cfg.ServerPaths = serverPaths
	if err != nil {
		problems = append(problems, err)
	}

	if v := strings.TrimSpace(getenv("EINLESEN_UM")); v != "" {
		if !timePattern.MatchString(v) {
			problems = append(problems, fmt.Errorf("EINLESEN_UM „%s“ ist keine Uhrzeit der Form HH:MM, zum Beispiel 03:00; es gilt %s", v, defaultScanAt))
		} else {
			cfg.ScanAt = v
		}
	}

	if v := strings.TrimSpace(getenv("EINLESEN_PAUSE_MS")); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil || ms < 0 || ms > maxScanPauseMS {
			problems = append(problems, fmt.Errorf("EINLESEN_PAUSE_MS „%s“ ist keine Zahl von 0 bis %d; es wird nicht gebremst", v, maxScanPauseMS))
		} else {
			cfg.ScanPause = time.Duration(ms) * time.Millisecond
		}
	}

	zone := strings.TrimSpace(getenv("TZ"))
	if zone == "" {
		zone = defaultZone
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		problems = append(problems, fmt.Errorf("TZ „%s“ ist keine bekannte Zeitzone, zum Beispiel Europe/Berlin; es gilt %s", zone, defaultZone))
		loc, _ = time.LoadLocation(defaultZone)
	}
	cfg.Location = loc

	return cfg, errors.Join(problems...)
}

// ParseDisks zerlegt die Angabe PLATTEN der Form
// "name=Anzeigename=Pfad;name=Anzeigename=Pfad". Gültige Einträge bleiben
// erhalten, für jeden fehlerhaften Eintrag gibt es einen Fehler.
func ParseDisks(value string) ([]Disk, error) {
	if strings.TrimSpace(value) == "" {
		return nil, errors.New("PLATTEN ist leer: Es ist keine Festplatte angegeben (Form: name=Anzeigename=/pfad;name2=Anzeigename 2=/pfad2)")
	}

	var disks []Disk
	var problems []error
	seen := map[string]bool{}
	for _, entry := range strings.Split(value, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue // ein Semikolon am Ende ist erlaubt
		}
		parts := strings.Split(entry, "=")
		if len(parts) != 3 {
			problems = append(problems, fmt.Errorf("PLATTEN, Eintrag „%s“: Erwartet wird name=Anzeigename=/pfad mit genau zwei Gleichheitszeichen", entry))
			continue
		}
		name := strings.TrimSpace(parts[0])
		label := strings.TrimSpace(parts[1])
		diskPath := strings.TrimSpace(parts[2])

		switch {
		case !namePattern.MatchString(name):
			problems = append(problems, fmt.Errorf("PLATTEN, Eintrag „%s“: Der Name „%s“ darf nur aus Kleinbuchstaben, Ziffern, - und _ bestehen", entry, name))
		case name == "alle": // steht in der Adresse für alle Platten zusammen
			problems = append(problems, fmt.Errorf("PLATTEN, Eintrag „%s“: Der Name „alle“ ist vergeben; bitte einen anderen wählen", entry))
		case label == "":
			problems = append(problems, fmt.Errorf("PLATTEN, Eintrag „%s“: Der Anzeigename fehlt", entry))
		case !path.IsAbs(diskPath):
			problems = append(problems, fmt.Errorf("PLATTEN, Eintrag „%s“: Der Pfad „%s“ muss mit / beginnen", entry, diskPath))
		case seen[name]:
			problems = append(problems, fmt.Errorf("PLATTEN: Der Name „%s“ kommt doppelt vor", name))
		default:
			seen[name] = true
			disks = append(disks, Disk{Name: name, Label: label, Path: path.Clean(diskPath)})
		}
	}
	if len(disks) == 0 && len(problems) == 0 {
		problems = append(problems, errors.New("PLATTEN enthält keinen Eintrag"))
	}
	return disks, errors.Join(problems...)
}

// ParseShares zerlegt die Angabe FREIGABEN der Form
// "/pfad=smb://adresse;/pfad2=smb://adresse2". Die Angabe ist freiwillig.
func ParseShares(value string) (map[string]string, error) {
	shares := map[string]string{}
	var problems []error
	for _, entry := range strings.Split(value, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		dir, address, found := strings.Cut(entry, "=")
		dir = strings.TrimSpace(dir)
		address = strings.TrimSpace(address)
		switch {
		case !found:
			problems = append(problems, fmt.Errorf("FREIGABEN, Eintrag „%s“: Erwartet wird /pfad=smb://adresse", entry))
		case !path.IsAbs(dir):
			problems = append(problems, fmt.Errorf("FREIGABEN, Eintrag „%s“: Der Pfad „%s“ muss mit / beginnen", entry, dir))
		case !strings.HasPrefix(address, "smb://") || len(address) == len("smb://"):
			problems = append(problems, fmt.Errorf("FREIGABEN, Eintrag „%s“: Die Adresse muss mit smb:// beginnen und einen Server nennen", entry))
		default:
			shares[path.Clean(dir)] = address
		}
	}
	return shares, errors.Join(problems...)
}

// ParseServerPaths zerlegt die Angabe SERVERPFADE der Form
// "/pfad im container=/pfad auf dem server;…". Die Angabe ist freiwillig.
func ParseServerPaths(value string) (map[string]string, error) {
	paths := map[string]string{}
	var problems []error
	for _, entry := range strings.Split(value, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		dir, target, found := strings.Cut(entry, "=")
		dir = strings.TrimSpace(dir)
		target = strings.TrimSpace(target)
		if !found || !path.IsAbs(dir) || !path.IsAbs(target) {
			problems = append(problems, fmt.Errorf("SERVERPFADE, Eintrag „%s“: Erwartet wird /pfad=/pfad auf dem Server, beide mit / beginnend", entry))
			continue
		}
		paths[path.Clean(dir)] = path.Clean(target)
	}
	return paths, errors.Join(problems...)
}
