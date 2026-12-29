package agent

import (
	"math"
	"strings"
)

func shape(d Device) string {
	if strings.Contains(strings.ToLower(d.Name), "quadcast") {
		return "Micro"
	}
	switch d.Kind {
	case 2:
		return "Carte graphique"
	case 7:
		return "Tapis"
	case 8:
		return "Casque"
	case 16:
		return "Micro"
	case 0:
		return "Carte mère"
	case 5, 18:
		n := strings.ToLower(d.Name)
		for _, k := range []string{"TKL", "75%", "65%", "60%"} {
			if strings.Contains(n, strings.ToLower(k)) {
				return "Clavier " + k
			}
		}
		return "Clavier"
	case 6:
		return "Souris"
	case 3:
		n := strings.ToLower(d.Name)
		if strings.Contains(n, "aio") || strings.Contains(n, "liquid") || strings.Contains(n, "waterblock") {
			return "Watercooling"
		}
		return "Ventilateur"
	case 1:
		return "RAM"
	}
	return "Ruban"
}
func ratio(k string) float64 {
	switch k {
	case "Clavier TKL":
		return .40
	case "Clavier 75%":
		return .44
	case "Clavier 65%", "Clavier 60%":
		return .38
	case "Casque":
		return 1.15
	case "Tapis", "Ventilateur double":
		return .50
	case "Ventilateur triple", "Carte graphique":
		return .34
	case "Watercooling":
		return .42
	case "Clavier":
		return .34
	case "Souris":
		return 1.65
	case "Micro":
		return 2.45
	case "Carte mère":
		return 1.2
	case "Ventilateur":
		return 1
	case "RAM":
		return .24
	}
	return .12
}
func fit(d Device, i int) Mapping {
	m := defaultMap(i)
	m.Shape = shape(d)
	m.Wireless = model(d.Name) != ""
	m.Width = 30
	switch m.Shape {
	case "Clavier", "Clavier TKL", "Clavier 75%", "Clavier 65%", "Clavier 60%":
		m.Width = 47
		m.X = 32
		m.Y = 71
	case "Carte mère":
		m.Width = 26
		m.X = 80
		m.Y = 35
	case "Micro":
		m.Width = 8
		m.X = 12 + i%4*13
		m.Y = 25
	case "Souris":
		m.Width = 10
		m.X = 66
		m.Y = 80
	case "Ventilateur":
		m.Width = 15
	}
	m.Height = int(math.Round(float64(m.Width) * ratio(m.Shape) * 1.6))
	return m
}

// MouseOrder lists HID++ addresses from physical left to right, before rotation.
// The zero value keeps configurations written before LED calibration readable.
func validMouseOrder(order [8]int) bool {
	var seen [9]bool
	for _, address := range order {
		if address < 1 || address > 8 || seen[address] {
			return false
		}
		seen[address] = true
	}
	return true
}

func mousePoint(m Mapping, i int) [2]float64 {
	for slot, address := range m.MouseOrder {
		if address == i+1 {
			i = slot
			break
		}
	}
	// Same quadratic light strip as the top view in Board.vue.
	t := (float64(i) + .5) / 8
	u := 1 - t
	return [2]float64{(.22*u*u + 1.14*u*t + .87*t*t) - .5, (.66*u*u + 1.92*u*t + .67*t*t) - .5}
}

func project(d Device, m Mapping, i int, pt [2]float64) [2]float64 {
	if d.G502 && d.Count == 8 {
		return mousePoint(m, i)
	}
	k := m.Shape
	if k == "" {
		k = d.Shape
	}
	f := (float64(i) + .5) / float64(max(1, d.Count))
	switch k {
	case "Ventilateur":
		return ring(f, 0, 0, .42)
	case "Micro":
		return [2]float64{.32 * math.Sin(f*math.Pi*4), f*.76 - .45}
	case "Souris":
		return [2]float64{.31 * math.Cos(f*math.Pi), .17 + .20*math.Sin(f*math.Pi)}
	case "Carte mère":
		for z, v := range d.Zones {
			if i < v.Count {
				t := (float64(i) + .5) / float64(v.Count)
				if z < 3 && strings.Contains(strings.ToUpper(v.Name), "ARGB") {
					return ring(t, .32, float64(z-1)*.29, .115)
				}
				return [2]float64{-.4 + .12*float64(z%4), t*.82 - .41}
			}
			i -= v.Count
		}
	case "Ventilateur double", "Ventilateur triple", "Watercooling", "Carte graphique":
		n := 3
		if k == "Ventilateur double" {
			n = 2
		}
		u := f * float64(n)
		p := ring(u-math.Floor(u), 0, 0, .405)
		return [2]float64{(math.Floor(u)+.5+p[0])/float64(n) - .5, p[1]}
	case "Tapis":
		t := f * 6
		switch {
		case t < 2:
			return [2]float64{t/2 - .5, -.5}
		case t < 3:
			return [2]float64{.5, t - 2.5}
		case t < 5:
			return [2]float64{.5 - (t-3)/2, .5}
		default:
			return [2]float64{-.5, 5.5 - t}
		}
	case "Casque":
		side := -.34
		if f >= .5 {
			side = .34
		}
		return ring(2*f, side, .19, .12)
	case "Clavier", "Clavier TKL", "Clavier 75%", "Clavier 65%", "Clavier 60%":
		if is915(d) {
			return keyPoint(d, m, i, pt)
		}
		if len(d.Zones) > 1 && i >= d.Zones[0].Count {
			return [2]float64{pt[0] * .91, -.44}
		}
		return [2]float64{pt[0] * .96, pt[1]*.83 + .05}
	}
	return pt
}
func ring(t, x, y, r float64) [2]float64 {
	return [2]float64{x + r*math.Sin(2*math.Pi*t), y - r*math.Cos(2*math.Pi*t)}
}
func probe(d Device, z, led, ch int) []byte {
	b := make([]byte, 6+4*d.Count)
	le.PutUint32(b, uint32(len(b)))
	le.PutUint16(b[4:], uint16(d.Count))
	offset := 0
	for j, zone := range d.Zones {
		if j == z {
			for i := 0; i < zone.Count && offset+i < d.Count; i++ {
				if led == 0 || i+1 == led {
					b[6+(offset+i)*4+ch] = 100
				}
			}
			break
		}
		offset += zone.Count
	}
	return b
}
