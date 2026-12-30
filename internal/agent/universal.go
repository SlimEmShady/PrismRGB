package agent

import (
	"sync"
	"time"
)

func solidFrame(d Device, m Mapping, p Style, amount float64) []byte {
	b := append([]byte(nil), d.solid...)
	m.Shape = "Ruban"
	m.Width = 0
	m.Height = 0
	rgb := render(Device{Count: 1, Points: [][2]float64{{0, 0}}}, m, p, amount, 0)
	copy(b[len(b)-4:], rgb[6:])
	return b
}
func activityKind(d Device) string {
	if k := model(d.Name); k != "" {
		return k
	}
	switch d.Kind {
	case 5:
		return "Clavier"
	case 6:
		return "Souris"
	}
	return "Tous"
}
func hasModel(k string) bool {
	for _, d := range s.Devices {
		if model(d.Name) == k {
			return true
		}
	}
	return false
}

var refreshMu sync.Mutex
var pending *time.Timer

func scheduleRefresh() {
	refreshMu.Lock()
	defer refreshMu.Unlock()
	if pending != nil {
		pending.Stop()
	}
	pending = time.AfterFunc(2500*time.Millisecond, signalUSB)
}

type levelProvider func() (map[string]Battery, error)

var systemProvider levelProvider = readWindowsLevels
var lastWindows time.Time

func startWindows() {
	s.WindowsBusy = true
	lastWindows = time.Now()
	go func() {
		levels, e := systemProvider()
		mu.Lock()
		defer mu.Unlock()
		s.WindowsBusy = false
		changed()
		s.WindowsError = ""
		if !s.Config.WindowsPower {
			return
		}
		if e != nil {
			s.WindowsError = "Lecture Windows indisponible."
			return
		}
		s.WindowsLevels = levels
		if len(levels) == 0 {
			s.WindowsError = "Aucun niveau de charge publié par Windows."
		}
	}()
}
func windowsLoop() {
	for range time.Tick(5 * time.Second) {
		mu.Lock()
		if !s.Config.WindowsPower {
			s.WindowsLevels = nil
			s.WindowsError = ""
		} else if !s.Locked && !s.WindowsBusy && time.Since(lastWindows) >= 5*time.Minute {
			startWindows()
		}
		mu.Unlock()
	}
}
