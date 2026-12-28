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
		go func() { done <- sdk{a}.requestRescan(); a.Close() }()
		h := make([]byte, 20)
		if _, e := io.ReadFull(b, h); e != nil || le.Uint32(h[8:]) != 40 || le.Uint32(h[16:]) != 5 {
			t.Fatal(e, h)
		}
		if err := (sdk{b}).send(0, 40, word(v)); err != nil {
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
