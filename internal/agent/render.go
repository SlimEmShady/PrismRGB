package agent

import "prism/internal/lighting"

// A renderer belongs to exactly one device in one immutable SDK inventory.
// Inventory changes create new renderers, including changes in physical LED order.
type renderer struct {
	plan                 lighting.Plan
	mapping              Mapping
	angle                int
	palette              [12]string
	buffers              [2][]byte
	still                []byte
	stillAmount          float64
	stillEffect          string
	stillLight, stillSat int
}

func (r *renderer) prepare(d Device, m Mapping, p Style) {
	var palette [12]string
	copy(palette[:], p.Palette)
	if r.buffers[0] != nil && r.mapping == m && r.angle == p.Angle && r.palette == palette {
		return
	}
	r.mapping, r.angle, r.palette = m, p.Angle, palette
	h := float64(m.Height) * .625
	if h == 0 {
		h = float64(m.Width) * ratio(shape(d))
	}
	layout := lighting.Layout{X: m.X, Y: m.Y, Width: m.Width, Height: h, Rotation: m.Rotation, Floor: m.Floor, Reverse: m.Reverse}
	r.plan = lighting.Compile(p, layout, len(d.Points), func(i int) [2]float64 {
		return project(d, m, i, d.Points[i])
	})
	if r.buffers[0] == nil {
		size := 6 + d.Count*4
		storage := make([]byte, 2*size)
		r.buffers = [2][]byte{storage[:size:size], storage[size:]}
		for _, b := range r.buffers {
			le.PutUint32(b, uint32(size))
			le.PutUint16(b[4:], uint16(d.Count))
		}
	}
	r.still = nil
}

// The last transmitted frame remains valid even when a write was skipped.
// Toggling buffers on every render would overwrite it after two identical frames.
func (r *renderer) draw(d Device, m Mapping, p Style, amount, t float64, previous []byte) []byte {
	r.prepare(d, m, p)
	b := r.buffers[0]
	if len(previous) > 0 && &previous[0] == &b[0] {
		b = r.buffers[1]
	}
	r.plan.Paint(b[6:], p, amount, t)
	return b
}

func (r *renderer) freeze(d Device, p Style, amount float64, b []byte) {
	if r.still == nil || r.stillAmount != amount || r.stillEffect != p.Effect || r.stillLight != p.Light || r.stillSat != p.Sat {
		if r.still == nil {
			r.still = make([]byte, len(b))
		}
		r.plan.Paint(r.still[6:], p, amount, 0)
		r.stillAmount, r.stillEffect, r.stillLight, r.stillSat = amount, p.Effect, p.Light, p.Sat
	}
	copyAccents(d, b, r.still)
}

func render(d Device, m Mapping, p Style, amount, t float64) []byte {
	var r renderer
	return r.draw(d, m, p, amount, t, nil)
}

func isBlack(b []byte) bool {
	for _, v := range b[6:] {
		if v != 0 {
			return false
		}
	}
	return true
}
