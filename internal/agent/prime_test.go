package agent

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func bootBoardFixture() []byte {
	b, _, _ := nativeFixture()
	offset := bytes.Index(b, []byte("Direct")) + 7
	le.PutUint32(b[offset+32:], 1)
	b = b[:bytes.Index(b, []byte("ARGB_V2_1"))-4]
	b = le.AppendUint16(b, 6)
	for i, z := range []string{"ARGB_V2_1", "ARGB_V2_2", "ARGB_V2_3", "Chipset Accent", "LED_C", "I/O Cover"} {
		b = le.AppendUint16(b, uint16(len(z)+1))
		b = append(b, z...)
		b = append(b, 0)
		for _, n := range []int{1, 0, 256, []int{240, 0, 0, 1, 1, 13}[i]} {
			b = append(b, word(n)...)
		}
		b = append(b, 0, 0)
	}
	b = le.AppendUint16(b, 255)
	for i := 0; i < 255; i++ {
		b = append(b, 1, 0, 0, 0, 0, 0, 0)
	}
	b = le.AppendUint16(b, 255)
	b = append(b, make([]byte, 255*4)...)
	le.PutUint32(b, uint32(len(b)))
	return b
}
func TestManualDirectSequence(t *testing.T) {
	data := bootBoardFixture()
	d, e := parse(data)
	if e != nil || !d.Split || len(d.directMode) == 0 {
		t.Fatal(e, d.Name)
	}
	k, _ := parse(fixture())
	old := s
	defer func() { s = old }()
	m := defaultMap(0)
	m.Enabled = true
	s = State{primeID: d.ID, Config: Config{TowerMode: "full", On: true, FPS: 60, Profiles: []Style{{Effect: "Vague", Speed: 67, Light: 100, Sat: 100, Palette: []string{"#ff0000", "#0000ff"}}}, Maps: map[string]Mapping{d.ID: m, k.ID: m}}}
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
	defer func() { z.Close(); a.Close(); <-done }()
	z.SetReadDeadline(time.Now().Add(6 * time.Second))
	var first time.Time
	writes, modes, other := 0, 0, 0
	for {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		idx := int(le.Uint32(h[4:]))
		cmd := le.Uint32(h[8:])
		if idx == 1 {
			if cmd == 1 {
				newSDK(z).Send(1, 1, fixture())
			} else if cmd == 1050 && writes == 1 {
				other++
			}
			continue
		}
		switch cmd {
		case 50:
		case 0:
			newSDK(z).Send(0, 0, word(2))
		case 1:
			newSDK(z).Send(0, 1, data)
		case 1050:
			writes++
			if len(b) != 1026 || isBlack(b) {
				t.Fatal("invalid seed")
			}
			copy(data[len(data)-1020:], b[6:])
			if writes == 1 {
				first = time.Now()
				if !bytes.Equal(b, uniformColour(b)) {
					t.Fatal("animated before mode setup")
				}
			}
			if writes == 2 && (time.Since(first) < 3*time.Second || modes != 1 || other < 5) {
				t.Fatal(time.Since(first), modes, other)
			}
			if writes >= 5 {
				mu.Lock()
				info := s.Boards[d.ID]
				mu.Unlock()
				if info.PrimeResult != "renewed" || info.PrimeUntil != 0 || info.Matched != 1 || info.Entry != "preserved" || info.BlackFrames != 0 || modes != 1 {
					t.Fatal(info)
				}
				t.Log("Direct renewed once, keyboard updates during hold", other)
				return
			}
		case 1101:
			modes++
			if writes != 1 || !bytes.Equal(b, d.directMode) {
				t.Fatal("unexpected mode change")
			}
		default:
			t.Fatal("unexpected board command", cmd)
		}
	}
}
func TestPrimeRespectsOff(t *testing.T) {
	old := s
	defer func() { s = old }()
	d, _ := parse(bootBoardFixture())
	s = State{Config: Config{On: true, TowerMode: "full", Maps: map[string]Mapping{d.ID: {Enabled: true}}, Profiles: []Style{{Effect: "Vague"}}}}
	if !canPrime(d, time.Now()) {
		t.Fatal("not eligible")
	}
	s.Locked = true
	if canPrime(d, time.Now()) || uniformColour(make([]byte, 1026)) != nil {
		t.Fatal("locked or black")
	}
	s.Locked = false
	s.Config.Maps[d.ID] = Mapping{}
	if canPrime(d, time.Now()) {
		t.Fatal("released board")
	}
}
