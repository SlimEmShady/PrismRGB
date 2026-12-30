package logitech

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

func IsG502(name string) bool {
	switch strings.Join(strings.Fields(strings.ToUpper(name)), "") {
	case "G502XPLUS", "LOGITECHG502XPLUS", "LOGITECHGG502XPLUS":
		return true
	}
	return false
}

// Logitech HID++ indices are resolved for each receiver connection.
// Mode 1 can be restored before LED control. Never write an onboard profile.
type ledQuery func(feature, op byte, args ...byte) []byte
type Link struct {
	q                          ledQuery
	close                      func()
	mode, zone, pixels, events byte
	profile                    []byte
	claimed                    bool
}

func (l *Link) check() error {
	read := func(op byte, n int) []byte {
		for i := 0; i < 3; i++ {
			if v := l.q(l.mode, op); len(v) >= n {
				return v
			}
		}
		return nil
	}
	m := read(2, 1)
	if len(m) == 0 {
		return fmt.Errorf("Souris sans réponse")
	}
	if m[0] == 2 {
		// Return to the onboard operating mode without writing the profile.
		// Only do this before claiming LEDs. If another client switches modes
		// mid-session, release and reconnect so begin() can recover cleanly.
		if l.claimed {
			return fmt.Errorf("Mode Logitech Host pendant le pilotage · restitution puis reprise automatique")
		}
		l.q(l.mode, 1, 1) // 0x8100 SetMode(Onboard)
		for attempt := 0; attempt < 4; attempt++ {
			time.Sleep(80 * time.Millisecond)
			m = read(2, 1)
			if len(m) > 0 && m[0] == 1 {
				break
			}
		}
	}
	if len(m) == 0 || m[0] != 1 {
		return fmt.Errorf("Le récepteur reste en mode logiciel · vérifie les services Logitech actifs")
	}
	p := read(4, 2)
	if len(p) < 2 {
		return fmt.Errorf("Profil inaccessible")
	}
	if l.profile == nil {
		l.profile = bytes.Clone(p[:2])
	}
	if !bytes.Equal(l.profile, p[:2]) {
		return fmt.Errorf("Changement de profil détecté")
	}
	return nil
}
func (l *Link) identify() error {
	index := func(id uint16) byte {
		b := l.q(0, 0, byte(id>>8), byte(id), 0)
		if len(b) == 0 || b[0] >= 254 {
			return 0
		}
		return b[0]
	}
	m, z, p := index(0x8100), index(0x8071), index(0x8081)
	if m == 0 || z == 0 || p == 0 || m == z || m == p || z == p {
		return fmt.Errorf("Fonctions HID++ incompatibles")
	}
	l.mode, l.zone, l.pixels = m, z, p
	return l.check()
}
func (l *Link) effects() (fixed, count byte, err error) {
	state := l.q(l.zone, 5, 0)
	if len(state) < 3 {
		return 0, 0, fmt.Errorf("État du contrôle LED indisponible")
	}
	// fn5 returns [reserved, software-control flags, event flags]. A previous
	// PrismRGB/OpenRGB session can leave flags behind after an interrupted exit.
	// Release that stale ownership, then verify the device is available before
	// claiming it with the G502-specific notification mask.
	if state[1] != 0 || state[2] != 0 {
		l.q(l.zone, 5, 1, 0, 0)
		cleared := false
		for attempt := 0; attempt < 4; attempt++ {
			time.Sleep(80 * time.Millisecond)
			state = l.q(l.zone, 5, 0)
			if len(state) >= 3 && state[1] == 0 && state[2] == 0 {
				cleared = true
				break
			}
		}
		if !cleared {
			return 0, 0, fmt.Errorf("OpenRGB ou un autre logiciel garde le contrôle des LED")
		}
	}
	l.events = 0
	info := l.q(l.zone, 0, 255, 255, 0)
	if len(info) < 3 || info[2] != 1 {
		return 0, 0, fmt.Errorf("Une zone LED attendue")
	}
	zone := l.q(l.zone, 0, 0, 255, 0)
	if len(zone) < 5 || zone[4] == 0 || zone[4] > 24 {
		return 0, 0, fmt.Errorf("Liste des effets invalide")
	}
	for i := byte(0); i < zone[4]; i++ {
		v := l.q(l.zone, 0, 0, i, 0)
		if len(v) >= 4 && bytes.Equal(v[:4], []byte{0, i, 0, 1}) {
			return i, zone[4], nil
		}
	}
	return 0, 0, fmt.Errorf("Effet fixe introuvable")
}
func (l *Link) verifyLEDs() error {
	// Address 0 and 255 are reserved. Each page contains 112 bits.
	var ids []byte
	for page := 0; page < 3; page++ {
		v := l.q(l.pixels, 0, 0, byte(page))
		if len(v) < 16 || v[0] != 0 || int(v[1]) != page {
			break
		}
		for bit := 0; bit < 112; bit++ {
			k := page*112 + bit
			if k > 0 && k < 255 && v[2+bit/8]&(1<<uint(bit%8)) != 0 {
				ids = append(ids, byte(k))
			}
		}
	}

	if !bytes.Equal(ids, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		return fmt.Errorf("Adresses LED incompatibles")
	}
	return nil
}

