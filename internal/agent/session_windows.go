package agent

import (
	"syscall"
	"unsafe"
)

var wts = syscall.NewLazyDLL("wtsapi32.dll")
var querySession = wts.NewProc("WTSQuerySessionInformationW")
var freeSession = wts.NewProc("WTSFreeMemory")

// Prefix of WTSINFOEXW on Windows x64. Level 1 is an 8-byte aligned union.
type sessionInfo struct {
	Level, _                uint32
	SessionID, State, Flags uint32
}

// Use WTS notifications first. Polling on the existing tray timer catches
// unlock after standby even if registration failed during early logon.
func checkSession() bool {
	const currentSession, infoEx = 0xffffffff, 25
	var info *sessionInfo
	var size uint32
	ok, _, _ := querySession.Call(0, currentSession, infoEx, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || info == nil {
		return false
	}
	defer freeSession.Call(uintptr(unsafe.Pointer(info)))
	if uintptr(size) < unsafe.Sizeof(*info) || info.Level != 1 || info.Flags > 1 {
		return false
	}
	return setLocked(info.Flags == 0)
}
