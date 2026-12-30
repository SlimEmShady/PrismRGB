package agent

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	rescan      = make(chan struct{}, 1)
	hidAccess   sync.Mutex
	stableAfter time.Time
	nextScan    time.Time
)

// Called from the sole SDK writer. Drain any pending HID++ request before
// asking the server to enumerate its devices. The next session uses v0 again.
func (c sdk) requestRescan() error {
	v, e := c.Ask(0, 40, word(5))
	if e != nil {
		return e
	}
	if len(v) != 4 || le.Uint32(v) < 5 {
		return fmt.Errorf("La redétection nécessite OpenRGB SDK 5 ou ultérieur. Réveille le clavier puis redémarre OpenRGB.")
	}
	return c.Send(0, 140, nil)
}
func (c sdk) recoverDevices() error {
	mu.Lock()
	s.Online = false
	s.Status = "Détection OpenRGB…"
	s.Until = 0
	mu.Unlock()
	hidAccess.Lock()
	e := c.requestRescan()
	if e == nil {
		time.Sleep(3500 * time.Millisecond)
	}
	hidAccess.Unlock()
	mu.Lock()
	s.Scanning = false
	stableAfter = time.Now().Add(5 * time.Second)
	if e != nil {
		s.ScanResult = e.Error()
	} else {
		s.ScanResult = "Relecture du matériel…"
	}
	mu.Unlock()
	return nil
}
func batteryAllowed(now time.Time) bool { return scanBlock(now) == "" }

var triedRecovery bool

// Called with mu held. Old profiles only stored the mouse shape and wireless flag.
func missingInput() string {
	keyboard, mouse := false, false
	for _, m := range s.Config.Maps {
		if !m.Enabled {
			continue
		}
		keyboard = keyboard || m.KeyLayout > 0
		mouse = mouse || (m.Shape == "Souris" && m.Wireless)
	}
	for _, d := range s.Devices {
		if is915(d) {
			keyboard = false
		}
		if model(d.Name) == "Souris" || (d.Kind == 6 && s.Config.Maps[d.ID].Wireless) {
			mouse = false
		}
	}
	if keyboard && mouse {
		return "Clavier et souris"
	}
	if keyboard {
		return "Clavier"
	}
	if mouse {
		return "Souris"
	}
	return ""
}

// A mouse receiver may also expose a keyboard HID interface. For a global
// rescan with an ARGB controller, require a recent Logitech keyboard report
// or a keyboard source explicitly associated with the saved G915.
func keyboardWake(now time.Time) bool {
	age := now.UnixMilli() - s.Inputs["Clavier"].At
	if s.Inputs["Clavier"].At <= 0 || age < 0 || age > 30000 || hasModel("Clavier") {
		return false
	}
	board := false
	for _, d := range s.Devices {
		board = board || isBoard(d)
	}
	for _, m := range s.Config.Maps {
		if !m.Enabled || m.KeyLayout == 0 {
			continue
		}
		if !board {
			return true
		}
		for id, in := range s.Inputs {
			if len(id) != 12 || !strings.HasPrefix(in.Name, "Clavier • ") || now.UnixMilli()-in.At > 30000 {
				continue
			}
			if id == m.Source || (!m.Strict || len(m.Source) != 12) && strings.Contains(strings.ToUpper(in.Name), "VID_046D") {
				return true
			}
		}
	}
	return false
}

func recoverMissing(now time.Time) bool {
	if triedRecovery || s.Demo || s.Locked || s.Scanning || s.Reading || !s.Online || now.Before(nextScan) || now.Before(stableAfter) || now.Sub(start) < 20*time.Second || now.UnixMilli() < s.Until || !keyboardWake(now) {
		return false
	}
	select {
	case rescan <- struct{}{}:
		triedRecovery = true
		s.AutoScan = true
		s.Scanning = true
		nextScan = now.Add(15 * time.Second)
		s.ScanResult = "Clavier · nouvelle recherche automatique…"
		return true
	default:
		return false
	}
}

// A controller can reappear while the SDK writer is processing another
// event. Read the inventory before resorting to OpenRGB's global scan.
func (c sdk) handleRescan() error {
	mu.Lock()
	auto := s.AutoScan
	mu.Unlock()
	if !auto {
		return c.recoverDevices()
	}
	present, err := c.keyboardPresent()
	mu.Lock()
	cancel := err != nil || present || s.Locked || !keyboardWake(time.Now())
	if cancel {
		s.Scanning = false
		s.ScanResult = "Relecture du matériel…"
		if !present {
			triedRecovery = false
		}
	}
	mu.Unlock()
	if cancel {
		return err
	}
	return c.recoverDevices()
}

func (c sdk) keyboardPresent() (bool, error) {
	n, err := c.Count()
	if err != nil {
		return false, err
	}
	devices, err := c.inventory(n)
	if err != nil {
		return false, err
	}
	for _, d := range devices {
		if is915(d) {
			return true, nil
		}
	}
	return false, nil
}