// Start the validated v2 sequence using the first rendered colour.
// The effect and frame settings are volatile. Caller always releases the link.
func (l *Link) begin(frame *Frame) error {
	if err := l.identify(); err != nil {
		return err
	}
	fixed, count, err := l.effects()
	if err != nil {
		return err
	}
	if err = l.verifyLEDs(); err != nil {
		return err
	}
	if err = l.check(); err != nil {
		return err
	}
	l.claimed = true
	if b := l.q(l.zone, 5, 1, 3, 5); len(b) < 2 || b[1] != 3 {
		return fmt.Errorf("Contrôle des LED refusé")
	}
	if err = l.check(); err != nil {
		return err
	}
	if l.q(l.zone, 1, 0, fixed, frame[6], frame[7], frame[8], 2, 0, 0, 0, 0, 0, 0, 1) == nil {
		return fmt.Errorf("Initialisation des LED refusée")
	}
	if err = l.check(); err != nil {
		return err
	}
	prep := make([]byte, 13)
	prep[0], prep[1], prep[12] = 255, count, 1
	if l.q(l.zone, 1, prep...) == nil {
		return fmt.Errorf("Préparation des huit LED refusée")
	}
	return l.check()
}
func (l *Link) paint(frame *Frame) error {
	if !l.claimed {
		return fmt.Errorf("Contrôle des LED inactif")
	}
	for j := 0; j < 8; j += 4 {
		var payload [16]byte
		for k := 0; k < 4; k++ {
			off := 6 + 4*(j+k)
			payload[4*k] = byte(j + k + 1)
			copy(payload[4*k+1:], frame[off:off+3])
		}
		if l.q(l.pixels, 1, payload[:]...) == nil {
			return fmt.Errorf("Bloc LED sans réponse")
		}
	}
	if l.q(l.pixels, 7, 0, 0, 0, 0, 0) == nil {
		return fmt.Errorf("Image sans réponse")
	}
	return nil
}
func (l *Link) Release() bool {
	if l == nil {
		return true
	}
	ok := true
	if l.claimed {
		l.claimed = false
		ok = l.q(l.zone, 5, 1, 0, l.events) != nil
	}
	if l.close != nil {
		l.close()
		l.close = nil
	}
	return ok
}

// Called only after checking the onboard profile. Reading 0x8071 is
// independent of the onboard profile: firmware can drop lighting ownership
// while keeping the same profile. Never steal another controller's mode.
func (l *Link) resume(frame *Frame) error {
	state := l.q(l.zone, 5, 0)
	if len(state) < 2 {
		return fmt.Errorf("État LED indisponible au réveil")
	}
	if state[1] == 3 {
		return nil
	}
	l.claimed = false
	if state[1] != 0 {
		return fmt.Errorf("Éclairage occupé au réveil")
	}
	return l.begin(frame)
}

// NewLink connects the HID++ protocol to a platform-owned receiver.
func NewLink(query ledQuery, close func()) *Link { return &Link{q: query, close: close} }
