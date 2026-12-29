package agent

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"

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
	packet := make([]byte, 16+len(b))
	copy(packet, "ORGB")
	le.PutUint32(packet[4:], uint32(i))
	le.PutUint32(packet[8:], uint32(k))
	le.PutUint32(packet[12:], uint32(len(b)))
	copy(packet[16:], b)
	c.SetWriteDeadline(time.Now().Add(time.Second))
	n, e := c.Write(packet)
	if e == nil && n != len(packet) {
		return io.ErrShortWrite
	}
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

type frameKey struct {
	mapping       Mapping
	amount, phase float64
	profile       int
	revision      uint64
}

// State belongs to a single controller for the lifetime of its SDK inventory.
type deviceFrames struct {
	prev, frame                       []byte
	native, lastNative, blue, wasBlue bool
	check                             boardCheck
	hold, sent, next                  time.Time
	primeRevision                     uint64
	primeProfile                      int
	key                               frameKey
}

func (c sdk) runSession(settle bool) error { return c.runWithDiscovery(settle, findMouse) }
func (c sdk) runWithDiscovery(settle bool, search func() bool) error {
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
	mouseCount := 0
	for _, d := range devices {
		if d.G502 {
			mouseCount++
		}
	}
	defer mouse.submit(nil)
	var discovery mouseDiscovery
	var lastMouseActivity int64
	s.MouseSearching = false
	s.MouseSearch = ""
	if mouseCount > 0 {
		s.MouseSearch = "G502 X PLUS détectée dans OpenRGB."
	}
	if mouseCount > 1 {
		s.MouseStatus = "Plusieurs G502 détectées · pilotage suspendu"
	}
	holdBoards := s.BootPhase == "failed"
	s.Online = true
	s.WaitingSDK = false
	if s.SDKStarts == 0 {
		s.FirstSDKMillis = time.Since(start).Milliseconds()
	}
	s.SDKStarts++
	s.Boards = map[string]boardInfo{}
	if stableAfter.IsZero() {
		stableAfter = time.Now().Add(5 * time.Second)
	}
	s.Devices = devices
	if hasModel("Clavier") || missingInput() == "" {
		triedRecovery = false
	}
	if s.ScanResult == "Relecture du matériel…" || strings.HasSuffix(s.ScanResult, " · absence dans OpenRGB.") {
		if missing := missingInput(); missing != "" {
			s.ScanResult = missing + " · absence dans OpenRGB."
		} else {
			s.ScanResult = "Détection terminée."
		}
	}
	s.Status = "OpenRGB connecté"
	for i, d := range devices {
		if mouseCount == 1 {
			syncMouseMapping(s.Config.Maps, d, false)
		}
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
	outputs := make([]deviceFrames, n)
	previousMode := ""
	lastCount := time.Now()
	last := time.Now()
	mu.Lock()
	phase := s.Phase
	mu.Unlock()
	previous := last
	for {
		select {
		case <-searchMouse:
			discovery.request()
		case <-inspectUSB:
			discovery.request()
			count, err := c.count()
			if err != nil || count != n {
				return err
			}
			found, err := c.inventory(count)
			if err != nil || !sameControllers(devices[:n], found) {
				return err
			}
			lastCount = time.Now()
		case <-rescan:
			return c.handleRescan()
		case <-reload:
			return nil
		case q := <-resize:
			for i, d := range devices {
				if !(holdBoards && isBoard(d)) && !d.G502 && d.ID == q.ID && q.Zone >= 0 && q.Zone < len(d.Zones) {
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
		if mouseCount == 0 {
			// Re-arm an exhausted search once on a new activity burst, not every frame.
			at := s.Inputs["Souris"].At
			if at-lastMouseActivity >= 30000 && discovery.attempts >= 3 && !now.Before(discovery.next) {
				discovery.request()
			}
			lastMouseActivity = at
		}
		if mouseCount == 0 && discovery.poll(now, search) {
			d := localMouse()
			devices = append(devices, d)
			outputs = append(outputs, deviceFrames{})
			mouseCount = 1
			s.Devices = devices
			if missingInput() == "" && strings.HasSuffix(s.ScanResult, " · absence dans OpenRGB.") {
				s.ScanResult = ""
			}
			if _, ok := s.Config.Maps[d.ID]; !ok {
				s.Config.Maps[d.ID] = fit(d, n)
			}
		}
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
		if profile.Effect == "Fixe" || profile.Effect == "Dégradé" || !s.Config.On || (s.Locked && s.Config.Lock) {
			fps = min(fps, 10)
		}

		wakeAt := now.Add(time.Second / time.Duration(fps))
		for i, d := range devices {
			f := &outputs[i]
			m := s.Config.Maps[d.ID]
			if prime != "" && prime == d.ID && !canPrime(d, now) {
				prime = ""
			}
			if !f.hold.IsZero() {
				f.key = frameKey{profile: -2}
			}
			f.native = false
			f.blue = false
			p := profile
			if d.G502 && !m.MouseAnimate && (p.Effect == "Vague" || p.Effect == "Respiration") {
				p.Effect = "Dégradé"
			}
			if isBoard(d) {
				p = boardStyle(profile, s.Config.TowerHold)
				if d.Split && s.Config.BoardFixed {
					p.Effect = "Fixe"
				}
			}
			if d.Global && m.Enabled {
				// A single colour sampled at the device centre, no animation stream.
				amount := ecoLevel(d, m, now.UnixMilli())
				k := frameKey{m, amount, 0, s.Active, revision}
				if k != f.key || f.prev == nil {
					f.key = k
					f.frame = solidFrame(d, m, p, amount)
				} else {
					f.frame = f.prev
				}
			} else if d.Direct && d.Count > 0 && m.Enabled {
				amount := ecoLevel(d, m, now.UnixMilli())
				if s.ProbeID == d.ID && s.Until > now.UnixMilli() && s.Config.On && !s.Locked {
					if s.ProbeZone == -1 && isBoard(d) {
						f.blue = true
						f.frame = blueFrame(d.Count)
						f.key = frameKey{amount: 1, profile: -1}
						continue
					}
					f.frame = probe(d, s.ProbeZone, s.ProbeLED, int((s.Until-now.UnixMilli())/1300)%3)
					if is915(d) || d.G502 {
						f.frame = probe(d, s.ProbeZone, s.ProbeLED, 1)
						for j := 7; j < len(f.frame); j += 4 {
							if f.frame[j] != 0 {
								f.frame[j+1] = 160
							}
						}
					}
					f.key = frameKey{amount: 1, profile: -1}
					continue
				}
				f.native = p.Effect == "Fixe" && d.NativeFixed && !s.Config.DirectFixed
				tick := phase
				if amount == 0 || p.Effect == "Fixe" || p.Effect == "Dégradé" {
					tick = 0
				}
				k := frameKey{m, amount, tick, s.Active, revision}
				continuous := f.prev != nil && f.key.revision == revision && f.key.profile == s.Active && f.key.mapping == m && amount > 0 && f.key.amount > 0
				// Wake at the earliest controller deadline. Sampling 20 Hz only on
				// 24 Hz ticks would alternate between 42 and 83 ms intervals.
				if !continuous || amount == 0 {
					f.next = time.Time{}
				}
				if amount > 0 && (p.Effect == "Vague" || p.Effect == "Respiration") {
					ready := due(now, &f.next, capRate(d, m, fps))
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
				f.frame = render(d, m, p, amount, tick)
				if d.Split && mode == "" && tick != 0 {
					freezeAccents(d, m, p, amount, f.frame)
				}
				if continuous && is915(d) && !m.Raw && p.Effect == "Vague" && p.Speed > 0 {
					filterKeyboard(f.frame, f.prev, now.Sub(f.sent))
				}
			} else {
				f.frame = nil
			}
		}
		mu.Unlock()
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
					mouse.submit(b)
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
				if e = c.send(i, 1101, b); e != nil {
					return e
				}
			} else if b != nil && f.native {
				command := append([]byte(nil), d.native...)
				copy(command[len(command)-4:], b[6:10])
				if e = c.send(i, 1101, command); e != nil {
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
						e = c.send(i, 1101, d.pixelMode)
					} else {
						e = c.send(i, 1100, nil)
					}
					if e != nil {
						return e
					}
				}
				split := !f.blue && d.Split && mode != "full"
				if split {
					e = c.writeZones(i, d, b, f.prev, force)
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
		previousMode = mode
		time.Sleep(max(time.Millisecond, time.Until(wakeAt)))
	}
}

// Poll only a missing listener more frequently at login. Once OpenRGB accepts
// TCP, keep the normal backoff on protocol errors and the full inventory checks.
func sdkRetry(connected, refreshed, waitingForService bool, elapsed time.Duration) time.Duration {
	if refreshed {
		return 100 * time.Millisecond
	}
	if !connected && waitingForService && elapsed < 90*time.Second {
		return 500 * time.Millisecond
	}
	return 3 * time.Second
}

func preparingSDK() bool {
	phase := readBootPhase()
	mu.Lock()
	if phase != "" || s.BootPhase == "waiting" || s.BootPhase == "failed" {
		s.BootPhase = phase
	}
	mu.Unlock()
	return phase == "waiting"
}

func engine() {
	for {
		mu.Lock()
		demo := s.Demo
		mu.Unlock()
		if demo {
			return
		}
		// Check again after dialing: the task may have started OpenRGB
		// while DialTimeout was waiting. Never send a packet to the warm-up SDK.
		if preparingSDK() {
			time.Sleep(time.Second)
			continue
		}
		conn, e := net.DialTimeout("tcp", endpoint, time.Second)
		if e == nil {
			if preparingSDK() {
				conn.Close()
				time.Sleep(time.Second)
				continue
			}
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
		delay := sdkRetry(conn != nil, e == nil, s.Integration.Service && s.SDKStarts == 0, time.Since(start))
		mu.Unlock()
		select {
		case <-reload:
		case <-time.After(delay):
		}
	}
}
