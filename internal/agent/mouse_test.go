package agent

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func mouseFixture(name string, flags int, active int) []byte {
	b := bytes.Replace(fixture(), []byte("G915"), []byte(name), 1)
	le.PutUint32(b[4:], 6)
	le.PutUint16(b[8:], uint16(len(name)+1))
	off := bytes.Index(b, []byte("Direct")) - 2
	le.PutUint16(b[off-6:], 2)
	le.PutUint32(b[off-4:], uint32(active))
	tail := bytes.Index(b, []byte("Keys")) - 4
	extra := staticFixture(flags)
	mode := extra[bytes.Index(extra, []byte("Static"))-2 : bytes.Index(extra, []byte("Keys"))-4]
	data := append(append(append([]byte{}, b[:tail]...), mode...), b[tail:]...)
	le.PutUint32(data, uint32(len(data)))
	return data
}

func TestMouseStaticGuard(t *testing.T) {
	for _, flags := range []int{0, 64, 32 | 512} {
		d, e := parse(mouseFixture("G502 X PLUS", flags, 0))
		if e != nil || !d.G502 || d.Direct || d.Global {
			t.Fatal(flags, e, d)
		}
	}
	d, e := parse(mouseFixture("G502 HERO", 32, 0))
	if e != nil || d.G502 || !d.Direct {
		t.Fatal(e, d)
	}
}

// Reproduce the five modes and the one eight-LED matrix from the SDK report.
func reportedG502(active int, flags int) []byte {
	b := new(bytes.Buffer)
	u := func(v int) { b.Write(word(v)) }
	h := func(v int) { b.Write(le.AppendUint16(nil, uint16(v))) }
	str := func(v string) { h(len(v) + 1); b.WriteString(v); b.WriteByte(0) }
	u(0)
	u(6)
	str("G502 X PLUS")
	for i := 0; i < 4; i++ {
		str("")
	}
	h(5)
	u(active)
	mode := func(name string, v, f, k, n int) {
		str(name)
		for _, x := range []int{v, f, 0, 0, n, n, 0, 0, k} {
			u(x)
		}
		h(n)
		if n != 0 {
			u(0)
		}
	}
	mode("Direct", 0, flags, 1, 0)
	mode("Off", 255, 0, 0, 0)
	mode("Static", 1, 64, 2, 1)
	mode("Breathing", 2, 81, 2, 1)
	mode("Spectrum Cycle", 3, 17, 0, 0)
	h(1)
	str("Strip")
	u(2)
	u(8)
	u(8)
	u(8)
	h(40)
	u(1)
	u(8)
	for i := 0; i < 8; i++ {
		u(i)
	}
	h(8)
	le.PutUint32(b.Bytes(), uint32(b.Len()))
	return b.Bytes()
}
func TestG502IndependentOfSDKMode(t *testing.T) {
	for _, data := range [][]byte{reportedG502(2, 32), reportedG502(0, 32|512), reportedG502(0, 0)} {
		d, err := parse(data)
		if err != nil || !d.Direct || d.Global || !d.G502 {
			t.Fatal(err, d)
		}
	}
}
func TestG502FramesOnly(t *testing.T) {
	data := reportedG502(0, 32)
	d, err := parse(data)
	if err != nil || !d.G502 || !d.Matrix || d.Count != 8 || !d.Direct || d.Modes != 5 {
		t.Fatal(err, d)
	}
	old := s
	defer func() { s = old }()
	m := fit(d, 0)
	m.Enabled = true
	m.NoEco = true
	s = State{Config: Config{On: true, FPS: 30, Profiles: []Style{{Effect: "Vague", Speed: 100, Light: 100, Sat: 100, Palette: []string{"#ff0000", "#0000ff"}}}, Maps: map[string]Mapping{d.ID: m}}}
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
	packet := func() (int, []byte, error) {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			return 0, nil, e
		}
		b := make([]byte, le.Uint32(h[12:]))
		_, e := io.ReadFull(z, b)
		return int(le.Uint32(h[8:])), b, e
	}
	z.SetDeadline(time.Now().Add(3 * time.Second))
	for _, want := range []int{50, 0, 1} {
		k, _, e := packet()
		if e != nil || k != want {
			t.Fatal(k, want, e)
		}
		switch k {
		case 0:
			(sdk{z}).send(0, 0, word(1))
		case 1:
			(sdk{z}).send(0, 1, data)
		}
	}
	silence := func() {
		z.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		if k, _, e := packet(); e == nil || !e.(net.Error).Timeout() {
			t.Fatal("unexpected write", k, e)
		}
		z.SetReadDeadline(time.Now().Add(2 * time.Second))
	}
	silence()
	set := func() { mu.Lock(); s.Config.Maps[d.ID] = m; mu.Unlock() }
	m.MouseAnimate = true
	set()
	prev := mouse.latest.Load()
	if prev == nil || isBlack(prev[:]) {
		t.Fatal("no initial frame")
	}
	silence()
	if cur := mouse.latest.Load(); cur == nil || *cur == *prev {
		t.Fatal("no animation")
	}
	m.Enabled = false
	set()
	silence()
	if mouse.latest.Load() != nil {
		t.Fatal("not stopped")
	}
}

func TestMouseAndKeyboardRouting(t *testing.T) {
	old, stable, attempted := s, stableAfter, triedRecovery
	defer func() { s, stableAfter, triedRecovery = old, stable, attempted }()
	list := [][]byte{reportedG502(0, 32), fixture()}
	s = State{Config: Config{On: true, FPS: 30, Profiles: []Style{{Effect: "Fixe", Light: 100, Sat: 100, Palette: []string{"#abcdef"}}}, Maps: map[string]Mapping{}}}
	for i, b := range list {
		d, err := parse(b)
		if err != nil {
			t.Fatal(err)
		}
		m := fit(d, i)
		m.Enabled = true
		m.NoEco = true
		s.Config.Maps[d.ID] = m
	}
	triedRecovery = true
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
	z.SetDeadline(time.Now().Add(2 * time.Second))
	for _, want := range [][2]int{{0, 50}, {0, 0}, {0, 1}, {1, 1}, {1, 1100}, {1, 1050}} {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e)
		}
		i, k := int(le.Uint32(h[4:])), int(le.Uint32(h[8:]))
		if [2]int{i, k} != want {
			t.Fatalf("device %d packet %d, want %v", i, k, want)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		switch k {
		case 0:
			(sdk{z}).send(i, k, word(len(list)))
		case 1:
			(sdk{z}).send(i, k, list[i])
		case 1050:
			if len(b) != 14 || isBlack(b) {
				t.Fatal("keyboard frame")
			}
		}
	}
	if mouse.latest.Load() == nil {
		t.Fatal("mouse frame")
	}
	mu.Lock()
	defer mu.Unlock()
	if triedRecovery {
		t.Fatal("recovery not rearmed")
	}
}
