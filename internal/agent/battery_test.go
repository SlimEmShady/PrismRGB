package agent

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestHIDBattery(t *testing.T) {
	for _, name := range []string{"G915 X LS", "G502 X PLUS"} {
		q := func(slot, feat, op byte, args ...byte) []byte {
			if slot != 1 {
				t.Fatal(slot)
			}
			if feat == 0 {
				if args[0] == 0 && args[1] == 5 {
					return []byte{4}
				}
				if args[0] == 16 && args[1] == 4 {
					return []byte{8}
				}
			}
			if feat == 4 {
				if op == 0 {
					return []byte{byte(len(name))}
				}
				return []byte(name[int(args[0]):min(int(args[0])+3, len(name))])
			}
			if feat == 8 && op == 1 {
				return []byte{72, 4, 1}
			}
			return nil
		}
		n := deviceName(q, 1)
		b, ok := readLevel(q, 1, n)
		if n != name || !ok || b.Percent != 72 || !b.Charging || model(n) == "" {
			t.Fatal(n, b)
		}
		if display(b, b.At+900000) != "–" || display(b, b.At) != "72" {
			t.Fatal("stale")
		}
		if bytes.Equal(badge("Clavier", b, b.At), badge("Souris", b, b.At)) {
			t.Fatal("icons")
		}
	}
	if _, ok := readLevel(func(byte, byte, byte, ...byte) []byte { return nil }, 1, "absent"); ok {
		t.Fatal("false reading")
	}
}
func TestEco(t *testing.T) {
	old := s
	defer func() { s = old }()
	now := time.Now().UnixMilli()
	m := defaultMap(0)
	m.Enabled = true
	for _, d := range []Device{{Name: "G915 X LS", Kind: 5}, {Name: "G502 X PLUS", Kind: 6}} {
		k := model(d.Name)
		s.Inputs = map[string]Input{k: {k, now}}
		s.Batteries = nil
		if ecoLevel(d, m, now) != .55 || ecoLevel(d, m, now+61000) != 0 {
			t.Fatal(k)
		}
		m.Off = 5
		if ecoLevel(d, m, now+6000) != 0 {
			t.Fatal("custom idle timeout")
		}
		m.Off = 120
		if ecoLevel(d, m, now+61000) == 0 {
			t.Fatal("early idle")
		}
		m.Off = 60
		s.Batteries = map[string]Battery{k: {d.Name, 15, false, now}}
		if ecoLevel(d, m, now) != .25 {
			t.Fatal("low")
		}
		if capRate(d, m, 60) != map[string]int{"Clavier": 15, "Souris": 10}[k] {
			t.Fatal("rate")
		}
		m.NoEco = true
		if ecoLevel(d, m, now+61000) != 1 {
			t.Fatal("off")
		}
		m.NoEco = false
	}
}
func TestIdleTransport(t *testing.T) {
	old := s
	defer func() { s = old }()
	d, e := parse(fixture())
	if e != nil {
		t.Fatal(e)
	}
	m := defaultMap(0)
	m.Enabled = true
	s.Inputs = map[string]Input{"Clavier": {"Clavier", time.Now().UnixMilli() - 70000}}
	s.Config.FPS = 60
	s.Config.Maps = map[string]Mapping{d.ID: m}
	s.Config.On = true
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
	defer func() {
		a.Close()
		z.Close()
		refresh()
		<-done
		select {
		case <-reload:
		default:
		}
	}()
	count := 0
	z.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
	for {
		h := make([]byte, 16)
		if _, err := io.ReadFull(z, h); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			t.Fatal(err)
		}
		b := make([]byte, le.Uint32(h[12:]))
		io.ReadFull(z, b)
		switch le.Uint32(h[8:]) {
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			newSDK(z).Send(0, 1, fixture())
		case 1050:
			count++
			if !isBlack(b) {
				t.Fatal("lit")
			}
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	t.Log(fmt.Sprintf("%d black frame, no repeats over 1.2 s", count))
}
