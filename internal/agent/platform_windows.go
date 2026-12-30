package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"prism/internal/companion"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")

func u(name string) *syscall.LazyProc { return user.NewProc(name) }
func wide(v string) *uint16           { b, _ := syscall.UTF16PtrFromString(v); return b }
func hide(cmd *exec.Cmd)              { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func foreground() string {
	h, _, _ := u("GetForegroundWindow").Call()
	var pid uint32
	u("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	p, _, _ := kernel.NewProc("OpenProcess").Call(0x1000, 0, uintptr(pid))
	if p == 0 {
		return ""
	}
	defer kernel.NewProc("CloseHandle").Call(p)
	var name [1024]uint16
	n := uint32(len(name))
	ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(p, 0, uintptr(unsafe.Pointer(&name)), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return ""
	}
	return filepath.Base(syscall.UTF16ToString(name[:]))
}

type windowClass struct {
	Style                               uint32
	Proc                                uintptr
	ClsExtra, WndExtra                  int32
	Instance, Icon, Cursor, Brush, Menu uintptr
	Name                                *uint16
}
type trayIcon struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	Rest               [800]byte
}

var icon trayIcon
var notify = shell.NewProc("Shell_NotifyIconW")

type source struct {
	key, name string
	when      int64
}

var sources = map[uintptr]source{}
var raw = u("GetRawInputData")

func input(lp uintptr) {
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
		u("GetRawInputDeviceInfoW").Call(h.Handle, 0x20000007, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&length)))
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
func wnd(hwnd, msg, w, l uintptr) uintptr {
	if taskbarCreated != 0 && msg == taskbarCreated {
		refreshLevels(true)
		return 0
	}
	switch msg {
	case 0x113:
		// Reconcile missed session messages and retry shell registration.
		changed := checkSession()
		repair := changed || time.Since(lastTrayCheck) >= 30*time.Second
		if repair {
			lastTrayCheck = time.Now()
		}
		refreshLevels(repair)
		return 0
	case 0xff:
		input(l)
	case 0xfe:
		delete(sources, l)
		scheduleRefresh()
	case 0x2b1:
		if w == 7 || w == 8 {
			setLocked(w == 7)
			if w == 8 {
				lastTrayCheck = time.Time{}
			}
		}
	case 0x219:
		if w == 7 || w == 0x8000 || w == 0x8004 {
			scheduleRefresh()
		}
	case 0x218: // WM_POWERBROADCAST
		if w == 0x8013 { // PBT_POWERSETTINGCHANGE: only session display status is registered.
			companion.Log("display-change")
			lastTrayCheck = time.Time{}
			return 1
		}
		if w == 4 {
			companion.Log("suspend")
		}
		if w == 18 || w == 7 {
			companion.Log("resume")
			lastTrayCheck = time.Time{}
			scheduleResume()
		}
	case 0x312:
		mu.Lock()
		c := s.Config
		c.On = !c.On
		if e := save(c); e != nil {
			s.Notice = e.Error()
		}
		mu.Unlock()
	case 0x805:
		if l == 0x202 {
			go browser()
		}
		if l == 0x205 {
			menu, _, _ := u("CreatePopupMenu").Call()
			for i, label := range []string{"Ouvrir PrismRGB", "Allumer / éteindre", "Quitter"} {
				u("AppendMenuW").Call(menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(wide(label))))
			}
			var xy [2]int32
			u("GetCursorPos").Call(uintptr(unsafe.Pointer(&xy)))
			u("SetForegroundWindow").Call(hwnd)
			choice, _, _ := u("TrackPopupMenu").Call(menu, 0x102, uintptr(xy[0]), uintptr(xy[1]), 0, hwnd, 0)
			u("DestroyMenu").Call(menu)
			switch choice {
			case 1:
				go browser()
			case 2:
				u("PostMessageW").Call(hwnd, 0x312, 0, 0)
			case 3:
				go quit("tray")
			}
		}
	case 0x16: // WM_ENDSESSION
		if w != 0 {
			companion.Log("session-ending")
		}
	case 0x10: // WM_CLOSE
		go quit("window-close")
		return 0
	}
	v, _, _ := u("DefWindowProcW").Call(hwnd, msg, w, l)
	return v
}
func platform() {
	// Keep the last fatal runtime trace locally, even for the windowless build.
	if f, err := os.OpenFile("crash.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		if st, err := f.Stat(); err == nil && st.Size() > 1<<20 {
			_ = f.Truncate(0)
		}
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
	go func() {
		runtime.LockOSThread()
		inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		name := wide("PrismRGB")
		wc := windowClass{Proc: syscall.NewCallback(wnd), Instance: inst, Name: name}
		u("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
		h, _, _ := u("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, 0, inst, 0)
		if h == 0 {
			notice("Fenêtre Windows indisponible")
			return
		}
		type rid struct {
			Page, Usage uint16
			Flags       uint32
			Target      uintptr
		}
		list := [2]rid{{1, 6, 0x2100, h}, {1, 2, 0x2100, h}}
		if ok, _, _ := u("RegisterRawInputDevices").Call(uintptr(unsafe.Pointer(&list)), 2, unsafe.Sizeof(list[0])); ok == 0 {
			notice("Raw Input indisponible")
		}
		wts.NewProc("WTSRegisterSessionNotification").Call(h, 0)
		// GUID_SESSION_DISPLAY_STATUS. A screen transition is neither a
		// session lock nor a suspend. It must not reset the SDK or stop the agent.
		displayStatus := syscall.GUID{Data1: 0x2b84c20e, Data2: 0xad23, Data3: 0x4ddf, Data4: [8]byte{0x93, 0xdb, 0x05, 0xff, 0xbd, 0x7e, 0xfc, 0xa5}}
		sub, _, _ := u("RegisterPowerSettingNotification").Call(h, uintptr(unsafe.Pointer(&displayStatus)), 0)
		if sub != 0 {
			defer u("UnregisterPowerSettingNotification").Call(sub)
		}
		checkSession()
		u("RegisterHotKey").Call(h, 1, 0x4003, 0x4c)
		ico, _, _ := u("LoadIconW").Call(inst, 1)
		if ico == 0 {
			ico, _, _ = u("LoadIconW").Call(0, 32512)
		}
		taskbarCreated, _, _ = u("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
		trayMu.Lock()
		icon = trayIcon{Size: 976, Window: h, ID: 1, Flags: 7, Message: 0x805, Icon: ico}
		copy(icon.Tip[:], syscall.StringToUTF16("PrismRGB"))
		notify.Call(0, uintptr(unsafe.Pointer(&icon)))
		trayMu.Unlock()
		refreshLevels(false)
		u("SetTimer").Call(h, 1, 3000, 0)

		// Keep the pointer conversion at the call site so Go keeps the
		// buffer stable across reentrant Windows callbacks, including on wake.
		var msg [8]uintptr
		for {
			v, _, _ := u("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(v) <= 0 {
				companion.Log("window-loop-ended")
				return
			}
			u("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
}

// Report only known application labels, on explicit request. No process control.
func rgbApps() string {
	snapshot, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return "Liste des applications indisponible."
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	seen := map[string]bool{}
	names := []string{}
	servers := 0
	for e = syscall.Process32First(snapshot, &entry); e == nil; e = syscall.Process32Next(snapshot, &entry) {
		exe := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		label := ""
		switch exe {
		case "openrgb.exe":
			servers++
			if servers > 1 {
				label = "Plusieurs instances OpenRGB"
			}
		case "signalrgb.exe", "signalrgblauncher.exe":
			label = "SignalRGB"
		case "rgbfusion.exe", "rgbfusion2.exe", "rgbfusiondaemon.exe":
			label = "RGB Fusion"
		case "gcc.exe", "gigabytecontrolcenter.exe":
			label = "Gigabyte Control Center"
		case "lightingservice.exe":
			label = "LightingService"
		case "icue.exe":
			label = "iCUE"
		}
		if label != "" && !seen[label] {
			seen[label] = true
			names = append(names, label)
		}
	}
	if len(names) == 0 {
		return "Aucune autre application reconnue dans la liste vérifiée."
	}
	return "Applications repérées · " + strings.Join(names, ", ") + ". Vérifie si elles pilotent aussi la carte mère."
}

func openRGBRunning() (bool, error) {
	snapshot, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false, e
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e = syscall.Process32First(snapshot, &entry); e == nil; e = syscall.Process32Next(snapshot, &entry) {
		if strings.EqualFold(syscall.UTF16ToString(entry.ExeFile[:]), "OpenRGB.exe") {
			return true, nil
		}
	}
	if e != syscall.ERROR_NO_MORE_FILES {
		return false, e
	}
	return false, nil
}
