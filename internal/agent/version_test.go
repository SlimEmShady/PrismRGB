package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestG915(t *testing.T) {
	d := Device{Name: "G915 X LS", Kind: 5, Count: 17, Zones: []Zone{{"Keyboard", 2, 2, 2}, {"Extras", 15, 15, 15}}}
	mapKeys(&d, []string{"A", "B", "Key: G5", "Logo", "G 9", "Key: G1", "unknown"}, []uint32{0, 0, 0, 0, 0, 0, 0xb9})
	if len(d.Extras) != 15 || d.Extras[4].Role != "G6" {
		t.Fatal(d.Extras)
	}
	seen := map[string]bool{}
	for _, e := range d.Extras {
		if seen[e.Role] || e.Role == "" {
			t.Fatal(e)
		}
		seen[e.Role] = true
	}
	m := fit(d, 0)
	g5 := project(d, m, 2, [2]float64{})
	g1 := project(d, m, 5, [2]float64{})
	if g5[0] != g1[0] || g5[1] <= g1[1] {
		t.Fatal(g5, g1)
	}
	m.Keys[0] = "G1"
	if project(d, m, 2, [2]float64{}) != g1 {
		t.Fatal("manual remap")
	}
}
func TestPacing(t *testing.T) {
	var next time.Time
	start := time.Now()
	n := 0
	for i := 0; i < 600; i++ {
		if due(start.Add(time.Duration(i)*time.Second/60), &next, 20) {
			n++
		}
	}
	if n != 200 {
		t.Fatal(n)
	}
	now := start.Add(time.Minute)
	if !due(now, &next, 20) || due(now, &next, 20) {
		t.Fatal("burst")
	}
}
func TestLocalUpdate(t *testing.T) {
	if !newer(version, "0.2.0") || newer("0.3.0", "0.3.0") || newer("0.3.0", "0.10.0") || newer("a", "0.0.0") {
		t.Fatal("version")
	}
	if path := os.Getenv("CHECK_PRISM"); path != "" {
		if _, e := verify(filepath.Clean(path)); e != nil {
			t.Fatal(e)
		}
	}
}

func TestPauseBreakNotMedia(t *testing.T) {
	d := Device{Name: "G915 X LS", Kind: 5, Count: 121, Zones: []Zone{{"Keyboard", 106, 106, 106}, {"Extras", 15, 15, 15}}}
	names := make([]string, 121)
	codes := make([]uint32, 121)
	names[15] = "Key: Pause/Break"
	codes[15] = 0x45
	names[107] = "Media Play/Pause"
	codes[107] = 0x9b
	names[115] = "Key: G8"
	codes[115] = 0xbb
	mapKeys(&d, names, codes)
	if len(d.Extras) != 15 || identify(names[15], codes[15]) != "" {
		t.Fatal(d.Extras)
	}
	if d.Extras[1].Role != "Lecture" || d.Extras[9].Role != "G8" {
		t.Fatal(d.Extras)
	}
	m := fit(d, 0)
	m.Keys[0] = "G8"
	m.Keys[10] = "Lecture"
	m.Keys[3] = "G2"
	m.Keys[4] = "G1"
	m = migrateKeys(d, m)
	if m.Keys[2] != "G2" || m.Keys[3] != "G1" || m.Keys[9] != "" || m.Keys[1] != "" {
		t.Fatal(m.Keys)
	}
	seen := map[string]bool{}
	for i, e := range d.Extras {
		role := e.Role
		if m.Keys[i] != "" {
			role = m.Keys[i]
		}
		if e.Zone != 1 || seen[role] || role == "" {
			t.Fatal(e)
		}
		seen[role] = true
	}
	pt := [2]float64{.3, -.4}
	pause := project(d, m, 15, pt)
	if pause != ([2]float64{.026 + pt[0]*.91, .039 + pt[1]*.804}) || pause == project(d, m, 115, pt) || pause == project(d, m, 107, pt) {
		t.Fatal(pause)
	}
	if migrateKeys(d, m) != m {
		t.Fatal("migration repeated")
	}
}
