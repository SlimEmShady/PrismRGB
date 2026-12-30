package agent

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func TestRestore042(t *testing.T) {
	c := Config{TowerMode: "sync", BoardFixed: true, Startup: true, FPS: 60}
	migrateBoard(&c)
	if !c.DirectFixed || !c.BoardFixed || c.TowerMode != "full" || !c.Startup || c.FPS != 60 {
		t.Fatal(c)
	}
	c.TowerMode = "sync"
	c.DirectFixed = false
	migrateBoard(&c)
	if c.TowerMode != "sync" || c.DirectFixed {
		t.Fatal("overrode user")
	}
}
func TestDirectProbeRestore(t *testing.T) {
	data, _, _ := nativeFixture()
	d, e := parse(data)
	if e != nil {
		t.Fatal(e)
	}
	old := s
	defer func() { s = old }()
	m := defaultMap(0)
	m.Enabled = true
	s = State{Config: Config{BoardFixed: true, On: true, FPS: 24, Profiles: []Style{{Effect: "Vague", Speed: 45, Light: 100, Sat: 100, Palette: []string{"#123456", "#abcdef"}}}, Maps: map[string]Mapping{d.ID: m}}}
	migrateBoard(&s.Config)
	s.ProbeID = d.ID
	s.ProbeZone = -1
	s.Until = time.Now().UnixMilli() + 450
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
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
	count := 0
	z.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		switch le.Uint32(h[8:]) {
		case 50, 1100:
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			newSDK(z).Send(0, 1, data)
		case 1050:
			count++
			if count == 1 {
				if !bytes.Equal(b, blueFrame(d.Count)) {
					t.Fatal(b)
				}
			} else {
				if !bytes.Equal(b[6:], bytes.Repeat([]byte{0x12, 0x34, 0x56, 0}, d.Count)) {
					t.Fatal("failed to restore", b)
				}
				return
			}
		default:
			t.Fatal("unexpected SDK command", le.Uint32(h[8:]))
		}
	}
}
