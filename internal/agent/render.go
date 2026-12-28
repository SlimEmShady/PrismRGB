package agent

import (
	"math"
	"strconv"
)

func render(d Device, m Mapping, p Style, amount, t float64) []byte {
	b := make([]byte, 6+d.Count*4)
	le.PutUint32(b, uint32(len(b)))
	le.PutUint16(b[4:], uint16(d.Count))
	if amount == 0 {
		return b
	}
	colors := make([][3]float64, len(p.Palette))
	for i, v := range p.Palette {
		x, _ := strconv.ParseUint(v[1:], 16, 24)
		colors[i] = [3]float64{float64(x >> 16), float64(x >> 8 & 255), float64(x & 255)}
	}
	light := amount * float64(p.Light) / 100
	switch p.Effect {
	case "Respiration":
		light *= .55 + .45*math.Cos(t*2*math.Pi)
		t = 0
	case "Dégradé", "Fixe":
		t = 0
	}
	a := float64(p.Angle) * math.Pi / 180
	r := float64(m.Rotation) * math.Pi / 180
	origin := .5 + (float64(m.X-50)*math.Cos(a)+float64(m.Y-50)*.625*math.Sin(a))/100 + t
	h := float64(m.Height) * .625
	if h == 0 {
		h = float64(m.Width) * ratio(shape(d))
	}
	sin, cos := math.Sincos(a - r)
	for i, pt := range d.Points {
		pt = project(d, m, i, pt)
		x := pt[0]
		if m.Reverse {
			x = -x
		}
		u := origin + (float64(m.Width)*x*cos+h*pt[1]*sin)/100
		if p.Effect == "Fixe" {
			u = 0
		}
		u = math.Abs(math.Mod(math.Abs(u), 2) - 1)
		u = 1 - u
		if p.Effect == "Vague" {
			u = u * u * (3 - 2*u)
		}
		u *= float64(len(colors) - 1)
		lo := int(u)
		hi := min(lo+1, len(colors)-1)
		k := u - float64(lo)
		var rgb [3]float64
		for j := range rgb {
			rgb[j] = colors[lo][j]*(1-k) + colors[hi][j]*k
		}
		gray := .299*rgb[0] + .587*rgb[1] + .114*rgb[2]
		lift := 0.
		if m.Floor > 0 && gray > 0 {
			if gray < 255 {
				lift = math.Max(0, (2.55*float64(m.Floor)-gray)/(255-gray))
			}
		}
		for j, v := range rgb {
			b[6+4*i+j] = byte(math.Round(((gray+(v-gray)*float64(p.Sat)/100)*(1-lift) + 255*lift) * light))
		}
	}
	return b
}

func isBlack(b []byte) bool {
	for _, v := range b[6:] {
		if v != 0 {
			return false
		}
	}
	return true
}
