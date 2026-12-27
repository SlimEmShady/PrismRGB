package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"time"
)

var le = binary.LittleEndian

type request struct {
	ID         string
	Zone, Size int
}

var resize = make(chan request, 1)

func word(i int) []byte { return le.AppendUint32(nil, uint32(i)) }

type sdk struct{ net.Conn }

func (c sdk) send(i, k int, b []byte) error {
	h := append([]byte("ORGB"), word(i)...)
	h = append(h, word(k)...)
	h = append(h, word(len(b))...)
	c.SetWriteDeadline(time.Now().Add(time.Second))
	_, e := c.Write(append(h, b...))
	return e
}
func (c sdk) ask(i, k int, data []byte) ([]byte, error) {
	if e := c.send(i, k, data); e != nil {
		return nil, e
	}
	c.SetReadDeadline(time.Now().Add(4 * time.Second))
	h := make([]byte, 16)
	if _, e := io.ReadFull(c, h); e != nil {
		return nil, e
	}
	n := le.Uint32(h[12:])
	if string(h[:4]) != "ORGB" || n > 16<<20 || int(le.Uint32(h[8:])) != k {
		return nil, fmt.Errorf("actualisation SDK")
	}
	b := make([]byte, n)
	_, e := io.ReadFull(c, b)
	return b, e
}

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
		linear := name == "direct" || name == "custom" || name == "per led" || name == "per-led"
		fixed := name == "static" || name == "solid" || name == "fixed" || name == "steady" || name == "static color"
		if (linear && (flags&64 == 0 || flags&32 != 0)) || (name == "static" && flags&32 != 0 && le.Uint32(raw[size-4:]) == 1) {
			d.Direct = true
			if isBoard(d) && name == "direct" && flags&32 != 0 && le.Uint32(raw[size-4:]) == 1 && len(colors) == 0 {
				// Retain the controller's actual volatile Direct mode description, SDK v0.
				cmd := append(word(0), word(j)...)
				cmd = append(cmd, raw[:size+2]...)
				le.PutUint32(cmd, uint32(len(cmd)))
				d.directMode = cmd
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
			if h > 16384 || w > 16384 {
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
func (c sdk) count() (int, error) {
	b, e := c.ask(0, 0, nil)
	if e != nil {
		return 0, e
	}
	if len(b) != 4 || le.Uint32(b) > 256 {
		return 0, fmt.Errorf("réponse SDK incorrecte")
	}
	return int(le.Uint32(b)), nil
}
func (c sdk) run() error { return c.runSession(false) }
func (c sdk) runSession(settle bool) error {
	c.send(0, 50, []byte("PrismRGB\x00"))
	n, e := c.count()
	if e != nil {
		return e
	}
	devices, e := c.inventory(n)
	if e != nil {
		return e
	}
	if settle {
		mu.Lock()
		s.Status = "Vérification des périphériques…"
		mu.Unlock()
		devices, e = c.confirmInventory(devices, 2*time.Second)
		if e != nil {
			return e
		}
		n = len(devices)
	}
	mu.Lock()
	s.Online = true
	s.WaitingSDK = false
	s.SDKStarts++
	s.Boards = map[string]boardInfo{}
	if stableAfter.IsZero() {
		stableAfter = time.Now().Add(5 * time.Second)
	}
	s.Devices = devices
	if s.ScanResult == "Relecture du matériel…" || strings.HasSuffix(s.ScanResult, " · absence dans OpenRGB.") {
		if missing := missingInput(); missing != "" {
			s.ScanResult = missing + " · absence dans OpenRGB."
		} else {
			s.ScanResult = "Détection terminée."
		}
	}
	s.Status = "OpenRGB connecté"
	for i, d := range devices {
		if _, ok := s.Config.Maps[d.ID]; !ok {
			s.Config.Maps[d.ID] = fit(d, i)
		} else if m := s.Config.Maps[d.ID]; m.Height == 0 {
			preset := fit(d, i)
			m.Shape = preset.Shape
			if m.Width == 65 {
				m.Width = preset.Width
				m.Height = preset.Height
				if m.X == 50 && m.Y == defaultMap(i).Y {
					m.X = preset.X
					m.Y = preset.Y
				}
			} else {
				m.Height = max(5, min(100, int(math.Round(float64(m.Width)*ratio(m.Shape)*1.6))))
			}
			s.Config.Maps[d.ID] = m
		}
		s.Config.Maps[d.ID] = migrateKeys(d, s.Config.Maps[d.ID])
	}
	mu.Unlock()
	prev := make([][]byte, n)
	previousMode := ""
	native := make([]bool, n)
	lastNative := make([]bool, n)
	blue, wasBlue := make([]bool, n), make([]bool, n)
	checks := make([]boardCheck, n)
	hold := make([]time.Time, n)
	primeRevision := make([]uint64, n)
	primeProfile := make([]int, n)
	next := make([]time.Time, n)
	sent := make([]time.Time, n)
	lastCount := time.Now()

	type key struct {
		mapping       Mapping
		amount, phase float64
		profile       int
		revision      uint64
	}
	keys := make([]key, n)
	frames := make([][]byte, n)
	last := time.Now()
	mu.Lock()
	phase := s.Phase
	mu.Unlock()
	previous := last
	for {
		select {
		case <-inspectUSB:
			count, err := c.count()
			if err != nil || count != n {
				return err
			}
			found, err := c.inventory(count)
			if err != nil || !sameControllers(devices, found) {
				return err
			}
			lastCount = time.Now()
		case <-rescan:
			return c.recoverDevices()
		case <-reload:
			return nil
		case q := <-resize:
			for i, d := range devices {
				if d.ID == q.ID && q.Zone >= 0 && q.Zone < len(d.Zones) {
					z := d.Zones[q.Zone]
					if q.Size >= z.Min && q.Size <= z.Max && q.Size <= 4096 {
						c.send(i, 1000, append(word(q.Zone), word(q.Size)...))
					}
				}
			}
			time.Sleep(400 * time.Millisecond)
			return nil
		default:
		}
		now := time.Now()
		if now.Sub(lastCount) > 5*time.Second {
			num, e := c.count()
			if e != nil || num != n {
				return e
			}
			lastCount = now
		}
		mu.Lock()
		profile := s.Config.Profiles[s.Active]
		mode := s.Config.TowerMode
		prime := s.primeID
		s.primeID = ""
		activeProbe := ""
		if s.Until > now.UnixMilli() {
			activeProbe = s.ProbeID
		}
		fps := s.Config.FPS
		phase = math.Mod(phase+math.Min(.08, now.Sub(previous).Seconds())*float64(profile.Speed)/200, 2)
		s.Phase = phase
		previous = now
		if profile.Effect == "Fixe" || profile.Effect == "Dégradé" || !s.Config.On {
			fps = min(fps, 10)
		}

		for i, d := range devices {
			m := s.Config.Maps[d.ID]
			if prime != "" && prime == d.ID && !canPrime(d, now) {
				prime = ""
			}
			if !hold[i].IsZero() {
				keys[i] = key{profile: -2}
			}
			native[i] = false
			blue[i] = false
			p := profile
			if isBoard(d) {
				p = boardStyle(profile, s.Config.TowerHold)
				if d.Split && s.Config.BoardFixed {
					p.Effect = "Fixe"
				}
			}
			if d.Global && m.Enabled {
				// A single colour sampled at the device centre, no animation stream.
				amount := ecoLevel(d, m, now.UnixMilli())
				k := key{m, amount, 0, s.Active, revision}
				if k != keys[i] || prev[i] == nil {
					keys[i] = k
					frames[i] = solidFrame(d, m, p, amount)
				} else {
					frames[i] = prev[i]
				}
			} else if d.Direct && d.Count > 0 && m.Enabled {
				amount := ecoLevel(d, m, now.UnixMilli())
				if s.ProbeID == d.ID && s.Until > now.UnixMilli() && s.Config.On && !s.Locked {
					if s.ProbeZone == -1 && isBoard(d) {
						blue[i] = true
						frames[i] = blueFrame(d.Count)
						keys[i] = key{amount: 1, profile: -1}
						continue
					}
					frames[i] = probe(d, s.ProbeZone, s.ProbeLED, int((s.Until-now.UnixMilli())/1300)%3)
					if is915(d) {
						frames[i] = probe(d, s.ProbeZone, s.ProbeLED, 1)
						for j := 7; j < len(frames[i]); j += 4 {
							if frames[i][j] != 0 {
								frames[i][j+1] = 160
							}
						}
					}
					keys[i] = key{amount: 1, profile: -1}
					continue
				}
				native[i] = p.Effect == "Fixe" && d.NativeFixed && !s.Config.DirectFixed
				tick := phase
				if amount == 0 || p.Effect == "Fixe" || p.Effect == "Dégradé" {
					tick = 0
				}
				k := key{m, amount, tick, s.Active, revision}
				continuous := prev[i] != nil && keys[i].revision == revision && keys[i].profile == s.Active && keys[i].mapping == m && amount > 0 && keys[i].amount > 0
				if is915(d) || eco(d, m) {
					rate := capRate(d, m, fps)
					if !continuous {
						next[i] = time.Time{}
					}
					if amount > 0 && !due(now, &next[i], min(fps, rate)) {
						frames[i] = prev[i]
						continue
					}
				}
				if k == keys[i] && prev[i] != nil {
					frames[i] = prev[i]
					continue
				}
				keys[i] = k
				frames[i] = render(d, m, p, amount, tick)
				if d.Split && mode == "" && tick != 0 {
					freezeAccents(d, m, p, amount, frames[i])
				}
				if continuous && is915(d) && !m.Raw && p.Effect == "Vague" && p.Speed > 0 {
					filterKeyboard(frames[i], prev[i], now.Sub(sent[i]))
				}
			} else {
				frames[i] = nil
			}
		}
		mu.Unlock()
		for i, b := range frames {
			d := devices[i]
			if !hold[i].IsZero() {
				if now.Before(hold[i]) && activeProbe != d.ID && b != nil && !isBlack(b) && !native[i] && !blue[i] && mode == "full" && keys[i].revision == primeRevision[i] && keys[i].profile == primeProfile[i] {
					if checks[i].due(now) {
						if e := c.verifyBoard(i, d, prev[i], false, &checks[i], now); e != nil {
							return e
						}
					}
					continue
				}
				hold[i] = time.Time{}
				setPrime(d.ID, "", time.Time{})
				prev[i] = nil
				checks[i] = boardCheck{}
			}
			if prime != "" && prime == d.ID && !native[i] && !blue[i] && d.Split && mode == "full" {
				if seed := uniformColour(b); seed != nil {
					result, err := c.primeBoard(i, d, seed)
					if err != nil {
						return err
					}
					sent[i] = time.Now()
					hold[i] = sent[i].Add(3 * time.Second)
					primeRevision[i], primeProfile[i] = keys[i].revision, keys[i].profile
					setPrime(d.ID, result, hold[i])
					recordBoard(d, seed, false, false)
					prev[i] = seed
					keys[i] = key{revision: primeRevision[i], profile: primeProfile[i]}
					checks[i] = boardCheck{Next: sent[i].Add(2 * time.Second)}
					lastNative[i], wasBlue[i] = false, false
					continue
				}
			}
			same := bytes.Equal(prev[i], b)
			force := blue[i] != wasBlue[i] || d.Split && (lastNative[i] != native[i] || (!native[i] && previousMode != mode))
			// The server still holds the previous frame at this point, even when
			// a different frame is ready. Never compare with unsent colours.
			if b != nil && prev[i] != nil && !force && d.Split && checks[i].due(now) {
				if e := c.verifyBoard(i, d, prev[i], lastNative[i], &checks[i], now); e != nil {
					return e
				}
			}
			if same && !force {
				continue
			}
			if b != nil && devices[i].Global {
				if prev[i] != nil && now.Sub(sent[i]) < 500*time.Millisecond && keys[i].amount > 0 {
					keys[i] = key{}
					continue
				}
				if e = c.send(i, 1101, b); e != nil {
					return e
				}
			} else if b != nil && native[i] {
				command := append([]byte(nil), d.native...)
				copy(command[len(command)-4:], b[6:10])
				if e = c.send(i, 1101, command); e != nil {
					return e
				}
				recordBoard(d, b, false, true)
			} else if b != nil {
				if d.Split && mode == "full" {
					if prev[i] == nil || lastNative[i] || previousMode != mode {
						if e = c.takeDirect(i, d); e != nil {
							return e
						}
					}
				} else if blue[i] != wasBlue[i] || lastNative[i] || prev[i] == nil || (keys[i].amount > 0 && isBlack(prev[i])) {
					if e = c.send(i, 1100, nil); e != nil {
						return e
					}
				}
				split := !blue[i] && d.Split && mode != "full"
				if split {
					e = c.writeZones(i, d, b, prev[i], force)
				} else {
					e = c.send(i, 1050, b)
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
					checks[i] = boardCheck{}
				} else if prev[i] == nil || force {
					checks[i] = boardCheck{Next: now.Add(2 * time.Second)}
				} else if checks[i].Next.IsZero() {
					// Stop polling static output after two checks. Sample moving frames
					// at a lower rate once the initial two checks are complete.
					checks[i].Next = now.Add(15 * time.Second)
				}
			}
			wasBlue[i] = blue[i]
			lastNative[i] = native[i]
			prev[i] = b
			sent[i] = time.Now()
		}
		previousMode = mode
		time.Sleep(max(time.Millisecond, time.Second/time.Duration(fps)-time.Since(now)))
	}
}
func engine() {
	for {
		mu.Lock()
		demo := s.Demo
		mu.Unlock()
		if demo {
			return
		}
		conn, e := net.DialTimeout("tcp", endpoint, time.Second)
		if e == nil {
			mu.Lock()
			settle := s.SDKStarts == 0 || s.ScanResult == "Relecture du matériel…"
			mu.Unlock()
			e = sdk{conn}.runSession(settle)
			conn.Close()
		}
		mu.Lock()
		s.Online = false
		if s.Ready {
			s.Status = "SDK hors ligne"
		} else {
			s.Status = "OpenRGB à préparer"
		}
		if e == nil {
			s.Status = "Actualisation…"
		}
		mu.Unlock()
		delay := 3 * time.Second
		if e == nil {
			delay = 100 * time.Millisecond
		}
		select {
		case <-reload:
		case <-time.After(delay):
		}
	}
}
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
	for i, pt := range d.Points {
		pt = project(d, m, i, pt)
		x := pt[0]
		if m.Reverse {
			x = -x
		}
		u := origin + (float64(m.Width)*x*math.Cos(a-r)+h*pt[1]*math.Sin(a-r))/100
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
