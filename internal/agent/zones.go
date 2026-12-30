package agent

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// Only opt in boards whose header layout can be mapped without guessing.
func splitBoard(d Device) bool {
	name := strings.ToUpper(d.Name)
	if !isBoard(d) || !d.Direct || !strings.Contains(name, "Z890") || !strings.Contains(name, "AORUS") {
		return false
	}
	total, active := 0, 0
	for _, z := range d.Zones {
		total += z.Count
		if header(z) && z.Count > 0 {
			active++
		}
	}
	return total == d.Count && active > 0
}
func header(z Zone) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(z.Name)), "ARGB_V2_")
}

type boardInfo struct {
	PrimeUntil                                 int64
	PrimeResult                                string
	Entry                                      string
	BlackFrames, Matched, Changed, Unavailable int
	LastResult                                 string
	Native                                     bool
	Verification                               string
	Reads                                      int
	At                                         int64
	Frames                                     int
	NonBlack                                   int
	First                                      string
	Split                                      bool
}

func recordBoard(d Device, b []byte, split, native bool) {
	var sample string
	lit := 0
	for i := 6; i+3 < len(b); i += 4 {
		if b[i]|b[i+1]|b[i+2] != 0 {
			lit++
			if sample == "" {
				sample = fmt.Sprintf("#%02X%02X%02X", b[i], b[i+1], b[i+2])
			}
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if s.Boards == nil {
		s.Boards = map[string]boardInfo{}
	}
	info := s.Boards[d.ID]
	now := time.Now()
	if s.FirstBoardMillis == 0 {
		s.FirstBoardMillis = max(1, now.Sub(start).Milliseconds())
	}
	info.At = now.UnixMilli()
	info.Frames++
	if lit == 0 {
		info.BlackFrames++
	}
	info.NonBlack, info.First, info.Split, info.Native = lit, sample, split, native
	s.Boards[d.ID] = info
}

// The integrated accents use a fixed sample of the current effect. Compute it
// from the current brightness so off, lock, fade and profile changes still apply.
func freezeAccents(d Device, m Mapping, p Style, amount float64, frame []byte) {
	copyAccents(d, frame, render(d, m, p, amount, 0))
}
func copyAccents(d Device, frame, still []byte) {
	pos := 6
	for _, z := range d.Zones {
		end := pos + 4*z.Count
		if !header(z) {
			copy(frame[pos:end], still[pos:end])
		}
		pos = end
	}
}

// SDK v0 UpdateZoneLEDs. Keep original zone indices, including empty headers.
// Send the integrated outputs first and the addressable strip last.
func (c sdk) writeZones(index int, d Device, frame, prev []byte, force bool) error {
	if !splitBoard(d) || len(frame) != 6+4*d.Count {
		return fmt.Errorf("Découpage des zones incohérent")
	}
	for _, argb := range []bool{false, true} {
		offset := 6
		for zone, z := range d.Zones {
			from := offset
			offset += z.Count * 4
			if z.Count == 0 || header(z) != argb {
				continue
			}
			if !force && len(prev) == len(frame) && bytes.Equal(frame[from:offset], prev[from:offset]) {
				continue
			}
			packet := make([]byte, 10+z.Count*4)
			le.PutUint32(packet, uint32(len(packet)))
			le.PutUint32(packet[4:], uint32(zone))
			le.PutUint16(packet[8:], uint16(z.Count))
			copy(packet[10:], frame[from:offset])
			if e := c.Send(index, 1051, packet); e != nil {
				return e
			}
		}
	}
	return nil
}

// Some servers omit the optional LED descriptors. A partial reply should
// disable colour verification, not interrupt RGB output.
func readControllerColors(r reader, count int) []byte {
	for i := 0; i < count; i++ {
		if len(r) < 2 {
			return nil
		}
		size := r.short() + 4
		if len(r) < size {
			return nil
		}
		r.take(size)
	}
	if len(r) < 2 || r.short() != count || len(r) < 4*count {
		return nil
	}
	return r[:4*count]
}

type boardCheck struct {
	Next  time.Time
	Reads int
}

func (v boardCheck) due(t time.Time) bool { return !v.Next.IsZero() && !t.Before(v.Next) }
func compareBoard(current Device, b []byte, native bool) string {
	if native {
		if !current.NativeFixed || current.activeMode != int(le.Uint32(current.native[4:])) {
			return "Mode modifié dans OpenRGB"
		}
		if len(current.activeColor) == 0 {
			return "Mode fixe confirmé, couleur non publiée"
		}
		if !bytes.Equal(current.activeColor, b[6:9]) {
			return "Couleur fixe modifiée dans OpenRGB"
		}
		return "Mode et couleur fixes confirmés dans OpenRGB"
	}
	if current.activeName != "" && current.activeName != "direct" && current.activeName != "custom" && current.activeName != "per led" && current.activeName != "per-led" {
		return "Mode actif dans OpenRGB · " + current.activeName
	}
	if len(current.sdkColors) != len(b)-6 {
		return "Couleurs non publiées par OpenRGB"
	}
	for i := 0; i < len(current.sdkColors); i += 4 {
		if !bytes.Equal(current.sdkColors[i:i+3], b[6+i:9+i]) {
			return "Couleurs différentes dans OpenRGB"
		}
	}
	return "Couleurs confirmées dans OpenRGB"
}
func (c sdk) verifyBoard(i int, d Device, b []byte, native bool, v *boardCheck, now time.Time) error {
	data, e := c.Ask(i, 1, word(0))
	if e != nil {
		return e
	}
	current, e := parse(data)
	if e != nil {
		return e
	}
	if !sameControllers([]Device{d}, []Device{current}) {
		return fmt.Errorf("Carte modifiée pendant la vérification")
	}
	verdict := compareBoard(current, b, native)
	v.Reads++
	v.Next = now.Add(5 * time.Second)
	if v.Reads >= 2 {
		v.Next = time.Time{}
	}
	mu.Lock()
	info := s.Boards[d.ID]
	info.Verification = verdict
	info.Reads++
	switch verdict {
	case "Couleurs confirmées dans OpenRGB", "Mode et couleur fixes confirmés dans OpenRGB":
		info.LastResult = "match"
		info.Matched++
	case "Mode fixe confirmé, couleur non publiée", "Couleurs non publiées par OpenRGB":
		info.LastResult = "unavailable"
		info.Unavailable++
	default:
		info.LastResult = "different"
		info.Changed++
	}
	s.Boards[d.ID] = info
	mu.Unlock()
	return nil
}

// Older releases experimented with native Static and per-zone transfers.
// Keep profile/hold, dimensions, LED counts and activation intact.
func migrateBoard(c *Config) {
	if c.BoardRevision != 0 {
		return
	}
	c.BoardRevision = 1
	c.DirectFixed = true
	c.TowerMode = "full"
}
func blueFrame(count int) []byte {
	b := make([]byte, 6+count*4)
	le.PutUint32(b, uint32(len(b)))
	le.PutUint16(b[4:], uint16(count))
	for i := 6; i < len(b); i += 4 {
		b[i+1] = 42
		b[i+2] = 112
	}
	return b
}

// Re-read on takeover: the user may have changed OpenRGB while the board
// was disabled. Never switch modes when Direct is already active.
func (c sdk) takeDirect(index int, expected Device) error {
	data, e := c.Ask(index, 1, word(0))
	if e != nil {
		return e
	}
	current, e := parse(data)
	if e != nil {
		return e
	}
	if !sameControllers([]Device{expected}, []Device{current}) {
		return fmt.Errorf("Carte modifiée avant la reprise")
	}
	entry := "preserved"
	if current.activeName != "direct" {
		if len(current.directMode) > 0 {
			entry = "explicit"
			e = c.Send(index, 1101, current.directMode)
		} else {
			entry = "custom"
			e = c.Send(index, 1100, nil)
		}
	}
	if e != nil {
		return e
	}
	mu.Lock()
	if s.Boards == nil {
		s.Boards = map[string]boardInfo{}
	}
	info := s.Boards[expected.ID]
	info.Entry = entry
	s.Boards[expected.ID] = info
	mu.Unlock()
	return nil
}

// Called under mu. Limit this path to supported Z890 AORUS grouped Direct.
func canPrime(d Device, t time.Time) bool {
	return d.Split && s.Config.TowerMode == "full" && s.Config.On && !s.Locked && s.Config.Maps[d.ID].Enabled && s.Until <= t.UnixMilli() && !(d.NativeFixed && !s.Config.DirectFixed && (s.Config.BoardFixed || s.Config.Profiles[s.Active].Effect == "Fixe"))
}

// Use an actual colour of the running effect, respecting brightness and off.
func uniformColour(b []byte) []byte {
	if len(b) < 10 || (len(b)-6)%4 != 0 {
		return nil
	}
	for i := 6; i < len(b); i += 4 {
		if b[i]|b[i+1]|b[i+2] != 0 {
			out := bytes.Clone(b)
			for j := 6; j < len(out); j += 4 {
				copy(out[j:j+4], b[i:i+4])
			}
			return out
		}
	}
	return nil
}

// Reapply the volatile Direct mode once even if the SDK already reports it.
// Preload a nonblack colour first when Direct is already selected. Never save.
func (c sdk) primeBoard(index int, d Device, frame []byte) (string, error) {
	data, e := c.Ask(index, 1, word(0))
	if e != nil {
		return "", e
	}
	current, e := parse(data)
	if e != nil {
		return "", e
	}
	if !sameControllers([]Device{d}, []Device{current}) || !current.Split || len(frame) != 6+4*d.Count || isBlack(frame) {
		return "", fmt.Errorf("Initialisation de la carte interrompue")
	}
	if current.activeName == "direct" {
		if e = c.Send(index, 1050, frame); e != nil {
			return "", e
		}
		if len(current.directMode) == 0 {
			return "colour", nil
		}
		return "renewed", c.Send(index, 1101, current.directMode)
	}
	result := "selected"
	if len(current.directMode) > 0 {
		e = c.Send(index, 1101, current.directMode)
	} else {
		result = "custom"
		e = c.Send(index, 1100, nil)
	}
	if e != nil {
		return "", e
	}
	return result, c.Send(index, 1050, frame)
}
func setPrime(id, result string, until time.Time) {
	mu.Lock()
	defer mu.Unlock()
	info := s.Boards[id]
	if result != "" {
		info.PrimeResult = result
		info.Entry = ""
	}
	info.PrimeUntil = 0
	if !until.IsZero() {
		info.PrimeUntil = until.UnixMilli()
	}
	s.Boards[id] = info
}
