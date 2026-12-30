package agent

import (
	"encoding/binary"
	"math"
	"net"
	"strings"
	"time"

	"prism/internal/openrgb"
)

var le = binary.LittleEndian

type request struct {
	ID         string
	Zone, Size int
}

var resize = make(chan request, 1)

func word(i int) []byte { return le.AppendUint32(nil, uint32(i)) }

type sdk struct{ *openrgb.Client }

func newSDK(conn net.Conn) sdk { return sdk{openrgb.New(conn)} }
func (c sdk) run() error       { return c.runSession(false) }

func (c sdk) runSession(settle bool) error { return c.runWithDiscovery(settle, findMouse) }
func (c sdk) runWithDiscovery(settle bool, search func() bool) error {
	if err := c.Send(0, 50, []byte("PrismRGB\x00")); err != nil {
		return err
	}
	n, e := c.Count()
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
	defer mouse.Submit(nil)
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
	changed()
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
			count, err := c.Count()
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
						c.Send(i, 1000, append(word(q.Zone), word(q.Size)...))
					}
				}
			}
			time.Sleep(400 * time.Millisecond)
			return nil
		default:
		}
		now := time.Now()
		if now.Sub(lastCount) > 5*time.Second {
			num, e := c.Count()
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
			changed()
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

		batch := frameBatch{
			now: now, fps: fps, phase: phase, profile: profile, mode: mode,
			active: s.Active, revision: revision, probeID: activeProbe, probeEnabled: s.Config.On && !s.Locked,
			probeLED: s.ProbeLED, probeZone: s.ProbeZone, until: s.Until,
			boardFixed: s.Config.BoardFixed, directFixed: s.Config.DirectFixed, towerHold: s.Config.TowerHold,
		}
		for i, d := range devices {
			f := &outputs[i]
			f.mapping = s.Config.Maps[d.ID]
			if f.mapping.Enabled {
				f.amount = ecoLevel(d, f.mapping, now.UnixMilli())
			}
			if prime != "" && prime == d.ID && !canPrime(d, now) {
				prime = ""
			}
		}
		mu.Unlock()

		wakeAt := batch.render(devices, outputs)
		if err := c.deliver(devices, outputs, batch, deliveryPolicy{holdBoards, mouseCount, prime, previousMode}); err != nil {
			return err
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
			e = newSDK(conn).runSession(settle)
			conn.Close()
		}
		mu.Lock()
		if s.Online {
			changed()
		}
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
