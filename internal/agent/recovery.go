package agent

import (
	"fmt"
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
	v, e := c.ask(0, 40, word(5))
	if e != nil {
		return e
	}
	if len(v) != 4 || le.Uint32(v) < 5 {
		return fmt.Errorf("La redétection nécessite OpenRGB SDK 5 ou ultérieur. Réveille le clavier puis redémarre OpenRGB.")
	}
	return c.send(0, 140, nil)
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
func recoverMissing(now time.Time) bool {
	if triedRecovery || s.Demo || s.Locked || s.Scanning || s.Reading || !s.Online || now.Before(nextScan) || now.Before(stableAfter) || now.Sub(start) < 20*time.Second {
		return false
	}
	// A global SDK rescan resets every controller, including active ARGB
	// headers. Never do this automatically for a mouse or with a board present.
	for _, d := range s.Devices {
		if isBoard(d) {
			return false
		}
	}
	missing := missingInput()
	if missing != "Clavier" {
		return false
	}
	at := s.Inputs["Clavier"].At
	if at <= 0 || now.UnixMilli()-at > 15000 {
		return false
	}
	select {
	case rescan <- struct{}{}:
		triedRecovery = true
		s.AutoScan = true
		s.Scanning = true
		nextScan = now.Add(15 * time.Second)
		s.ScanResult = missing + " · nouvelle recherche automatique…"
		return true
	default:
		return false
	}
}
