package agent

import (
	"net"

	"os"
	"os/exec"
	"path/filepath"
	"prism/internal/companion"
	"sync"
	"time"
)

var rgbExe = "OpenRGB/OpenRGB.exe"

const endpoint = "127.0.0.1:6742"

var launching sync.Mutex
var child *exec.Cmd

func notice(x string) { mu.Lock(); s.Notice = x; mu.Unlock() }

// SDK transport stays on loopback. Default launch uses the same Qt GUI
// and per-user settings as a double click on OpenRGB.exe.
func serverArgs(mode string) []string {
	if mode == "external" {
		return nil
	}
	args := []string{"--server", "--server-host", "127.0.0.1", "--server-port", "6742", "--noautoconnect"}
	if mode == "portable" {
		return append(args, "--localconfig")
	}
	return append(args, "--gui", "--startminimized")
}
func launchServer(silent bool) {

	for attempt := 0; attempt < 3; attempt++ {
		connectLocal(false)
		if !silent || attempt == 2 {
			return
		}
		time.Sleep(time.Duration(15*(attempt+1)) * time.Second)
		mu.Lock()
		stop := s.Online || s.WaitingSDK || !s.Ready || s.Config.OpenRGBMode == "external"
		mu.Unlock()
		if stop {
			return
		}
		launching.Lock()
		running := child != nil
		launching.Unlock()
		if running {
			return
		}
	}
}
func connect() { connectLocal(true) }
func connectLocal(manual bool) {
	if !launching.TryLock() {
		return
	}
	defer launching.Unlock()
	mu.Lock()
	mode, online := s.Config.OpenRGBMode, s.Online
	if s.Integration.Service {
		mode = "external"
	}
	mu.Unlock()
	if online {
		return
	}
	if c, e := net.DialTimeout("tcp", endpoint, time.Second); e == nil {
		c.Close()
		if manual {
			refresh()
		}
		return
	}
	if child != nil {
		return
	}
	// An OpenRGB process without an SDK listener may still own the USB device.
	// Never spawn another controller in this case.
	if deferLaunch(mode) {
		return
	}
	if path := installedRGB(); path != "" {
		rgbExe = path
	}
	if _, e := os.Stat(rgbExe); e != nil {
		if !manual {
			return
		}
		go manage("install")
		return
	}
	path, e := filepath.Abs(rgbExe)
	if e != nil {
		notice(e.Error())
		return
	}
	cmd := exec.Command(path, serverArgs(mode)...)
	cmd.Dir = filepath.Dir(path)
	if mode == "portable" {
		hide(cmd)
	}
	mu.Lock()
	if s.Online || mode != s.Config.OpenRGBMode {
		mu.Unlock()
		return
	}
	s.Ready = true
	s.Notice = ""
	if e = cmd.Start(); e != nil {
		s.Notice = e.Error()
		mu.Unlock()
		return
	}
	child = cmd
	s.ServerOrigin = "desktop"
	if mode == "portable" {
		s.ServerOrigin = "portable"
	}
	s.WaitingSDK = false
	mu.Unlock()
	go func() {
		err := cmd.Wait()
		launching.Lock()
		if child == cmd {
			child = nil
			mu.Lock()
			s.ServerOrigin = ""
			if err != nil {
				s.Notice = "OpenRGB arrêté · " + err.Error()
			}
			mu.Unlock()
		}
		launching.Unlock()
	}()
}
func deferLaunch(mode string) bool {
	running, err := openRGBRunning()
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		s.Notice = "Impossible de vérifier les instances OpenRGB. Ouvre OpenRGB et active son serveur SDK."
		return true
	}
	s.WaitingSDK = running && !s.Online
	return running || mode == "external" || s.Online
}
func quit(reason string) {
	companion.Log("quit " + reason)
	if !s.Demo {
		mouse.stop()
	}
	closeUI()
	removeIcons()
	if launching.TryLock() {
		if child != nil {
			child.Process.Kill()
		}
	}
	os.Exit(0)
}
