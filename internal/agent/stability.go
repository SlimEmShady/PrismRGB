package agent

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Only a recent handoff from this boot is relevant. The task has a two-minute
// execution limit. If it vanishes, let peripherals resume but hold board writes.
func bootPhase(raw string, now time.Time, uptime time.Duration) string {
	stamp, phase, ok := strings.Cut(raw, ",")
	ms, err := strconv.ParseInt(stamp, 10, 64)
	if !ok || err != nil {
		return ""
	}
	age := now.Sub(time.UnixMilli(ms))
	if age < -time.Second || age > uptime+time.Second || age > 5*time.Minute {
		return ""
	}
	switch phase {
	case "waiting":
		if age >= 125*time.Second {
			return "failed"
		}
	case "ready", "skipped", "failed":
	default:
		return ""
	}
	return phase
}

var inspectUSB = make(chan struct{}, 1)

func signalUSB() {
	select {
	case inspectUSB <- struct{}{}:
	default:
	}
}
func scheduleResume() {
	refreshMu.Lock()
	if resumeTimer != nil {
		resumeTimer.Stop()
	}
	resumeTimer = time.AfterFunc(2500*time.Millisecond, refresh)
	refreshMu.Unlock()
}

var resumeTimer *time.Timer

func sameControllers(a, b []Device) bool {
	if len(a) != len(b) {
		return false
	}
	for i, d := range a {
		other := b[i]
		if d.ID != other.ID || d.Count != other.Count || d.Kind != other.Kind || d.Global != other.Global || d.Direct != other.Direct || d.Modes != other.Modes || d.Matrix != other.Matrix || !slices.Equal(d.Points, other.Points) || !slices.Equal(d.Zones, other.Zones) {
			return false
		}
	}
	return true
}
func (c sdk) inventory(n int) ([]Device, error) {
	devices := make([]Device, n)
	seen := map[string]int{}
	for i := range devices {
		b, e := c.Ask(i, 1, word(0))
		if e != nil {
			return nil, e
		}
		d, e := parse(b)
		if e != nil {
			return nil, e
		}
		seen[d.ID]++
		if seen[d.ID] > 1 {
			d.ID += strconv.Itoa(seen[d.ID])
		}
		devices[i] = d
	}
	return devices, nil
}
func isBoard(d Device) bool { return d.Kind == 0 }
func boardStyle(p Style, hold bool) Style {
	if hold && (p.Effect == "Vague" || p.Effect == "Respiration") {
		p.Effect = "Dégradé"
	}
	return p
}

// No mode changes or frame writes while the SDK's controller indices are moving.
func (c sdk) confirmInventory(previous []Device, interval time.Duration) ([]Device, error) {
	for i := 0; i < 5; i++ {
		time.Sleep(interval)
		n, e := c.Count()
		if e != nil {
			return nil, e
		}
		current, e := c.inventory(n)
		if e != nil {
			return nil, e
		}
		if sameControllers(previous, current) && (n > 0 || i == 4) {
			return current, nil
		}
		previous = current
	}
	return nil, fmt.Errorf("Liste OpenRGB encore instable")
}
