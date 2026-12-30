package agent

import (
	"encoding/binary"
	"unsafe"

	"syscall"
)

func prompt(message string, ask bool) bool {
	flags := uintptr(0x10040)
	if ask {
		flags = 0x10134
	}
	result, _, _ := u("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(message))), uintptr(unsafe.Pointer(wide("PrismRGB "+version))), flags)
	return result == 6
}

// Resolve the owner of the actual loopback listener. Never accept a destination from HTTP.
func runningPath() string {
	var size uint32
	table := syscall.NewLazyDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")
	table.Call(0, uintptr(unsafe.Pointer(&size)), 0, 2, 3, 0)
	if size < 4 || size > 16<<20 {
		return ""
	}
	buf := make([]byte, size)
	rc, _, _ := table.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, 2, 3, 0)
	if rc != 0 {
		return ""
	}
	for r := buf[4:]; len(r) >= 24; r = r[24:] {
		if le.Uint32(r[4:]) != 0x0100007f || binary.BigEndian.Uint16(r[8:]) != 17841 {
			continue
		}
		h, _, _ := kernel.NewProc("OpenProcess").Call(0x1000, 0, uintptr(le.Uint32(r[20:])))
		if h == 0 {
			return ""
		}
		defer kernel.NewProc("CloseHandle").Call(h)
		var name [32768]uint16
		n := uint32(len(name))
		ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(h, 0, uintptr(unsafe.Pointer(&name)), uintptr(unsafe.Pointer(&n)))
		if ok != 0 {
			return syscall.UTF16ToString(name[:])
		}
	}
	return ""
}
