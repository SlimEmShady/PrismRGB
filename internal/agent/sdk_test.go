package agent

import (
	"bytes"
	"io"
	"math"
	"net"
	"testing"
	"time"
)

func TestIdle(t *testing.T) {
	m := defaultMap(0)
	m.Enabled = true
	m.Source = "Clavier"
	s.Inputs["Clavier"] = Input{"Clavier", 100}
	for _, v := range []struct {
		at   int64
		want float64
	}{{100, 1}, {31100, .15}, {61100, 0}} {
		if math.Abs(brightness(m, v.at)-v.want) > .001 {
			t.Fatal(v)
		}
	}
	s.Inputs["Souris"] = Input{"Souris", 62000}
	if brightness(m, 62000) != 0 {
		t.Fatal("mouse woke keyboard")
	}
	s.Inputs["Clavier"] = Input{"Clavier", 62000}
	if brightness(m, 62001) != 1 {
		t.Fatal("wake")
	}
}
func fixture() []byte {
	b := new(bytes.Buffer)
	u := func(n int) { b.Write(word(n)) }
	short := func(n int) { b.Write(le.AppendUint16(nil, uint16(n))) }
	str := func(s string) { short(len(s) + 1); b.WriteString(s); b.WriteByte(0) }
	u(0)
	u(5)
	str("G915")
	str("")
	str("")
	str("SN")
	str("")
	short(1)
	u(0)
	str("Direct")
	u(0)
	u(32)
	b.Write(make([]byte, 28))
	short(0)
	short(1)
	str("Keys")
	u(2)
	u(2)
	u(2)
	u(2)
	short(16)
	u(1)
	u(2)
	u(1)
	u(0)
	short(2)
	return b.Bytes()
}
func TestSDK(t *testing.T) {
	d, e := parse(fixture())
	if e != nil || d.Count != 2 || !d.Direct || d.Points[0][0] < 0 {
		t.Fatal(d, e)
	}
	p := s.Config.Profiles[0]
	p.Light = 100
	p.Effect = "Fixe"
	p.Palette = []string{"#abcdef"}
	frame := render(d, defaultMap(0), p, 1, 0)
	if !bytes.Equal(frame, []byte{14, 0, 0, 0, 2, 0, 171, 205, 239, 0, 171, 205, 239, 0}) {
		t.Fatal(frame)
	}
	if _, e = parse([]byte{1}); e == nil {
		t.Fatal("truncated packet")
	}
	a, z := net.Pipe()
	defer a.Close()
	defer z.Close()
	go func() {
		h := make([]byte, 16)
		io.ReadFull(z, h)
		le.PutUint32(h[12:], 4)
		z.Write(append(h, word(2)...))
	}()
	z.SetDeadline(time.Now().Add(time.Second))
	n, e := newSDK(a).Count()
	if n != 2 || e != nil {
		t.Fatal(n, e)
	}
}
func TestKeyboardSources(t *testing.T) {
	old := s.Inputs
	defer func() { s.Inputs = old }()
	s.Inputs = map[string]Input{}
	d := Device{Kind: 5}
	m := defaultMap(0)
	m.Source = "123456789012"
	m.Enabled = true
	if levelFor(d, m, start.UnixMilli()+70000) != 1 {
		t.Fatal("unobserved keyboard dimmed")
	}
	s.Inputs[m.Source] = Input{"First", 1000}
	s.Inputs["Clavier"] = Input{"Second", 75000}
	if levelFor(d, m, 75001) != 1 {
		t.Fatal("secondary interface")
	}
	m.Strict = true
	if levelFor(d, m, 75001) != 0 {
		t.Fatal("strict association")
	}
}
func TestCycle(t *testing.T) {
	d := Device{Count: 1, Points: [][2]float64{{0, 0}}}
	m := defaultMap(0)
	p := s.Config.Profiles[0]
	for _, a := range []float64{.5, 1.5, 2} {
		x := render(d, m, p, 1, a-.0001)
		y := render(d, m, p, 1, a+.0001)
		for j := 6; j < 9; j++ {
			if math.Abs(float64(x[j])-float64(y[j])) > 1 {
				t.Fatal(x, y)
			}
		}
	}
}
func TestProbe(t *testing.T) {
	d := Device{Count: 5, Zones: []Zone{{Count: 2}, {Count: 3}}}
	b := probe(d, 1, 2, 1)
	if b[19] != 100 {
		t.Fatal(b)
	}
	b[19] = 0
	if !isBlack(b) {
		t.Fatal(b)
	}
}
func TestRestore(t *testing.T) {
	old := s
	s.Inputs = map[string]Input{"Clavier": {"Clavier", time.Now().UnixMilli()}}
	defer func() { s = old }()
	d, e := parse(fixture())
	if e != nil {
		t.Fatal(e)
	}
	m := defaultMap(0)
	m.Enabled = true
	s.Config.Maps = map[string]Mapping{d.ID: m}
	s.Config.Profiles = []Style{{Name: "Blue", Effect: "Fixe", Palette: []string{"#0000ff"}, Sat: 100, Light: 100}}
	s.ProbeID = d.ID
	s.ProbeLED = 1
	s.Until = time.Now().UnixMilli() + 350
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
	z.SetDeadline(time.Now().Add(3 * time.Second))
	sawProbe := false
	for {
		h := make([]byte, 16)
		if _, err := io.ReadFull(z, h); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, le.Uint32(h[12:]))
		io.ReadFull(z, b)
		k := int(le.Uint32(h[8:]))
		switch k {
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			newSDK(z).Send(0, 1, fixture())
		case 1050:
			if b[6] == 0 && b[7] == 100 && b[8] == 160 && b[10] == 0 {
				sawProbe = true
				continue
			}
			if !sawProbe || b[8] != 140 || b[12] != 140 {
				t.Fatal("restore", b)
			}
			return
		}
	}
}

func TestDeviceIntensity(t *testing.T) {
	old := s
	defer func() { s = old }()
	s.Config.On = true
	s.Locked = false
	d := Device{Count: 1, Points: [][2]float64{{0, 0}}, solid: make([]byte, 4)}
	p := Style{Effect: "Fixe", Palette: []string{"#ffffff"}, Sat: 100, Light: 80}
	m := defaultMap(0)
	m.Enabled = true
	for _, tc := range []struct {
		percent int
		want    byte
	}{{0, 0}, {50, 102}, {100, 204}} {
		m.Light = tc.percent
		amount := ecoLevel(d, m, 0)
		direct := render(d, m, p, amount, 0)[6:]
		global := solidFrame(d, m, p, amount)
		want := []byte{tc.want, tc.want, tc.want, 0}
		if !bytes.Equal(direct, want) || !bytes.Equal(global, want) {
			t.Errorf("intensity %d%%: direct %v, global %v, want %v", tc.percent, direct, global, want)
		}
	}
}
