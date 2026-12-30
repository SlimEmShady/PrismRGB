package agent

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func studioScene() ([]Device, []Mapping, Style) {
	p := Style{Effect: "Vague", Palette: []string{"#5020da", "#ad28fa", "#ff1985", "#ff5934", "#ffbd50"}, Light: 100, Sat: 100, Angle: 15}
	dev := []Device{{Name: "ARGB_V2_1", Count: 240, Kind: 0}, {Name: "G915", Count: 120, Kind: 5}, {Name: "G502 X PLUS", Count: 8, Kind: 6, G502: true}}
	maps := make([]Mapping, len(dev))
	for k := range dev {
		d := &dev[k]
		d.Points = make([][2]float64, d.Count)
		for i := range d.Points {
			d.Points[i] = [2]float64{float64(i)/float64(d.Count) - 0.5, 0}
		}
		maps[k] = fit(*d, k)
	}
	return dev, maps, p
}

func TestStudioParity(t *testing.T) {
	ds, ms, p := studioScene()
	h := sha256.New() // Golden sequence captured on v1.5.1.
	for i, d := range ds {
		var r renderer
		var last []byte
		m := ms[i]
		for _, effect := range []string{"Vague", "Respiration", "Fixe", "Dégradé"} {
			p.Effect = effect
			for j := 0; j < 600; j++ {
				if j == 300 {
					m.Reverse = !m.Reverse
					m.Rotation += 37
					m.Floor = 12
					m.MouseOrder = [8]int{4, 3, 2, 1, 5, 6, 7, 8}
					p.Angle += 23
				}
				last = r.draw(d, m, p, float64(j%41)/40, float64(j)/300, last)
				h.Write(last)
			}
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "9a71e7a8befe4a73ea586f460c8747a877ba2073c9cfa44a7b07ed8f62490a04" {
		t.Fatal(got)
	}
}

var result [3][]byte

func BenchmarkStudio368(b *testing.B) {
	ds, ms, p := studioScene()
	var renderers [3]renderer
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for k, d := range ds {
			result[k] = renderers[k].draw(d, ms[k], p, 1, float64(i%600)/300, result[k])
		}
	}
}

func TestAnimationBudget(t *testing.T) {
	ds, ms, p := studioScene()
	var buffers [3]renderer
	var frames [3][]byte
	run := func() {
		for i, d := range ds {
			frames[i] = buffers[i].draw(d, ms[i], p, 1, .4, frames[i])
		}
	}
	if allocs := testing.AllocsPerRun(100, run); allocs != 0 {
		t.Fatalf("warm scene allocated %.2f objects per frame", allocs)
	}
}

func TestSkippedWritesPreserveReadback(t *testing.T) {
	ds, ms, p := studioScene()
	var r renderer
	d, m := ds[0], ms[0]
	previous := r.draw(d, m, p, 1, .4, nil)
	saved := bytes.Clone(previous)
	for i := 0; i < 1000; i++ {
		r.draw(d, m, p, 1, .4, previous)
		r.draw(d, m, p, 0, .4, previous)
		if !bytes.Equal(previous, saved) {
			t.Fatal("unsent frame overwrote last transmission")
		}
	}
	p.Palette[0] = "#FFFFFF"
	latest := r.draw(d, m, p, 1, .4, previous)
	if !bytes.Equal(latest, render(d, m, p, 1, .4)) {
		t.Fatal("stale palette")
	}
}
