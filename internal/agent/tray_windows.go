package agent

import (
	"fmt"
	"sort"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var levels [10]trayIcon
var tips [10]string
var taskbarCreated uintptr
var trayMu sync.Mutex
var lastTrayCheck time.Time

func removeIcons() {
	trayMu.Lock()
	defer trayMu.Unlock()
	if icon.Window != 0 {
		notify.Call(2, uintptr(unsafe.Pointer(&icon)))
	}
	for i := range levels {
		if levels[i].Window != 0 {
			notify.Call(2, uintptr(unsafe.Pointer(&levels[i])))
		}
	}
}
func refreshLevels(recreate bool) {
	mu.Lock()
	var samples [10]Battery
	var names [10]string
	kinds := [10]string{"Clavier", "Souris"}
	now := time.Now().UnixMilli()
	if !s.Config.HideLevels {
		for i, k := range kinds[:2] {
			if !s.Config.NoBattery && hasModel(k) {
				samples[i] = s.Batteries[k]
				names[i] = []string{"G915", "G502 X"}[i]
			}
		}
		if s.Config.WindowsPower {
			var ids []string
			for k, b := range s.WindowsLevels {
				if now-b.At < 900000 {
					ids = append(ids, k)
				}
			}
			sort.Strings(ids)
			for j, k := range ids[:min(8, len(ids))] {
				i := j + 2
				samples[i] = s.WindowsLevels[k]
				names[i] = samples[i].Name
				kinds[i] = "Windows"
			}
		}
	}
	mu.Unlock()
	// Shell calls can re-enter the window procedure while Explorer restarts.
	if !trayMu.TryLock() {
		return
	}
	defer trayMu.Unlock()
	if recreate && icon.Window != 0 {
		publishIcon(&icon)
	}

	for i, kind := range kinds {
		item := &levels[i]
		if names[i] == "" {
			if item.Window != 0 {
				notify.Call(2, uintptr(unsafe.Pointer(item)))
				*item = trayIcon{}
				tips[i] = ""
			}
			continue
		}
		b := samples[i]
		name := names[i]
		tip := kind + " · " + name + " · Niveau indisponible"
		if v := display(b, now); v != "–" {
			tip = fmt.Sprintf("%s · %s · %s %% · %s", kind, name, v, time.UnixMilli(b.At).Local().Format("15:04"))
			if b.Charging {
				tip += " · En charge"
			}
		}
		if tips[i] == tip && !recreate {
			continue
		}
		data := badge(kind, b, now)
		ico, _, _ := u("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 1, 0x30000, 32, 32, 0)
		if ico == 0 {
			continue
		}
		*item = trayIcon{Size: 976, Window: icon.Window, ID: uint32(i + 2), Flags: 7, Message: 0x805, Icon: ico}
		copy(item.Tip[:len(item.Tip)-1], syscall.StringToUTF16(tip))
		if publishIcon(item) {
			tips[i] = tip
		} else {
			*item = trayIcon{}
			tips[i] = ""
		}
		u("DestroyIcon").Call(ico)
	}
}

// NIM_ADD alone fails for icons that survived a lock or sleep.
func publishIcon(item *trayIcon) bool {
	ok, _, _ := notify.Call(1, uintptr(unsafe.Pointer(item)))
	if ok == 0 {
		ok, _, _ = notify.Call(0, uintptr(unsafe.Pointer(item)))
	}
	return ok != 0
}
