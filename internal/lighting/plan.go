// Package lighting evaluates effects independently of Windows, device discovery
// and transport. A Plan contains no clock or global state.
package lighting

import (
	"math"
	"strconv"
)

type Style struct {
	Builtin                  bool
	Name, Effect, App        string
	Palette                  []string
	Speed, Angle, Light, Sat int
}

type Plan struct {
	origin float64
	offset []float64
	colors [][3]float64
	floor  int
}

// Layout is expressed in effect coordinates. Height already includes the
// aspect ratio of the user’s layout.
type Layout struct {
	X, Y, Width, Rotation, Floor int
	Height                       float64
	Reverse                      bool
}

// Compile projects each LED once, retaining the order used by the controller.
func Compile(p Style, layout Layout, count int, point func(int) [2]float64) Plan {
	colors := make([][3]float64, len(p.Palette))
	for i, v := range p.Palette {
		x, _ := strconv.ParseUint(v[1:], 16, 24)
		colors[i] = [3]float64{float64(x >> 16), float64(x >> 8 & 255), float64(x & 255)}
	}

	a := float64(p.Angle) * math.Pi / 180
	r := float64(layout.Rotation) * math.Pi / 180
	origin := .5 + (float64(layout.X-50)*math.Cos(a)+float64(layout.Y-50)*.625*math.Sin(a))/100
	sin, cos := math.Sincos(a - r)
	offset := make([]float64, count)
	for i := range offset {
		pt := point(i)
		dx := pt[0]
		if layout.Reverse {
			dx = -dx
		}
		offset[i] = (float64(layout.Width)*dx*cos + layout.Height*pt[1]*sin) / 100
	}
	return Plan{origin, offset, colors, layout.Floor}
}

// Paint writes RGBX pixels into a caller-owned buffer of four bytes per LED.
func (plan *Plan) Paint(b []byte, p Style, amount, t float64) {
	clear(b)
	if amount == 0 {
		return
	}
	colors := plan.colors
	light := amount * float64(p.Light) / 100
	switch p.Effect {
	case "Respiration":
		light *= .55 + .45*math.Cos(t*2*math.Pi)
		t = 0
	case "Dégradé", "Fixe":
		t = 0
	}

	origin := plan.origin + t
	for i, offset := range plan.offset {
		u := origin + offset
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
		if plan.floor > 0 && gray > 0 {
			if gray < 255 {
				lift = math.Max(0, (2.55*float64(plan.floor)-gray)/(255-gray))
			}
		}
		for j, v := range rgb {
			b[4*i+j] = byte(math.Round(((gray+(v-gray)*float64(p.Sat)/100)*(1-lift) + 255*lift) * light))
		}
	}
}
