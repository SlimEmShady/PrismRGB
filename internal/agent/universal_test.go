package agent

import (
	"bytes"
	"math"
	"testing"
	"time"
)

func staticFixture(flags int) []byte {
	b := fixture()
	start := bytes.Index(b, []byte("Direct"))
	copy(b[start:], "Static")
	fields := start + 7
	le.PutUint32(b[fields+4:], uint32(flags))
	le.PutUint32(b[fields+16:], 1)
	le.PutUint32(b[fields+20:], 1)
	le.PutUint32(b[fields+32:], 2)
	return b
}
func TestStaticSDK(t *testing.T) {
	d, e := parse(staticFixture(64))
	if e != nil || !d.Global || d.Direct {
		t.Fatal(e, d)
	}
	b := solidFrame(d, defaultMap(0), Style{Effect: "Fixe", Palette: []string{"#abcdef"}, Light: 100, Sat: 100}, 1)
	if int(le.Uint32(b)) != len(b) || le.Uint32(b[4:]) != 0 || !bytes.Equal(b[len(b)-10:], []byte{2, 0, 0, 0, 1, 0, 171, 205, 239, 0}) {
		t.Fatalf("%x", b)
	}
	if !bytes.Equal(d.solid[len(b)-4:], word(0)) {
		t.Fatal("modified mode template")
	}
}
func TestUnsupportedModes(t *testing.T) {
	for _, flags := range []int{0, 64 | 512} {
		d, e := parse(staticFixture(flags))
		if e != nil || d.Global || d.Direct {
			t.Fatal(e, d)
		}
	}
}
func TestUniversalEco(t *testing.T) {
	old := s
	defer func() { s = old }()
	now := time.Now().UnixMilli()
	s.Inputs = map[string]Input{"Tous": {At: now}}
	d := Device{Name: "Sim", Kind: 8}
	m := defaultMap(0)
	m.Enabled = true
	if eco(d, m) {
		t.Fatal("default")
	}
	m.Eco = true
	m.Wireless = true
	m.Meter = "abc"
	s.WindowsLevels = map[string]Battery{"abc": {At: now, Percent: 10}}
	s.Config.WindowsPower = true
	if ecoLevel(d, m, now) != .25 || ecoLevel(d, m, now+61000) != 0 || capRate(d, m, 60) != 15 {
		t.Fatal("eco")
	}
	s.Config.WindowsPower = false
	if ecoLevel(d, m, now) != .55 {
		t.Fatal("opt out")
	}
}
func TestFormBounds(t *testing.T) {
	for _, shape := range []string{"Watercooling", "Casque", "Tapis", "Carte graphique", "Ventilateur triple", "Ventilateur double"} {
		for i := 0; i < 100; i++ {
			for _, v := range project(Device{Count: 100}, Mapping{Shape: shape}, i, [2]float64{}) {
				if math.Abs(v) > .5001 {
					t.Fatal(shape, i, v)
				}
			}
		}
	}
}
