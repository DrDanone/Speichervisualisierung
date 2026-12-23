//go:build linux && (amd64 || arm64)

package rights

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"
)

// Die Sperre lässt sich nicht wieder abschalten; sie läuft deshalb in einem
// eigenen Testprozess.
func TestSperreWeistOpenByHandleAtAb(t *testing.T) {
	if os.Getenv("SPERRE_PROBE") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestSperreWeistOpenByHandleAtAb$", "-test.v")
		cmd.Env = append(os.Environ(), "SPERRE_PROBE=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Testprozess: %v\n%s", err, out)
		}
		return
	}

	// Ein Aufruf auf einem anderen Thread, der schon vor der Sperre läuft:
	// Sie muss auch dort gelten.
	probe := make(chan struct{})
	result := make(chan syscall.Errno)
	go func() {
		runtime.LockOSThread()
		probe <- struct{}{}
		<-probe
		_, _, errno := syscall.Syscall(sysOpenByHandleAt, ^uintptr(0), 0, 0)
		result <- errno
	}()
	<-probe
	if err := lockDown(); err != nil {
		t.Fatal(err)
	}
	probe <- struct{}{}
	if errno := <-result; errno != syscall.ENOSYS {
		t.Errorf("open_by_handle_at: %v, erwartet ENOSYS (gesperrt)", errno)
	}
	if _, err := os.ReadDir("."); err != nil {
		t.Errorf("Lesen muss weiter gehen: %v", err)
	}
}
