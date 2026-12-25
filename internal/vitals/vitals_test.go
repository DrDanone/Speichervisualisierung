package vitals

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeSystem baut /sys, mountinfo und den Ordner mit Messwerten nach.
type fakeSystem struct {
	t    *testing.T
	root string
	Reader
}

func newFakeSystem(t *testing.T) *fakeSystem {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &fakeSystem{t: t, root: root, Reader: Reader{
		Sys:       filepath.Join(root, "sys"),
		MountInfo: filepath.Join(root, "mountinfo"),
		Dir:       filepath.Join(root, "werte"),
	}}
}

func (f *fakeSystem) write(path, content string) {
	f.t.Helper()
	full := filepath.Join(f.root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeSystem) link(path, target string) {
	f.t.Helper()
	full := filepath.Join(f.root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.root, target), full); err != nil {
		f.t.Fatal(err)
	}
}

const (
	usbDisk  = "sys/devices/pci0/usb2/2-1/2-1:1.0/host0/block/sdx"
	nvmeDisk = "sys/devices/pci0/0000:01:00.0/nvme/nvme0/nvme0n1"
)

func system(t *testing.T) *fakeSystem {
	f := newFakeSystem(t)
	f.write("sys/devices/pci0/usb2/2-1/speed", "10000\n")
	f.write(usbDisk+"/sdx1/partition", "1\n")
	f.link("sys/class/block/sdx1", usbDisk+"/sdx1")
	f.write(nvmeDisk+"/nvme0n1p8/partition", "8\n")
	// „device“ zeigt beim echten Kern auf den Controller.
	f.link(nvmeDisk+"/device", "sys/devices/pci0/0000:01:00.0/nvme/nvme0")
	f.write("sys/devices/pci0/0000:01:00.0/nvme/nvme0/hwmon3/temp1_input", "37850\n")
	f.link("sys/dev/block/259:8", nvmeDisk+"/nvme0n1p8")
	f.write("mountinfo", "20 1 0:40 / / rw - overlay overlay rw\n"+
		"31 20 0:52 / /platten/usb ro,relatime - btrfs /dev/sdx1 rw\n"+
		"32 20 259:8 /x /platten/system\\040platte ro - ext4 /dev/root rw\n")
	return f
}

const usbReport = `{
  "serial_number": "GEHEIM",
  "smart_status": {"passed": true},
  "temperature": {"current": 36},
  "power_on_time": {"hours": 1234},
  "endurance_used": {"current_percent": 7},
  "ata_smart_attributes": {"table": [
    {"id": 5, "raw": {"value": 8}},
    {"id": 197, "raw": {"value": 2}}
  ]}
}`

func TestUSBPlatteMitMesswerten(t *testing.T) {
	f := system(t)
	f.write("werte/sdx.json", usbReport)
	stamp := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(f.Dir, "sdx.json"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	got := f.Read("/platten/usb")
	if got.Connection != USB || got.SpeedMbit != 10000 {
		t.Errorf("Anschluss: %q %d", got.Connection, got.SpeedMbit)
	}
	if got.Healthy == nil || !*got.Healthy || got.Temperature == nil || *got.Temperature != 36 {
		t.Errorf("Zustand/Temperatur: %+v", got)
	}
	if got.Hours == nil || *got.Hours != 1234 || got.WearPercent == nil || *got.WearPercent != 7 {
		t.Errorf("Stunden/Abnutzung: %+v", got)
	}
	if got.Reallocated != 8 || got.Pending != 2 || !got.Measured.Equal(stamp) {
		t.Errorf("Sektoren/Zeit: %+v", got)
	}
}

func TestNVMeOhneMesswerteNutztKernTemperatur(t *testing.T) {
	got := system(t).Read("/platten/system platte")
	if got.Connection != NVMe || got.Temperature == nil || *got.Temperature != 38 {
		t.Errorf("%+v", got)
	}
	if got.Healthy != nil || !got.Measured.IsZero() || got.Empty() {
		t.Errorf("%+v", got)
	}
}

func TestUnbekannteOderKaputteAngaben(t *testing.T) {
	f := system(t)
	if got := f.Read("/platten/gibtsnicht"); !got.Empty() {
		t.Errorf("unbekannter Einhängepunkt: %+v", got)
	}
	f.write("werte/sdx.json", "{kaputt")
	if got := f.Read("/platten/usb"); got.Connection != USB || got.Temperature != nil || !got.Measured.IsZero() {
		t.Errorf("kaputte Datei: %+v", got)
	}
	// Ein Verweis im Messwerte-Ordner wird nicht verfolgt.
	f.write("anderswo.json", usbReport)
	if err := os.Remove(filepath.Join(f.Dir, "sdx.json")); err != nil {
		t.Fatal(err)
	}
	f.link("werte/sdx.json", "anderswo.json")
	if got := f.Read("/platten/usb"); got.Temperature != nil {
		t.Errorf("Verweis: %+v", got)
	}
}

func TestAelteresSmartctlUndGescheiterteMessung(t *testing.T) {
	f := system(t)
	f.write("werte/sdx.json", `{"nvme_smart_health_information_log": {"percentage_used": 12}}`)
	if got := f.Read("/platten/usb"); got.WearPercent == nil || *got.WearPercent != 12 || got.Measured.IsZero() {
		t.Errorf("Abnutzung ohne endurance_used: %+v", got)
	}
	f.write("werte/sdx.json", `{"messung_gescheitert": true}`)
	if got := f.Read("/platten/usb"); !got.Failed || got.Healthy != nil || !got.Measured.IsZero() {
		t.Errorf("gescheiterte Messung: %+v", got)
	}
}
