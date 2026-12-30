package agent

import (
	"fmt"
	"strings"

	"prism/internal/logitech"
)

type reader []byte

func (r *reader) take(n int) []byte { v := (*r)[:n]; *r = (*r)[n:]; return v }
func (r *reader) u() int            { return int(le.Uint32(r.take(4))) }
func (r *reader) short() int        { return int(le.Uint16(r.take(2))) }
func (r *reader) str() string       { return strings.TrimRight(string(r.take(r.short())), "\x00") }

// SDK v0 layout, explicitly requested for backwards compatibility.
func parse(r reader) (d Device, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("description SDK invalide")
		}
	}()
	r.u()
	d.Kind = r.u()
	d.Name = r.str()
	r.str()
	r.str()
	serial := r.str()
	loc := r.str()
	d.ID = id(d.Name + serial + loc)
	d.Shape = shape(d)
	d.G502 = d.Kind == 6 && logitech.IsG502(d.Name)
	modes := r.short()
	d.Modes = modes
	d.activeMode = r.u()
	for j := 0; j < modes; j++ {
		raw := r
		name := strings.ToLower(strings.TrimSpace(r.str()))
		r.u()
		flags := r.u()
		r.take(8)
		low, high := r.u(), r.u()
		r.take(12)
		size := len(raw) - len(r)
		colors := r.take(r.short() * 4)
		if j == d.activeMode {
			d.activeName = name
			if len(colors) >= 4 {
				d.activeColor = colors[:3]
			}
		}
		// Never stream to a mode advertising automatic writes to device memory.
		if flags&512 != 0 {
			continue
		}
		if d.G502 {
			continue
		}
		linear := name == "direct" || name == "custom" || name == "per led" || name == "per-led"
		fixed := name == "static" || name == "solid" || name == "fixed" || name == "steady" || name == "static color"
		perLED := flags&32 != 0 && le.Uint32(raw[size-4:]) == 1 && len(colors) == 0
		if (linear && (flags&64 == 0 || flags&32 != 0)) || (fixed && perLED) {
			// SetCustomMode is controller-specific. For named alternatives with
			// an explicit per-LED descriptor, select that exact volatile mode.
			if name == "direct" {
				d.pixelMode = nil
			} else if !d.Direct && perLED && !isBoard(d) {
				d.pixelMode = modePacket(j, raw[:size+2])
			}
			d.Direct = true
			if isBoard(d) && name == "direct" && flags&32 != 0 && le.Uint32(raw[size-4:]) == 1 && len(colors) == 0 {
				// Retain the controller's actual volatile Direct mode description, SDK v0.
				d.directMode = modePacket(j, raw[:size+2])
			}
		} else if (fixed || linear) && flags&64 != 0 && low <= 1 && high >= 1 && (d.solid == nil || fixed && d.native == nil) {
			b := append(word(0), word(j)...)
			b = append(b, raw[:size]...)
			le.PutUint32(b[len(b)-4:], 2)
			b = append(b, 1, 0, 0, 0, 0, 0)
			le.PutUint32(b, uint32(len(b)))
			d.solid = b
			if fixed {
				d.native = b
			}
		}
	}
	d.Global = !d.Direct && d.solid != nil
	zones := r.short()
	for z := 0; z < zones; z++ {
		name := r.str()
		r.u()
		zone := Zone{name, r.u(), r.u(), r.u()}
		d.Zones = append(d.Zones, zone)
		if zone.Count > 65535 || len(d.Points)+zone.Count > 65535 {
			panic("count")
		}
		base := len(d.Points)
		for j := 0; j < zone.Count; j++ {
			d.Points = append(d.Points, [2]float64{(float64(j)+.5)/float64(zone.Count) - .5, 0})
		}
		matrix := reader(r.take(r.short()))
		if len(matrix) > 0 {
			h, w := matrix.u(), matrix.u()
			d.Matrix = d.Matrix || h*w > 0
			if h > 16384 || w > 16384 || h*w > len(matrix)/4 {
				panic("matrix")
			}
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					j := matrix.u()
					if j < zone.Count {
						d.Points[base+j] = [2]float64{(float64(x)+.5)/float64(w) - .5, (float64(y) + .5 - float64(h)/2) / float64(h)}
					}
				}
			}
		}
	}
	d.Count = r.short()
	// SDK provides identity and layout only. HID++ verifies the actual LED map.
	if d.G502 {
		d.Direct = d.Count == 8 && len(d.Zones) == 1 && d.Zones[0].Count == 8
	}
	d.Split = splitBoard(d)
	d.NativeFixed = d.Split && d.native != nil
	if d.Split && len(r) > 0 {
		d.sdkColors = readControllerColors(r, d.Count)
	}
	if is915(d) {
		var names []string
		var codes []uint32
		if len(r) > 0 {
			for i := 0; i < d.Count; i++ {
				names = append(names, r.str())
				codes = append(codes, uint32(r.u()))
			}
		}
		mapKeys(&d, names, codes)
	}
	if len(d.Points) != d.Count {
		d.Points = nil
		for j := 0; j < d.Count; j++ {
			d.Points = append(d.Points, [2]float64{(float64(j)+.5)/float64(d.Count) - .5, 0})
		}
	}
	return
}

func modePacket(index int, descriptor []byte) []byte {
	cmd := append(word(0), word(index)...)
	cmd = append(cmd, descriptor...)
	le.PutUint32(cmd, uint32(len(cmd)))
	return cmd
}
