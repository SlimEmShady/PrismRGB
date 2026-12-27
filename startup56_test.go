package main

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestDelayedMouse(t *testing.T) {
	old, attempted, next, stable := s, triedRecovery, nextScan, stableAfter
	defer func() { s, triedRecovery, nextScan, stableAfter = old, attempted, next, stable }()
	triedRecovery = false
	now := time.Now().Add(time.Minute)
	nextScan = time.Time{}
	stableAfter = now
	s = State{Online: true, Devices: []Device{{Name: "G915", Kind: 5}}, Inputs: map[string]Input{}, Config: Config{Maps: map[string]Mapping{"mouse": {Wireless: true, Shape: "Souris", Enabled: true}}}}
	if recoverMissing(now) {
		t.Fatal("no activity")
	}
	s.Inputs["Souris"] = Input{At: now.UnixMilli()}
	if recoverMissing(now.Add(-time.Second)) {
		t.Fatal("unstable")
	}
	if !recoverMissing(now) {
		t.Fatal("no mouse recovery with keyboard already present")
	}
	<-rescan
	s.Scanning = false
	nextScan = time.Time{}
	if recoverMissing(now) {
		t.Fatal("loop")
	}
	s.Devices = append(s.Devices, Device{Kind: 6, Name: "G502 X PLUS"})
	if missingInput() != "" {
		t.Fatal("still missing")
	}
}
func TestInventorySettlesBeforeWrites(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	b.SetDeadline(time.Now().Add(2 * time.Second))
	done := make(chan error, 1)
	go func() {
		devices, e := (sdk{a}).confirmInventory(nil, time.Millisecond)
		if e == nil && (len(devices) != 1 || devices[0].Name != "G915") {
			e = io.ErrUnexpectedEOF
		}
		done <- e
	}()
	for _, k := range []int{0, 1, 0, 1} {
		h := make([]byte, 16)
		if _, e := io.ReadFull(b, h); e != nil || int(le.Uint32(h[8:])) != k {
			t.Fatal("unexpected SDK command", e, h)
		}
		if _, e := io.CopyN(io.Discard, b, int64(le.Uint32(h[12:]))); e != nil {
			t.Fatal(e)
		}
		data := word(1)
		if k == 1 {
			data = fixture()
		}
		if e := (sdk{b}).send(0, k, data); e != nil {
			t.Fatal(e)
		}
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}
