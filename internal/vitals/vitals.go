// Package vitals liest die Vitaldaten einer Platte: Anschlussart, Temperatur,
// Zustand, Betriebsstunden und Abnutzung.
//
// Das Programm fragt dafür nie die Platte selbst (dazu bräuchte es Rechte auf
// die Geräte). Es liest nur, was ohnehin offen liegt (/sys, mountinfo), und
// die Messwerte, die ein Skript auf dem Server als Datei ablegt
// (scripts/server/vitalwerte/vitalwerte.sh): je Platte eine Datei
// <gerät>.json mit der Ausgabe von smartctl.
package vitals

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Connection ist die Art, wie eine Platte angeschlossen ist.
type Connection string

const (
	USB  Connection = "USB"
	NVMe Connection = "NVMe"
	SATA Connection = "SATA"
)

// Info sind die Vitaldaten einer Platte. nil oder leer heißt: unbekannt.
type Info struct {
	Connection Connection
	SpeedMbit  int // Geschwindigkeit des USB-Anschlusses, 0 = unbekannt

	Temperature *int      // in °C
	Healthy     *bool     // Selbsteinschätzung der Platte
	Hours       *int64    // Betriebsstunden
	WearPercent *int      // verbrauchte Lebensdauer in Prozent (nur SSDs)
	Reallocated int64     // ersetzte defekte Sektoren
	Pending     int64     // Sektoren, die sich nicht lesen ließen
	MediaErrors int64     // Speicherfehler (NVMe)
	Measured    time.Time // Zeitpunkt der Messwerte, null ohne Messwerte
	Failed      bool      // die Platte hat früher geantwortet, zuletzt nicht
}

// Empty sagt, ob es nichts anzuzeigen gibt.
func (i Info) Empty() bool {
	return i.Connection == "" && i.Temperature == nil && i.Measured.IsZero() && !i.Failed
}

// Reader liest die Vitaldaten. Die drei Orte sind einstellbar, damit sich der
// Leser mit nachgebauten Ordnern testen lässt.
type Reader struct {
	Sys       string // /sys
	MountInfo string // /proc/self/mountinfo
	Dir       string // Ordner mit den Messwerten
}

// Für Namen, die in Dateipfade eingesetzt werden.
var devicePattern = regexp.MustCompile(`^[a-z0-9]+$`)

// Größer ist keine echte smartctl-Ausgabe; schützt vor einer kaputten Datei.
const maxFileSize = 1 << 20

// Read liefert, was sich zu der Platte unter mountPoint sagen lässt. Fehlt
// etwas, bleibt das Feld leer.
func (r Reader) Read(mountPoint string) Info {
	var info Info
	device, sysPath := r.device(mountPoint)
	if device == "" {
		return info
	}
	info.Connection, info.SpeedMbit = connection(sysPath)
	r.measurements(device, &info)
	if info.Temperature == nil {
		info.Temperature = hwmonTemperature(sysPath)
	}
	return info
}

// device sucht das Gerät (die ganze Platte, nicht die Partition), auf dem der
// Einhängepunkt liegt.
func (r Reader) device(mountPoint string) (name, sysPath string) {
	data, err := os.ReadFile(r.MountInfo)
	if err != nil {
		return "", ""
	}
	var number, source string
	for _, line := range strings.Split(string(data), "\n") {
		before, after, found := strings.Cut(line, " - ")
		fields, rest := strings.Fields(before), strings.Fields(after)
		if !found || len(fields) < 5 || len(rest) < 2 || unescape(fields[4]) != mountPoint {
			continue
		}
		number, source = fields[2], rest[1] // der letzte Eintrag gilt
	}

	// btrfs hat keine echte Gerätenummer, deshalb zuerst der Name der Quelle.
	var candidates []string
	if strings.HasPrefix(source, "/dev/") {
		candidates = append(candidates, filepath.Join(r.Sys, "class", "block", filepath.Base(source)))
	}
	if number != "" {
		candidates = append(candidates, filepath.Join(r.Sys, "dev", "block", number))
	}
	for _, candidate := range candidates {
		resolved, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(resolved, "partition")); err == nil {
			resolved = filepath.Dir(resolved)
		}
		if base := filepath.Base(resolved); devicePattern.MatchString(base) {
			return base, resolved
		}
	}
	return "", ""
}

// unescape löst die Schreibweise von mountinfo auf („\040“ ist ein Leerzeichen).
func unescape(s string) string {
	return strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(s)
}

