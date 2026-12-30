package agent

import (
	"bytes"
	"time"
)

type deliveryPolicy struct {
	holdBoards          bool
	mouseCount          int
	prime, previousMode string
}

// Each transport consumes a complete batch. Keep prev pinned until a write
// succeeds so controller readback always compares against transmitted bytes.
func (c sdk) deliver(devices []Device, outputs []deviceFrames, batch frameBatch, policy deliveryPolicy) error {
	var e error
	now, mode, activeProbe := batch.now, batch.mode, batch.probeID
	holdBoards, mouseCount, prime, previousMode := policy.holdBoards, policy.mouseCount, policy.prime, policy.previousMode

	for i := range outputs {
		f := &outputs[i]
		b := f.frame
		d := devices[i]
		if holdBoards && isBoard(d) {
			continue
		}
		// Never send SDK colours or mode changes to a G502 X PLUS, even at wake.
		if d.G502 {
			if mouseCount == 1 {
				mouse.Submit(b)
			}
			f.prev = b
			continue
		}
		if !f.hold.IsZero() {
			if now.Before(f.hold) && activeProbe != d.ID && b != nil && !isBlack(b) && !f.native && !f.blue && mode == "full" && f.key.revision == f.primeRevision && f.key.profile == f.primeProfile {
				if f.check.due(now) {
					if e := c.verifyBoard(i, d, f.prev, false, &f.check, now); e != nil {
						return e
					}
				}
				continue
			}
			f.hold = time.Time{}
			setPrime(d.ID, "", time.Time{})
			f.prev = nil
			f.check = boardCheck{}
		}
		if prime != "" && prime == d.ID && !f.native && !f.blue && d.Split && mode == "full" {
			if seed := uniformColour(b); seed != nil {
				result, err := c.primeBoard(i, d, seed)
				if err != nil {
					return err
				}
				f.sent = time.Now()
				f.hold = f.sent.Add(3 * time.Second)
				f.primeRevision, f.primeProfile = f.key.revision, f.key.profile
				setPrime(d.ID, result, f.hold)
				recordBoard(d, seed, false, false)
				f.prev = seed
				f.key = frameKey{revision: f.primeRevision, profile: f.primeProfile}
				f.check = boardCheck{Next: f.sent.Add(2 * time.Second)}
				f.lastNative, f.wasBlue = false, false
				continue
			}
		}
		same := bytes.Equal(f.prev, b)
		force := f.blue != f.wasBlue || d.Split && (f.lastNative != f.native || (!f.native && previousMode != mode))
		// The server still holds the previous frame at this point, even when
		// a different frame is ready. Never compare with unsent colours.
		if b != nil && f.prev != nil && !force && d.Split && f.check.due(now) {
			if e := c.verifyBoard(i, d, f.prev, f.lastNative, &f.check, now); e != nil {
				return e
			}
		}
		if same && !force {
			continue
		}
		if b != nil && devices[i].Global {
			if f.prev != nil && now.Sub(f.sent) < 500*time.Millisecond && f.key.amount > 0 {
				f.key = frameKey{}
				continue
			}
			if e = c.Send(i, 1101, b); e != nil {
				return e
			}
		} else if b != nil && f.native {
			command := append([]byte(nil), d.native...)
			copy(command[len(command)-4:], b[6:10])
			if e = c.Send(i, 1101, command); e != nil {
				return e
			}
			recordBoard(d, b, false, true)
		} else if b != nil {
			if d.Split && mode == "full" {
				if f.prev == nil || f.lastNative || previousMode != mode {
					if e = c.takeDirect(i, d); e != nil {
						return e
					}
				}
			} else if f.blue != f.wasBlue || f.lastNative || f.prev == nil || (f.key.amount > 0 && isBlack(f.prev)) {
				if d.pixelMode != nil {
					e = c.Send(i, 1101, d.pixelMode)
				} else {
					e = c.Send(i, 1100, nil)
				}
				if e != nil {
					return e
				}
			}
			split := !f.blue && d.Split && mode != "full"
			if split {
				e = c.writeZones(i, d, b, f.prev, force)
			} else {
				e = c.Send(i, 1050, b)
			}
			if e != nil {
				return e
			}
			if isBoard(d) {
				recordBoard(d, b, split, false)
			}
		}
		if d.Split {
			if b == nil {
				f.check = boardCheck{}
			} else if f.prev == nil || force {
				f.check = boardCheck{Next: now.Add(2 * time.Second)}
			} else if f.check.Next.IsZero() {
				// Stop polling static output after two checks. Sample moving frames
				// at a lower rate once the initial two checks are complete.
				f.check.Next = now.Add(15 * time.Second)
			}
		}
		f.wasBlue = f.blue
		f.lastNative = f.native
		f.prev = b
		f.sent = time.Now()
	}

	return nil
}
