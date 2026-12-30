package agent

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestRescanNegotiation(t *testing.T) {
	for _, v := range []int{4, 5, 6} {
		a, b := net.Pipe()
		a.SetDeadline(time.Now().Add(time.Second))
		b.SetDeadline(time.Now().Add(time.Second))
		done := make(chan error, 1)
		go func() { done <- newSDK(a).requestRescan(); a.Close() }()
		h := make([]byte, 20)
		if _, e := io.ReadFull(b, h); e != nil || le.Uint32(h[8:]) != 40 || le.Uint32(h[16:]) != 5 {
			t.Fatal(e, h)
		}
		if err := newSDK(b).Send(0, 40, word(v)); err != nil {
			t.Fatal(err)
		}
		_, e := io.ReadFull(b, h[:16])
		if v < 5 {
			if e == nil || <-done == nil {
				t.Fatal("old SDK accepted")
			}
		} else if e != nil || le.Uint32(h[8:]) != 140 || le.Uint32(h[12:]) != 0 || <-done != nil {
			t.Fatal("missing rescan request", e, h)
		}
		b.Close()
	}
}
func TestBatteryPriority(t *testing.T) {
	old, when := s, stableAfter
	defer func() { s = old; stableAfter = when }()
	now := time.Now()
	stableAfter = now.Add(15 * time.Second)
	s.Online = true
	if batteryAllowed(now) {
		t.Fatal("too soon")
	}
	if !batteryAllowed(now.Add(16 * time.Second)) {
		t.Fatal("never resumed")
	}
	s.Scanning = true
	if batteryAllowed(now.Add(time.Minute)) {
		t.Fatal("overlap")
	}
	s.Scanning = false
	s.Online = false
	if batteryAllowed(now.Add(time.Minute)) {
		t.Fatal("offline")
	}
}

func TestWakeG915WithARGB(t *testing.T) {
	old, attempted, next, stable, started := s, triedRecovery, nextScan, stableAfter, start
	defer func() {
		s, triedRecovery, nextScan, stableAfter, start = old, attempted, next, stable, started
		select {
		case <-rescan:
		default:
		}
	}()
	now := time.Now()
	start = now.Add(-10 * time.Minute)
	nextScan, stableAfter = time.Time{}, time.Time{}
	triedRecovery = false
	s = State{Online: true, Devices: []Device{{Kind: 0, Name: "Z890 AORUS"}}, Inputs: map[string]Input{}, Config: Config{Maps: map[string]Mapping{
		"g915": {Enabled: true, KeyLayout: 1}, "g502": {Enabled: true, Shape: "Souris", Wireless: true},
	}}}
	if recoverMissing(now) {
		t.Fatal("no keyboard input")
	}
	activity("123456789012", "Clavier • VID_1234&PID_1234 • 1234")
	activity("Clavier", "Clavier")
	if recoverMissing(time.Now()) {
		t.Fatal("unrelated keyboard reset the tower")
	}
	activity("0123456789ab", "Clavier • VID_046D&PID_C547 • 0123")
	activity("Clavier", "Clavier")
	now = time.Now()
	s.Locked = true
	if recoverMissing(now) {
		t.Fatal("locked")
	}
	s.Locked = false
	s.Reading = true
	if recoverMissing(now) {
		t.Fatal("battery probe active")
	}
	s.Reading = false
	if !recoverMissing(now.Add(5*time.Second)) || !s.AutoScan || !s.Scanning {
		t.Fatal("wake with motherboard and missing mouse")
	}
	<-rescan
	s.Scanning = false
	activity("Clavier", "Clavier")
	if recoverMissing(now.Add(20 * time.Second)) {
		t.Fatal("second scan during typing")
	}
	s.Inputs["Clavier"] = Input{At: now.Add(-2 * time.Minute).UnixMilli()}
	activity("Clavier", "Clavier")
	if !recoverMissing(now.Add(21 * time.Second)) {
		t.Fatal("next wake not armed")
	}
	<-rescan
	s.Scanning = false
	triedRecovery = false
	nextScan = time.Time{}
	if recoverMissing(now.Add(time.Minute)) {
		t.Fatal("stale input")
	}
	s.Devices = append(s.Devices, Device{Kind: 5, Name: "G915 X LS"})
	if recoverMissing(now.Add(time.Second)) {
		t.Fatal("keyboard already present")
	}
}

func TestWakeInventoryBeforeGlobalScan(t *testing.T) {
	old, attempted := s, triedRecovery
	defer func() { s, triedRecovery = old, attempted }()
	s = State{AutoScan: true, Scanning: true, Config: Config{Maps: map[string]Mapping{"kbd": {KeyLayout: 1, Enabled: true}}}, Inputs: map[string]Input{"Clavier": {At: time.Now().UnixMilli()}}}
	a, b := net.Pipe()
	defer b.Close()
	b.SetDeadline(time.Now().Add(2 * time.Second))
	done := make(chan error, 1)
	go func() { done <- newSDK(a).handleRescan(); a.Close() }()
	for _, cmd := range []int{0, 1} {
		var h [16]byte
		if _, err := io.ReadFull(b, h[:]); err != nil || int(le.Uint32(h[8:])) != cmd {
			t.Fatal("expected inventory only", cmd, err)
		}
		if _, err := io.CopyN(io.Discard, b, int64(le.Uint32(h[12:]))); err != nil {
			t.Fatal(err)
		}
		reply := word(1)
		if cmd == 1 {
			reply = fixture()
		}
		if err := newSDK(b).Send(0, cmd, reply); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.Read(make([]byte, 16)); err != io.EOF {
		t.Fatal("unexpected SDK reset", err)
	}
	if err := <-done; err != nil || s.Scanning {
		t.Fatal("inventory not restored", err)
	}
}
