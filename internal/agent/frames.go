package agent

import "time"

type frameKey struct {
	mapping       Mapping
	amount, phase float64
	profile       int
	revision      uint64
}

// State belongs to a single controller for the lifetime of its SDK inventory.
type deviceFrames struct {
	renderer                          renderer
	mapping                           Mapping
	amount                            float64
	prev, frame                       []byte
	native, lastNative, blue, wasBlue bool
	check                             boardCheck
	hold, sent, next                  time.Time
	primeRevision                     uint64
	primeProfile                      int
	key                               frameKey
}

// All mutable inputs are sampled once under mu. A profile and its palette
// are replaced together on save, never edited by the renderer.
type frameBatch struct {
	now                                              time.Time
	fps, active                                      int
	profile                                          Style
	phase                                            float64
	mode, probeID                                    string
	revision                                         uint64
	probeEnabled, directFixed, boardFixed, towerHold bool
	probeLED, probeZone                              int
	until                                            int64
}

func (batch frameBatch) render(devices []Device, outputs []deviceFrames) time.Time {
	wakeAt := batch.now.Add(time.Second / time.Duration(batch.fps))
	for i, d := range devices {
		f := &outputs[i]
		m := f.mapping
		if !f.hold.IsZero() {
			f.key = frameKey{profile: -2}
		}
		f.native = false
		f.blue = false
		p := batch.profile
		if d.G502 && !m.MouseAnimate && (p.Effect == "Vague" || p.Effect == "Respiration") {
			p.Effect = "Dégradé"
		}
		if isBoard(d) {
			p = boardStyle(batch.profile, batch.towerHold)
			if d.Split && batch.boardFixed {
				p.Effect = "Fixe"
			}
		}
		if d.Global && m.Enabled {
			// A single colour sampled at the device centre, no animation stream.
			amount := f.amount
			k := frameKey{m, amount, 0, batch.active, batch.revision}
			if k != f.key || f.prev == nil {
				f.key = k
				f.frame = solidFrame(d, m, p, amount)
			} else {
				f.frame = f.prev
			}
		} else if d.Direct && d.Count > 0 && m.Enabled {
			amount := f.amount
			if batch.probeID != "" && batch.probeID == d.ID && batch.probeEnabled {
				if batch.probeZone == -1 && isBoard(d) {
					f.blue = true
					f.frame = blueFrame(d.Count)
					f.key = frameKey{amount: 1, profile: -1}
					continue
				}
				f.frame = probe(d, batch.probeZone, batch.probeLED, int((batch.until-batch.now.UnixMilli())/1300)%3)
				if is915(d) || d.G502 {
					f.frame = probe(d, batch.probeZone, batch.probeLED, 1)
					for j := 7; j < len(f.frame); j += 4 {
						if f.frame[j] != 0 {
							f.frame[j+1] = 160
						}
					}
				}
				f.key = frameKey{amount: 1, profile: -1}
				continue
			}
			f.native = p.Effect == "Fixe" && d.NativeFixed && !batch.directFixed
			tick := batch.phase
			if amount == 0 || p.Effect == "Fixe" || p.Effect == "Dégradé" {
				tick = 0
			}
			k := frameKey{m, amount, tick, batch.active, batch.revision}
			continuous := f.prev != nil && f.key.revision == batch.revision && f.key.profile == batch.active && f.key.mapping == m && amount > 0 && f.key.amount > 0
			// Wake at the earliest controller deadline. Sampling 20 Hz only on
			// 24 Hz ticks would alternate between 42 and 83 ms intervals.
			if !continuous || amount == 0 {
				f.next = time.Time{}
			}
			if amount > 0 && (p.Effect == "Vague" || p.Effect == "Respiration") {
				ready := due(batch.now, &f.next, capRate(d, m, batch.fps))
				if f.next.Before(wakeAt) {
					wakeAt = f.next
				}
				if !ready {
					f.frame = f.prev
					continue
				}
			}
			if k == f.key && f.prev != nil {
				f.frame = f.prev
				continue
			}
			f.key = k
			f.frame = f.renderer.draw(d, m, p, amount, tick, f.prev)
			if d.Split && batch.mode == "" && tick != 0 {
				f.renderer.freeze(d, p, amount, f.frame)
			}
			if continuous && is915(d) && !m.Raw && p.Effect == "Vague" && p.Speed > 0 {
				filterKeyboard(f.frame, f.prev, batch.now.Sub(f.sent))
			}
		} else {
			f.frame = nil
		}
	}

	return wakeAt
}
