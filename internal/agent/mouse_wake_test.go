package agent

import (
	"testing"
	"time"
)

func TestWakeResendsUnchangedColor(t *testing.T) {
	count := 0
	link := &mouseLink{claimed: true, mode: 2, zone: 3, pixels: 4, profile: []byte{0, 2}}
	link.q = func(f, op byte, a ...byte) []byte {
		switch {
		case f == 2 && op == 2:
			return []byte{1}
		case f == 2 && op == 4:
			return []byte{0, 2}
		case f == 3 && op == 5 && a[0] == 0:
			return []byte{0, 3}
		case f == 4 && op == 1:
			return []byte{0}
		case f == 4 && op == 7:
			count++
			return []byte{0}
		default:
			t.Fatalf("unexpected command %d %d", f, op)
			return nil
		}
	}
	now := time.Now()
	d := mouseDriver{report: func(string) {}, link: link, retry: now.Add(15 * time.Second), verify: now.Add(10 * time.Second)}
	frame := testMouseFrame()
	d.submit(frame[:])
	d.last = d.latest.Load()
	d.wake.Store(true)
	d.step(now)
	d.step(now.Add(time.Millisecond * 100))
	if count != 1 {
		t.Fatal(count)
	}
}
func TestSharedG502Mapping(t *testing.T) {
	d, err := parse(reportedG502(0, 32))
	if err != nil {
		t.Fatal(err)
	}
	local := localMouse()
	m := fit(d, 0)
	m.Enabled = true
	m.MouseAnimate = true
	maps := map[string]Mapping{d.ID: m}
	syncMouseMapping(maps, d, false)
	if maps[local.ID] != m {
		t.Fatal("missing fallback")
	}
	m.Enabled = false
	maps[local.ID] = m
	syncMouseMapping(maps, d, false)
	if maps[d.ID] != m {
		t.Fatal("opt out lost")
	}
	m.Enabled = true
	maps[d.ID] = m
	syncMouseMapping(maps, d, true)
	if maps[local.ID] != m {
		t.Fatal("settings not synchronized")
	}
}
func TestReceiverChanged(t *testing.T) {
	old := s
	defer func() { s = old }()
	s = State{Config: Config{On: true}, Inputs: map[string]Input{"Souris": {At: 120000}}}
	d := localMouse()
	m := fit(d, 0)
	m.Source = "123456789012"
	m.Enabled = true
	if ecoLevel(d, m, 120001) <= 0 {
		t.Fatal("mouse stayed asleep")
	}
	m.Strict = true
	if lastInput(d, m) != 0 {
		t.Fatal("strict input bypassed")
	}
}
