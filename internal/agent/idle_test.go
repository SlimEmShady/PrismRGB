package agent

import (
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"
)

// Simulate hours of inactivity by aging both input timestamps. Leave the
// session unlocked, the WebView dormant and the real SDK render loop running.
func TestDisplayIdleMouseWake(t *testing.T) {
	old := s
	oldWake := mouse.wake.Swap(false)
	oldFrame := mouse.latest.Swap(nil)
	oldDiscovery := lastMouseDiscovery
	oldRecovery, oldStable := triedRecovery, stableAfter
	defer func() {
		s = old
		mouse.wake.Store(oldWake)
		mouse.latest.Store(oldFrame)
		lastMouseDiscovery = oldDiscovery
		triedRecovery, stableAfter = oldRecovery, oldStable
	}()
	reports := [][]byte{reportedG502(0, 32), fixture()}
	s = State{Instance: "same-agent", Inputs: map[string]Input{}, Config: Config{
		On: true, Lock: true, FPS: 24, Maps: map[string]Mapping{},
		Profiles: []Style{{Name: "Idle", Effect: "Fixe", Light: 100, Sat: 100, Palette: []string{"#abcdef"}}},
	}}
	for _, report := range reports {
		d, err := parse(report)
		if err != nil {
			t.Fatal(err)
		}
		m := fit(d, 0)
		m.Enabled = true
		m.Off = 60
		m.Source = activityKind(d)
		s.Config.Maps[d.ID] = m
		s.Inputs[m.Source] = Input{m.Source, time.Now().Add(-8 * time.Hour).UnixMilli()}
	}
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- sdk{a}.run() }()
	defer func() {
		z.Close()
		a.Close()
		refresh()
		<-done
		select {
		case <-reload:
		default:
		}
	}()
	z.SetDeadline(time.Now().Add(4 * time.Second))
	sleeping := false
	for {
		var h [16]byte
		if _, err := io.ReadFull(z, h[:]); err != nil {
			t.Fatal(err)
		}
		i, k := int(le.Uint32(h[4:])), int(le.Uint32(h[8:]))
		data := make([]byte, le.Uint32(h[12:]))
		if _, err := io.ReadFull(z, data); err != nil {
			t.Fatal(err)
		}
		switch k {
		case 50:
		case 0:
			if err := (sdk{z}).send(0, 0, word(len(reports))); err != nil {
				t.Fatal(err)
			}
		case 1:
			if err := (sdk{z}).send(i, 1, reports[i]); err != nil {
				t.Fatal(err)
			}
		case 1100:
			if i != 1 {
				t.Fatal("mouse must stay on HID++")
			}
		case 1050:
			if i != 1 {
				t.Fatal("wrong controller")
			}
			if sleeping {
				if isBlack(data) {
					t.Fatal("keyboard did not wake")
				}
				return
			}
			f := mouse.latest.Load()
			if !isBlack(data) || f == nil || !isBlack(f[:]) {
				t.Fatal("idle LEDs stayed on")
			}
			sleeping = true
			activity("Souris", "Souris")
			until := time.Now().Add(time.Second)
			for time.Now().Before(until) {
				f = mouse.latest.Load()
				if f != nil && !isBlack(f[:]) {
					break
				}
				time.Sleep(time.Millisecond * 5)
			}
			if f == nil || isBlack(f[:]) || !mouse.wake.Load() {
				t.Fatal("mouse did not wake")
			}
			payload, err := stateSnapshot()
			var state State
			if err != nil || json.Unmarshal(payload, &state) != nil || state.Instance != "same-agent" || !state.Online || state.Locked || state.Scanning || state.SDKStarts != 1 || len(state.Devices) != 2 || state.Ages[state.Devices[1].ID] < 3600 {
				t.Fatal("unexpected restart, lock or global rescan", err)
			}
			activity("Clavier", "Clavier")
		default:
			t.Fatalf("unexpected SDK command %d", k)
		}
	}
}
