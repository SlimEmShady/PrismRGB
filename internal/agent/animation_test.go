package agent

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

// Simulate an SDK that echoes the last written colour, then a different colour.
// The client must compare against the previous frame while animation continues.
func TestAnimatedReadback(t *testing.T) {
	data, _, _ := nativeFixture()
	for i := 0; i < 2; i++ {
		data = append(data, 1, 0, 0, 0, 0, 0, 0)
	}
	data = append(data, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	le.PutUint32(data, uint32(len(data)))
	d, e := parse(data)
	if e != nil || len(d.sdkColors) != 8 {
		t.Fatal(e, d)
	}
	old := s
	defer func() { s = old }()
	m := defaultMap(0)
	m.Enabled = true
	s = State{Config: Config{TowerMode: "full", On: true, FPS: 60, Profiles: []Style{{Effect: "Vague", Speed: 70, Light: 100, Sat: 100, Palette: []string{"#ff0000", "#0000ff"}}}, Maps: map[string]Mapping{d.ID: m}}}
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
	defer func() { z.Close(); a.Close(); <-done }()
	z.SetReadDeadline(time.Now().Add(9 * time.Second))
	reads, writes, after := 0, 0, 0
	for {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e, reads, writes)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		switch le.Uint32(h[8:]) {
		case 50:
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			reads++
			if reads == 4 {
				data[len(data)-8] ^= 0xff
			}
			newSDK(z).Send(0, 1, data)
		case 1050:
			if len(b) != 14 || bytes.Equal(b[6:], make([]byte, 8)) {
				t.Fatal("black or malformed frame")
			}
			copy(data[len(data)-8:], b[6:])
			writes++
			if reads >= 4 {
				after++
				if after >= 3 {
					mu.Lock()
					info := s.Boards[d.ID]
					mu.Unlock()
					if info.Entry != "preserved" || writes < 60 || info.Matched != 1 || info.Changed != 1 || info.Reads != 2 || info.BlackFrames != 0 || info.LastResult != "different" {
						t.Fatal(writes, info)
					}
					t.Log("animated writes, readbacks", writes, info.Reads)
					return
				}
			}
		default:
			t.Fatal("unexpected SDK command")
		}
	}
}
func TestBlackHistory(t *testing.T) {
	old := s
	defer func() { s = old }()
	s = State{}
	d := Device{ID: "board"}
	recordBoard(d, make([]byte, 10), false, false)
	recordBoard(d, blueFrame(1), false, false)
	if v := s.Boards[d.ID]; v.Frames != 2 || v.NonBlack != 1 || v.BlackFrames != 1 {
		t.Fatal(v)
	}
}
func TestExplicitDirect(t *testing.T) {
	old := s
	defer func() { s = old }()
	s = State{}
	data, active, _ := nativeFixture()
	le.PutUint32(data[active:], 1)
	offset := bytes.Index(data, []byte("Direct")) + 7
	le.PutUint32(data[offset+32:], 1)
	d, e := parse(data)
	if e != nil || len(d.directMode) == 0 || d.activeName != "static" {
		t.Fatal(e, d)
	}
	a, z := net.Pipe()
	defer a.Close()
	defer z.Close()
	z.SetDeadline(time.Now().Add(time.Second))
	done := make(chan error, 1)
	go func() { done <- newSDK(a).takeDirect(4, d) }()
	h := make([]byte, 20)
	if _, e := io.ReadFull(z, h); e != nil || le.Uint32(h[8:]) != 1 || le.Uint32(h[4:]) != 4 {
		t.Fatal(e, h)
	}
	if e := newSDK(z).Send(4, 1, data); e != nil {
		t.Fatal(e)
	}
	if _, e := io.ReadFull(z, h[:16]); e != nil || le.Uint32(h[8:]) != 1101 || le.Uint32(h[4:]) != 4 {
		t.Fatal(e, h)
	}
	b := make([]byte, le.Uint32(h[12:]))
	if _, e := io.ReadFull(z, b); e != nil || !bytes.Equal(b, d.directMode) || le.Uint32(b[4:]) != 0 || int(le.Uint32(b)) != len(b) {
		t.Fatal(e, b)
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}
