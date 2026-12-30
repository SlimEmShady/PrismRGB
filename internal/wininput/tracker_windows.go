package wininput

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type source struct {
	key, name string
	when      int64
}

// Tracker is owned by the Windows message thread. It reads only the device
// header, never keystrokes or mouse coordinates.
type Tracker map[uintptr]source

func New() Tracker                            { return make(Tracker) }
func (sources Tracker) Remove(handle uintptr) { delete(sources, handle) }

var user = syscall.NewLazyDLL("user32.dll")
var info = user.NewProc("GetRawInputDeviceInfoW")
var raw = user.NewProc("GetRawInputData")

func (sources Tracker) Input(lp uintptr, id func(string) string, activity func(string, string)) {
	var h struct {
		Kind, Size    uint32
		Handle, Param uintptr
	}
	n := uint32(unsafe.Sizeof(h))
	v, _, _ := raw.Call(lp, 0x10000005, uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&n)), uintptr(n))
	if v != unsafe.Sizeof(h) || h.Kind > 1 {
		return
	}
	now := time.Now().UnixMilli()
	entry := sources[h.Handle]
	if now-entry.when < 50 {
		return
	}
	kind := []string{"Souris", "Clavier"}[h.Kind]
	if entry.key == "" {
		var buf [1024]uint16
		length := uint32(len(buf))
		info.Call(h.Handle, 0x20000007, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&length)))
		path := syscall.UTF16ToString(buf[:])
		if path == "" {
			path = fmt.Sprint(h.Handle)
		}
		entry.key = id(kind + path)
		parts := strings.Split(path, "#")
		if len(parts) > 1 {
			path = parts[1]
		}
		entry.name = kind + " • " + path + " • " + entry.key[:4]
	}
	entry.when = now
	sources[h.Handle] = entry
	activity(entry.key, entry.name)
	activity(kind, kind)
	activity("Tous", "Tous")
}
