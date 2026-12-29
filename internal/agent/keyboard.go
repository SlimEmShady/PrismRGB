package agent

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type Extra struct {
	Zone, LED, Index int
	Name, Role       string
	Code             uint32
}

var gname = regexp.MustCompile("(?i)(?:^|[^a-z0-9])g(?:[ _-]*key)?[ _-]*([1-9])(?:$|[^0-9])")
var roles = []string{"Logo", "G1", "G2", "G3", "G4", "G5", "G6", "G7", "G8", "G9", "Luminosité", "Précédent", "Lecture", "Suivant", "Muet"}
var anchors = map[string][2]float64{
	"Logo": {4, 8}, "G1": {4, 34}, "G2": {4, 47}, "G3": {4, 60}, "G4": {4, 74}, "G5": {4, 87},
	"G6": {10, 8}, "G7": {15, 8}, "G8": {20, 8}, "G9": {25, 8}, "Luminosité": {54, 8},
	"Précédent": {72, 8}, "Lecture": {76, 8}, "Suivant": {80, 8}, "Muet": {84, 8}}

func identify(name string, code uint32) string {
	n := strings.ToLower(name)
	if strings.Contains(n, "pause") && strings.Contains(n, "break") {
		return ""
	}
	if strings.Contains(n, "media") && strings.Contains(n, "pause") {
		return "Lecture"
	}
	if strings.Contains(n, "logo") {
		return "Logo"
	}
	if g := gname.FindStringSubmatch(name); len(g) > 1 {
		return "G" + g[1]
	}
	for _, pair := range [][2]string{{"bright", "Luminosité"}, {"prev", "Précédent"}, {"play", "Lecture"}, {"next", "Suivant"}, {"mute", "Muet"}} {
		if strings.Contains(n, pair[0]) {
			return pair[1]
		}
	}
	switch code {
	case 0xd2:
		return "Logo"
	case 0x99:
		return "Luminosité"
	case 0x9b:
		return "Lecture"
	case 0x9c:
		return "Muet"
	case 0x9d:
		return "Suivant"
	case 0x9e:
		return "Précédent"
	}
	if code >= 0xb4 && code <= 0xbc {
		return fmt.Sprintf("G%d", code-0xb3)
	}
	return ""
}
func is915(d Device) bool { return d.Kind == 5 && strings.Contains(strings.ToUpper(d.Name), "G915") }
func mapKeys(d *Device, names []string, codes []uint32) {
	if !is915(*d) {
		return
	}
	d.Extras = nil
	d.legacyKeys = nil
	legacy := 0
	hasExtras := false
	for _, zone := range d.Zones {
		if strings.Contains(strings.ToLower(zone.Name), "extra") {
			hasExtras = true
		}
	}
	used := map[string]bool{}
	base := 0
	for z, zone := range d.Zones {
		for j := 0; j < zone.Count && base+j < d.Count; j++ {
			i := base + j
			name := ""
			var code uint32
			if i < len(names) {
				name = names[i]
			}
			if i < len(codes) {
				code = codes[i]
			}
			explicit := strings.Contains(strings.ToLower(zone.Name), "extra")
			extra := explicit || (!hasExtras && z > 0 && zone.Count <= 20 && !strings.EqualFold(zone.Name, "Keyboard"))
			role := identify(name, 0)
			// v0.3.0 counted Pause/Break as a media key. Track the previous slot
			// separately so saved overrides still follow the same physical LED.
			oldSlot := legacy
			if explicit || z > 0 && zone.Count <= 20 || role != "" || strings.Contains(strings.ToLower(name), "pause") {
				legacy++
			}
			if hasExtras && !explicit {
				continue
			}
			if !extra && strings.Contains(strings.ToLower(name), "pause") && !strings.Contains(strings.ToLower(name), "media") {
				continue
			}
			if extra && role == "" {
				role = identify(name, code)
			}
			if !extra && role == "" {
				continue
			}
			if used[role] {
				role = ""
			}
			used[role] = true
			d.legacyKeys = append(d.legacyKeys, oldSlot)
			d.Extras = append(d.Extras, Extra{z, j + 1, i, name, role, code})
		}
		base += zone.Count
	}
	for i := range d.Extras {
		if d.Extras[i].Role == "" {
			for _, role := range roles {
				if !used[role] {
					d.Extras[i].Role = role
					used[role] = true
					break
				}
			}
		}
	}
}
func keyPoint(d Device, m Mapping, i int, pt [2]float64) [2]float64 {
	for j, e := range d.Extras {
		if e.Index == i {
			role := e.Role
			if j < len(m.Keys) && m.Keys[j] != "" {
				role = m.Keys[j]
			}
			if xy, ok := anchors[role]; ok {
				return [2]float64{xy[0]/100 - .5, xy[1]/100 - .5}
			}
		}
	}
	return [2]float64{.026 + pt[0]*.91, .039 + pt[1]*.804}
}

// Use a phase-locked deadline. Drop missed frames instead of sending a burst.
func due(now time.Time, next *time.Time, rate int) bool {
	if now.Before(*next) {
		return false
	}
	interval := time.Second / time.Duration(rate)
	// If the deadline is very late, rebase instead of sending two reports back-to-back.
	if next.IsZero() || now.Sub(*next) >= interval/2 {
		*next = now.Add(interval)
	} else {
		*next = next.Add(interval)
	}
	return true
}
func filterKeyboard(b, prev []byte, dt time.Duration) {
	if len(b) != len(prev) || isBlack(prev) || isBlack(b) {
		return
	}
	// Suppress step changes between successive animated samples.
	k := 1 - math.Exp(-dt.Seconds()/.045)
	for j := 6; j < len(b); j++ {
		x := float64(prev[j])
		delta := float64(b[j]) - x
		if math.Abs(delta) > 1 {
			b[j] = byte(math.Round(x + delta*k))
		}
	}
}

// Keep independent custom swaps. Drop assignments that depended on the
// phantom key, then fill any remaining positions without duplicates.
func migrateKeys(d Device, m Mapping) Mapping {
	if m.KeyLayout >= 1 || !is915(d) || len(d.Extras) == 0 || len(d.legacyKeys) != len(d.Extras) {
		return m
	}
	m.KeyLayout = 1
	old := m.Keys
	m.Keys = [32]string{}
	shifted := false
	for i, j := range d.legacyKeys {
		if i != j {
			shifted = true
		}
	}
	if !shifted {
		m.Keys = old
		return m
	}
	used := map[string]bool{}
	assigned := [32]string{}
	n := min(len(d.Extras), len(assigned))
	for i, e := range d.Extras[:n] {
		if e.Role == "Lecture" || e.Role == "G8" {
			assigned[i] = e.Role
			used[e.Role] = true
		}
	}
	for i, j := range d.legacyKeys[:n] {
		if j >= len(old) || assigned[i] != "" {
			continue
		}
		if _, ok := anchors[old[j]]; ok && !used[old[j]] {
			assigned[i] = old[j]
			used[old[j]] = true
		}
	}
	for i, e := range d.Extras[:n] {
		if assigned[i] == "" && e.Role != "" && !used[e.Role] {
			assigned[i] = e.Role
			used[e.Role] = true
		}
	}
	for i, e := range d.Extras[:n] {
		if assigned[i] == "" {
			for _, role := range roles {
				if !used[role] {
					assigned[i] = role
					used[role] = true
					break
				}
			}
		}
		if assigned[i] != e.Role {
			m.Keys[i] = assigned[i]
		}
	}
	return m
}
