package agent

import (
	"fmt"
	"strings"
	"time"
)

type Battery struct {
	Name     string
	Percent  int
	Charging bool
	At       int64
}

func model(name string) string {
	x := strings.ReplaceAll(strings.ToUpper(name), " ", "")
	if strings.Contains(x, "G915") {
		return "Clavier"
	}
	if strings.Contains(x, "G502X") {
		return "Souris"
	}
	return ""
}
func eco(d Device, m Mapping) bool { return !m.NoEco && (model(d.Name) != "" || m.Eco) }
func capRate(d Device, m Mapping, global int) int {
	// Restore the G915 receiver budget without a separate user setting.
	if is915(d) {
		if eco(d, m) {
			return min(global, 15)
		}
		return min(global, 20)
	}
	if d.Kind == 5 || !eco(d, m) {
		return global
	}
	if d.Kind == 6 {
		return min(global, 10)
	}
	return min(global, 15)
}
func ecoLevel(d Device, m Mapping, now int64) float64 {
	if !eco(d, m) {
		return levelFor(d, m, now)
	}
	kind := model(d.Name)
	if m.Source == "" {
		m.Source = activityKind(d)
	}
	if m.Off == 0 {
		m.Off = 60
	}
	v := levelFor(d, m, now)
	// With no associated input yet, honour the configured limit from startup.
	if lastInput(d, m) == 0 && now-start.UnixMilli() >= int64(m.Off)*1000 {
		return 0
	}
	ceiling := .55
	b := s.Batteries[kind]
	if s.Config.NoBattery {
		b = Battery{}
	}
	if m.Wireless && m.Meter != "" && s.Config.WindowsPower {
		b = s.WindowsLevels[m.Meter]
	}
	if b.At > 0 && now-b.At < 900000 && !b.Charging && b.Percent <= 20 {
		ceiling = .25
	}
	return v * ceiling
}
func display(b Battery, now int64) string {
	if b.At == 0 || now-b.At >= 900000 {
		return "–"
	}
	return fmt.Sprint(b.Percent)
}

type query func(slot, feature, op byte, args ...byte) []byte

func findFeature(q query, slot byte, feature uint16) byte {
	b := q(slot, 0, 0, byte(feature>>8), byte(feature))
	if len(b) < 1 {
		return 0
	}
	return b[0]
}
func deviceName(q query, slot byte) string {
	idx := findFeature(q, slot, 5)
	if idx == 0 {
		return ""
	}
	n := q(slot, idx, 0)
	if len(n) == 0 || n[0] == 0 || n[0] > 80 {
		return ""
	}
	var name []byte
	for len(name) < int(n[0]) {
		chunk := q(slot, idx, 1, byte(len(name)))
		if len(chunk) == 0 {
			return ""
		}
		name = append(name, chunk[:min(len(chunk), int(n[0])-len(name))]...)
	}
	return strings.TrimRight(string(name), "\x00")
}
func readLevel(q query, slot byte, name string) (Battery, bool) {
	for _, id := range []uint16{0x1004, 0x1000} {
		idx := findFeature(q, slot, id)
		if idx == 0 {
			continue
		}
		op := byte(0)
		if id == 0x1004 {
			op = 1
		}
		r := q(slot, idx, op)
		if len(r) < 3 || r[0] > 100 || r[0] == 0 && r[1] != 0 {
			continue
		}
		return Battery{name, int(r[0]), r[2] == 1 || r[2] == 2, time.Now().UnixMilli()}, true
	}
	return Battery{}, false
}
