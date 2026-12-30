package agent

import (
	"time"

	"prism/internal/logitech"
)

func newMouseDriver() *logitech.Driver {
	return logitech.NewDriver(&hidAccess, openMouse, func(status string) {
		mu.Lock()
		if s.MouseStatus != status {
			s.MouseStatus = status
			changed()
		}
		mu.Unlock()
	})
}

var mouse = newMouseDriver()

// This device has no SDK index. It must always follow the SDK inventory.
func localMouse() Device {
	return Device{ID: id("hidpp:g502-x-plus"), Name: "G502 X PLUS", Kind: 6,
		Shape: "Souris", Direct: true, G502: true, LocalHID: true, Count: 8,
		Points: make([][2]float64, 8), Zones: []Zone{{"LIGHTSYNC", 8, 8, 8}}}
}

var searchMouse = make(chan struct{}, 1)

// Discovery only reads the Logitech identity. Control and profile checks
// remain in the lighting worker and only run after explicit opt-in.
func findMouse() bool {
	hidAccess.Lock()
	defer hidAccess.Unlock()
	l, e := openMouse(mouse.Stopping)
	if e != nil {
		return false
	}
	l.Release()
	return true
}

type mouseDiscovery struct {
	result   chan bool
	next     time.Time
	attempts int
}

func (d *mouseDiscovery) request() {
	if d.result == nil {
		d.next = time.Time{}
		d.attempts = 0
	}
}

// Called with mu held by the sole SDK writer. No USB I/O on the render thread.
func (d *mouseDiscovery) poll(now time.Time, probe func() bool) bool {
	if d.result != nil {
		select {
		case found := <-d.result:
			d.result = nil
			s.MouseSearching = false
			if found {
				s.MouseSearch = "G502 X PLUS détectée directement via HID++."
				return true
			}
			s.MouseSearch = "G502 X PLUS sans réponse. Réveille la souris et relance la recherche HID++."
			d.next = now.Add(20 * time.Second)
		default:
		}
		return false
	}
	if s.Scanning || s.Locked || s.Reading || now.Before(stableAfter) || now.Before(d.next) || d.attempts >= 3 {
		return false
	}
	d.attempts++
	s.MouseSearching = true
	s.MouseSearch = "Recherche de la G502 X PLUS via HID++…"
	d.result = make(chan bool, 1)
	go func(out chan bool) { out <- probe() }(d.result)
	return false
}

func hasG502(devices []Device) bool {
	for _, d := range devices {
		if d.G502 {
			return true
		}
	}
	return false
}

// One logical mapping for one G502, regardless of inventory source.
// Preserve SDK identity for inventory comparisons. Do not infer identity
// from shapes or adopt another mouse's settings.
func syncMouseMapping(maps map[string]Mapping, d Device, saving bool) {
	if !d.G502 || d.LocalHID || !d.Direct {
		return
	}
	key := localMouse().ID
	if local, ok := maps[key]; ok && !saving {
		maps[d.ID] = local
	} else if current, ok := maps[d.ID]; ok {
		maps[key] = current
	}
}
