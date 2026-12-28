package agent

import (
	"fmt"
	"syscall"
	"unsafe"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const approvalKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

var loginRegistry = loginStore{readLogin, writeLogin}

func readLogin() (string, error) {
	var key syscall.Handle
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(runKey), 0, syscall.KEY_QUERY_VALUE, &key)
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer syscall.RegCloseKey(key)
	var buf [1024]uint16
	var typ uint32
	n := uint32(unsafe.Sizeof(buf))
	e = syscall.RegQueryValueEx(key, wide("PrismRGB"), nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n)
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if typ != syscall.REG_SZ {
		return "", fmt.Errorf("Type d’entrée PrismRGB inattendu.")
	}
	return syscall.UTF16ToString(buf[:]), nil
}
func writeLogin(line string) error {
	dll := syscall.NewLazyDLL("advapi32.dll")
	var key syscall.Handle
	rc, _, _ := dll.NewProc("RegCreateKeyExW").Call(syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(wide(runKey))), 0, 0, 0, syscall.KEY_SET_VALUE, 0, uintptr(unsafe.Pointer(&key)), 0)
	if rc != 0 {
		return syscall.Errno(rc)
	}
	defer syscall.RegCloseKey(key)
	name := wide("PrismRGB")
	if line == "" {
		rc, _, _ = dll.NewProc("RegDeleteValueW").Call(uintptr(key), uintptr(unsafe.Pointer(name)))
		if rc == uintptr(syscall.ERROR_FILE_NOT_FOUND) {
			return nil
		}
	} else {
		v, e := syscall.UTF16FromString(line)
		if e != nil {
			return e
		}
		rc, _, _ = dll.NewProc("RegSetValueExW").Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
	}
	if rc != 0 {
		return syscall.Errno(rc)
	}
	return nil
}

// Best-effort indication only. Never change Windows' application approval.
func disabledByOS() bool {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(approvalKey), 0, syscall.KEY_QUERY_VALUE, &key) != nil {
		return false
	}
	defer syscall.RegCloseKey(key)
	var b [64]byte
	n := uint32(len(b))
	var typ uint32
	return syscall.RegQueryValueEx(key, wide("PrismRGB"), nil, &typ, &b[0], &n) == nil && typ == syscall.REG_BINARY && n >= 4 && (le.Uint32(b[:]) == 3 || le.Uint32(b[:]) == 7)
}
func startupSettings() {
	shell.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(wide("ms-settings:startupapps"))), 0, 0, 1)
}
