//go:build linux && (amd64 || arm64)

package rights

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	capVersion3 = 0x20080522

	prSetNoNewPrivs = 38

	seccompSetModeFilter = 1
	seccompFlagTsync     = 1
	seccompRetAllow      = 0x7fff0000
	seccompRetErrno      = 0x00050000

	// Stellen in der Beschreibung eines Systemaufrufs, die der Filter liest.
	offsetNr   = 0
	offsetArch = 4
)

type capHeader struct {
	version uint32
	pid     int32
}

type capData struct{ effective, permitted, inheritable uint32 }

// Restrict ist beim Start des Webservers aufzurufen. Danach kann das Programm
// sich keine weiteren Rechte mehr holen, und wenn die Startbeschreibung das
// Leserecht vergibt, ist es wirksam (readAll ist dann true). Klappt die
// Sperre nicht, gibt das Programm alle Zusatzrechte ab und meldet den Fehler:
// lieber weniger lesen als ungeschützt.
func Restrict() (readAll bool, err error) {
	header := capHeader{version: capVersion3}
	var data [2]capData
	if _, _, errno := syscall.RawSyscall(syscall.SYS_CAPGET,
		uintptr(unsafe.Pointer(&header)), uintptr(unsafe.Pointer(&data[0])), 0); errno != 0 {
		return false, fmt.Errorf("Rechte lesen: %w", errno)
	}
	if err := lockDown(); err != nil {
		return false, errors.Join(err, setCapabilities(0))
	}
	if data[0].permitted&(1<<capDacReadSearch) == 0 {
		return false, nil
	}
	if err := setCapabilities(1 << capDacReadSearch); err != nil {
		return false, err
	}
	return true, nil
}

// setCapabilities lässt allen Teilen des Programms genau diese Rechte.
func setCapabilities(mask uint32) error {
	header := capHeader{version: capVersion3}
	data := [2]capData{{effective: mask, permitted: mask}}
	// Rechte gelten je Thread; der Aufruf muss deshalb auf allen laufen.
	_, _, errno := syscall.AllThreadsSyscall(syscall.SYS_CAPSET,
		uintptr(unsafe.Pointer(&header)), uintptr(unsafe.Pointer(&data[0])), 0)
	runtime.KeepAlive(&header)
	runtime.KeepAlive(&data)
	if errno != 0 {
		return fmt.Errorf("Rechte setzen: %w", errno)
	}
	return nil
}

// lockDown verbietet neue Rechte und sperrt open_by_handle_at, für alle
// Threads und alles, was das Programm je starten würde.
func lockDown() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, _, errno := syscall.RawSyscall6(syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0, 0, 0, 0); errno != 0 {
		return fmt.Errorf("Neue Rechte verbieten: %w", errno)
	}
	filter := blockFilter()
	program := syscall.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}
	// TSYNC überträgt Filter und Verbot auf alle anderen Threads.
	thread, _, errno := syscall.RawSyscall(sysSeccomp, seccompSetModeFilter, seccompFlagTsync,
		uintptr(unsafe.Pointer(&program)))
	runtime.KeepAlive(filter)
	if errno != 0 {
		return fmt.Errorf("Sperre einrichten: %w", errno)
	}
	if thread != 0 {
		return fmt.Errorf("Sperre einrichten: Thread %d ließ sich nicht angleichen", thread)
	}
	return nil
}

// blockFilter lässt jeden Systemaufruf durch, nur open_by_handle_at nicht
// (Antwort „gibt es nicht“). Aufrufe in der Zählweise einer anderen
// Prozessorart werden ebenfalls abgewiesen, sonst ließe sich die Sperre so
// umgehen.
func blockFilter() []syscall.SockFilter {
	load := func(offset uint32) syscall.SockFilter {
		return syscall.SockFilter{Code: syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS, K: offset}
	}
	jump := func(op uint16, k uint32, ifTrue, ifFalse uint8) syscall.SockFilter {
		return syscall.SockFilter{Code: syscall.BPF_JMP | op | syscall.BPF_K, Jt: ifTrue, Jf: ifFalse, K: k}
	}
	ret := func(k uint32) syscall.SockFilter {
		return syscall.SockFilter{Code: syscall.BPF_RET | syscall.BPF_K, K: k}
	}
	// Die Sprungweiten zählen die übersprungenen Zeilen.
	return []syscall.SockFilter{
		load(offsetArch),
		jump(syscall.BPF_JEQ, auditArch, 0, 4), // fremde Art: abweisen
		load(offsetNr),
		jump(syscall.BPF_JGE, 0x40000000, 2, 0), // Zählweise „x32“: abweisen
		jump(syscall.BPF_JEQ, sysOpenByHandleAt, 1, 0),
		ret(seccompRetAllow),
		ret(seccompRetErrno | uint32(syscall.ENOSYS)),
	}
}