// connection erkennt die Anschlussart am Weg des Geräts in /sys. USB zuerst:
// Auch eine NVMe-SSD in einem USB-Gehäuse hängt an USB.
func connection(sysPath string) (Connection, int) {
	for _, part := range strings.Split(sysPath, string(filepath.Separator)) {
		if strings.HasPrefix(part, "usb") {
			return USB, usbSpeed(sysPath)
		}
	}
	switch {
	case strings.HasPrefix(filepath.Base(sysPath), "nvme"):
		return NVMe, 0
	case strings.Contains(sysPath, string(filepath.Separator)+"ata"):
		return SATA, 0
	}
	return "", 0
}

// usbSpeed liest die Geschwindigkeit beim nächsten übergeordneten USB-Gerät.
func usbSpeed(sysPath string) int {
	for dir := sysPath; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if data, err := os.ReadFile(filepath.Join(dir, "speed")); err == nil {
			speed, err := strconv.Atoi(strings.TrimSpace(string(data)))
			if err == nil {
				return speed
			}
		}
	}
	return 0
}

// hwmonTemperature liest die Temperatur, die der Kern selbst anbietet (bei
// eingebauten NVMe-SSDs).
func hwmonTemperature(sysPath string) *int {
	files, err := filepath.Glob(filepath.Join(sysPath, "device", "hwmon*", "temp1_input"))
	if err != nil || len(files) == 0 {
		return nil
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		return nil
	}
	milli, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return nil
	}
	degrees := (milli + 500) / 1000
	return &degrees
}

// report ist der Teil der smartctl-Ausgabe, der angezeigt wird. Alles andere,
// auch die Seriennummer, wird nicht gelesen.
type report struct {
	SmartStatus *struct {
		Passed *bool `json:"passed"`
	} `json:"smart_status"`
	Temperature *struct {
		Current *int `json:"current"`
	} `json:"temperature"`
	PowerOnTime *struct {
		Hours *int64 `json:"hours"`
	} `json:"power_on_time"`
	EnduranceUsed *struct {
		Percent *int `json:"current_percent"`
	} `json:"endurance_used"`
	Failed bool `json:"messung_gescheitert"`
	NVMe   *struct {
		PercentageUsed *int  `json:"percentage_used"`
		MediaErrors    int64 `json:"media_errors"`
	} `json:"nvme_smart_health_information_log"`
	ATA *struct {
		Table []struct {
			ID  int `json:"id"`
			Raw struct {
				Value int64 `json:"value"`
			} `json:"raw"`
		} `json:"table"`
	} `json:"ata_smart_attributes"`
}

const (
	attrReallocated = 5
	attrPending     = 197
)

// measurements ergänzt die Messwerte aus der Datei zum Gerät. Eine fehlende
// oder unbrauchbare Datei heißt: keine Messwerte.
func (r Reader) measurements(device string, info *Info) {
	if r.Dir == "" {
		return
	}
	path := filepath.Join(r.Dir, device+".json")
	stat, err := os.Lstat(path)
	if err != nil || !stat.Mode().IsRegular() || stat.Size() > maxFileSize {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var rep report
	if json.Unmarshal(data, &rep) != nil {
		return
	}
	info.Failed = rep.Failed
	found := false
	if rep.SmartStatus != nil && rep.SmartStatus.Passed != nil {
		info.Healthy, found = rep.SmartStatus.Passed, true
	}
	if rep.Temperature != nil && rep.Temperature.Current != nil {
		info.Temperature, found = rep.Temperature.Current, true
	}
	if rep.PowerOnTime != nil && rep.PowerOnTime.Hours != nil {
		info.Hours, found = rep.PowerOnTime.Hours, true
	}
	if rep.EnduranceUsed != nil && rep.EnduranceUsed.Percent != nil {
		info.WearPercent, found = rep.EnduranceUsed.Percent, true
	}
	if rep.NVMe != nil {
		info.MediaErrors = rep.NVMe.MediaErrors
		// smartctl vor 7.5 kennt endurance_used nicht.
		if info.WearPercent == nil && rep.NVMe.PercentageUsed != nil {
			info.WearPercent, found = rep.NVMe.PercentageUsed, true
		}
	}
	if rep.ATA != nil {
		for _, a := range rep.ATA.Table {
			switch a.ID {
			case attrReallocated:
				info.Reallocated = a.Raw.Value
			case attrPending:
				info.Pending = a.Raw.Value
			}
		}
	}
	if found {
		info.Measured = stat.ModTime()
	}
}
