package agent

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestHIDOnlyMouseInLiveInventory(t *testing.T) {
	old, stable, attempted := s, stableAfter, triedRecovery
	defer func() { s, stableAfter, triedRecovery = old, stable, attempted }()
	stableAfter = time.Now().Add(-time.Second)
	k, _ := parse(fixture())
	m := fit(k, 0)
	m.Enabled = true
	m.NoEco = true
	s = State{Config: Config{On: true, FPS: 30, Profiles: []Style{{Effect: "Fixe", Light: 100, Sat: 100, Palette: []string{"#abcdef"}}}, Maps: map[string]Mapping{k.ID: m}}}
	a, z := net.Pipe()
	done := make(chan error, 1)
	ready := make(chan struct{})
	go func() { done <- sdk{a}.runWithDiscovery(false, func() bool { <-ready; return true }) }()
	defer func() {
		select {
		case <-ready:
		default:
			close(ready)
		}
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
	packet := func(want int) {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e)
		}
		if le.Uint32(h[4:]) != 0 || int(le.Uint32(h[8:])) != want {
			t.Fatalf("unexpected SDK write %v, want %d", h, want)
		}
		if _, e := io.CopyN(io.Discard, z, int64(le.Uint32(h[12:]))); e != nil {
			t.Fatal(e)
		}
		switch want {
		case 0:
			(sdk{z}).send(0, 0, word(1))
		case 1:
			(sdk{z}).send(0, 1, fixture())
		}
	}
	for _, want := range []int{50, 0, 1, 1100, 1050} {
		packet(want)
	}
	close(ready)
	until := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		ok := len(s.Devices) == 2 && s.Devices[1].LocalHID && hasG502(s.Devices) && hasModel("Souris")
		if ok {
			d := s.Devices[1]
			m, exists := s.Config.Maps[d.ID]
			if !exists || m.Enabled || d.Count != 8 || !m.Wireless {
				mu.Unlock()
				t.Fatal("unexpected local device defaults")
			}
			m.Enabled = true
			m.NoEco = true
			s.Config.Maps[d.ID] = m
		}
		mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(until) {
			t.Fatal("missing local mouse")
		}
		time.Sleep(10 * time.Millisecond)
	}
	signalUSB()
	packet(0)
	packet(1)
	z.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
	if _, e := z.Read(make([]byte, 16)); e == nil {
		t.Fatal("unexpected SDK write after HID detection")
	} else if ne, ok := e.(net.Error); !ok || !ne.Timeout() {
		t.Fatal(e)
	}
	if frame := mouse.latest.Load(); frame == nil || isBlack(frame[:]) {
		t.Fatal("no local frame")
	}
}
func TestNoAutomaticRescanWithMotherboard(t *testing.T) {
	old, tried, next, stable := s, triedRecovery, nextScan, stableAfter
	defer func() { s, triedRecovery, nextScan, stableAfter = old, tried, next, stable }()
	now := time.Now().Add(time.Hour)
	triedRecovery = false
	nextScan = time.Time{}
	stableAfter = time.Time{}
	s = State{Online: true, Devices: []Device{{Kind: 0, Name: "Z890 AORUS"}}, Inputs: map[string]Input{"Clavier": {At: now.UnixMilli()}}, Config: Config{Maps: map[string]Mapping{"kbd": {KeyLayout: 1, Enabled: true}}}}
	if recoverMissing(now) {
		<-rescan
		t.Fatal("automatic rescan would reset the tower")
	}
}
