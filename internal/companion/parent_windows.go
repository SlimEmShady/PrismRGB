package companion

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Match the actual parent in this installation, never a PID from the web UI.
// Keep its handle open across FindProcess so the PID cannot be recycled.
func Parent(expected string) *os.Process {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	pid := os.Getppid()
	if pid <= 0 {
		return nil
	}
	const queryLimited = 0x1000
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE|queryLimited, false, uint32(pid))
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(h)
	var buf [32768]uint16
	n := uint32(len(buf))
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || !strings.EqualFold(syscall.UTF16ToString(buf[:]), filepath.Join(filepath.Dir(exe), expected)) {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return nil
	}
	status, err := syscall.WaitForSingleObject(h, 0)
	if err != nil || status != syscall.WAIT_TIMEOUT {
		_ = p.Release()
		return nil
	}
	return p
}
