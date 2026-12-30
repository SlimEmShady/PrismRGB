package agent

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLoginRepair(t *testing.T) {
	path := `C:\RGB équipe\PrismRGB.exe`
	line := ""
	writes := 0
	r := loginStore{func() (string, error) { return line, nil }, func(v string) error { line = v; writes++; return nil }}
	for i := 0; i < 2; i++ {
		if e := r.ensure(path, true); e != nil {
			t.Fatal(e)
		}
	}
	if line != `"C:\RGB équipe\PrismRGB.exe" --silent` || writes != 1 {
		t.Fatal(line, writes)
	}
	line = "obsolete"
	if e := r.ensure(path, true); e != nil || writes != 2 {
		t.Fatal(e)
	}
	if e := r.ensure(path, false); e != nil || line != "" {
		t.Fatal(e)
	}
	if e := r.ensure(path, false); e != nil || writes != 3 {
		t.Fatal(e)
	}
	r.put = func(string) error { return nil }
	if e := r.ensure(path, true); e == nil {
		t.Fatal("missing verification")
	}
	if _, e := loginCommand(strings.Repeat("a", 260)); e == nil {
		t.Fatal("path too long")
	}
}
func TestUSBInventory(t *testing.T) {
	a := Device{ID: "one", Kind: 0, Count: 128, Direct: true, Zones: []Zone{{"ARGB", 0, 256, 128}}}
	b := a
	if !sameControllers([]Device{a}, []Device{b}) {
		t.Fatal("unnecessary reset")
	}
	b.ID = "two"
	if sameControllers([]Device{a}, []Device{b}) {
		t.Fatal("replacement")
	}
	b = a
	b.Zones = []Zone{{"ARGB", 0, 256, 64}}
	if sameControllers([]Device{a}, []Device{b}) {
		t.Fatal("resize")
	}
}
func TestBoardGuard(t *testing.T) {
	if boardStyle(Style{Effect: "Vague"}, true).Effect != "Dégradé" {
		t.Fatal("hold")
	}
	if isBoard(Device{Kind: 5}) || isBoard(Device{Kind: 6}) {
		t.Fatal("input pacing")
	}
}
func TestBoardSession(t *testing.T)       { exerciseBoard(t, false, false, false) }
func TestFixedBoardSession(t *testing.T)  { exerciseBoard(t, true, false, false) }
func TestFrozenBoard(t *testing.T)        { exerciseBoard(t, false, true, false) }
func TestFailedBoardStartup(t *testing.T) { exerciseBoard(t, false, false, true) }
func TestBootPhase(t *testing.T) {
	now := time.UnixMilli(1000000)
	for _, test := range []struct{ raw, want string }{
		{"", ""}, {"bad,waiting", ""}, {"999999,custom", ""}, {"999999,waiting", "waiting"},
		{"999999,ready", "ready"}, {"999999,skipped", "skipped"}, {"999999,failed", "failed"},
		{"875000,waiting", "failed"}, {"650000,waiting", ""}, {"1050000,waiting", ""},
	} {
		if got := bootPhase(test.raw, now, time.Hour); got != test.want {
			t.Errorf("%s -> %s", test.raw, got)
		}
	}
	if bootPhase("950000,waiting", now, time.Second) != "" {
		t.Fatal("previous boot")
	}
}
func exerciseBoard(t *testing.T, fixed, freeze, failed bool) {
	old := s
	defer func() { s = old }()
	s = State{Inputs: map[string]Input{}}
	if failed {
		s.BootPhase = "failed"
	}
	data := bytes.Replace(fixture(), []byte("G915"), []byte("Z890 AORUS ELITE WIFI7"), 1)
	le.PutUint32(data[4:], 0)
	le.PutUint16(data[8:], uint16(len("Z890 AORUS ELITE WIFI7")+1))
	data = data[:bytes.Index(data, []byte("Keys"))-4]
	data = le.AppendUint16(data, 6)
	for i, name := range []string{"ARGB_V2_1", "ARGB_V2_2", "ARGB_V2_3", "Chipset Accent", "LED_C", "I/O Cover"} {
		count := []int{240, 0, 0, 1, 1, 13}[i]
		data = le.AppendUint16(data, uint16(len(name)+1))
		data = append(data, []byte(name)...)
		data = append(data, 0)
		for _, x := range []int{1, 0, 256, count} {
			data = append(data, word(x)...)
		}
		data = append(data, 0, 0)
	}
	data = le.AppendUint16(data, 255)
	le.PutUint32(data, uint32(len(data)))
	d, e := parse(data)
	if e != nil {
		t.Fatal(e)
	}
	m := defaultMap(0)
	m.Enabled = true
	s.Config = Config{On: true, FPS: 60, Profiles: []Style{{Name: "Vague", Effect: "Vague", Speed: 70, Sat: 100, Light: 100, Palette: []string{"#ff0000", "#0000ff"}}}, Maps: map[string]Mapping{d.ID: m}}
	if fixed {
		s.Config.Profiles[0].Effect = "Fixe"
	}
	s.Config.TowerHold = freeze
	s.Active = 0
	s.Locked = false
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
	defer func() {
		z.Close()
		a.Close()
		refresh()
		<-done
		select {
		case <-reload:
		default:
		}
	}()
	count, modes, reads := 0, 0, 0
	var packets [6]int
	z.SetReadDeadline(time.Now().Add(1400 * time.Millisecond))
	for {
		h := make([]byte, 16)
		if _, err := io.ReadFull(z, h); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			t.Fatal(err)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		if failed && le.Uint32(h[8:]) >= 1000 {
			t.Fatal("board command after failed preparation")
		}
		switch le.Uint32(h[8:]) {
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			reads++
			newSDK(z).Send(0, 1, data)
		case 1100:
			modes++
		case 1050:
			t.Fatal("whole board update")
		case 1051:
			if len(b) < 10 || int(le.Uint32(b)) != len(b) {
				t.Fatal("bad length")
			}
			zone := int(le.Uint32(b[4:]))
			if zone >= 6 || zone == 1 || zone == 2 {
				t.Fatal("empty or unknown zone", zone)
			}
			size := int(le.Uint16(b[8:]))
			if size != d.Zones[zone].Count || len(b) != 10+size*4 || bytes.Equal(b[10:], make([]byte, size*4)) {
				t.Fatal("zone payload", zone, size)
			}
			if fixed && !bytes.Equal(b[10:], bytes.Repeat([]byte{255, 0, 0, 0}, size)) {
				t.Fatal("fixed red mismatched", zone)
			}
			packets[zone]++
			if zone == 0 {
				count++
				if count == 2 && !fixed {
					signalUSB()
				}
			}
		}
	}
	mu.Lock()
	first := s.FirstBoardMillis
	mu.Unlock()
	if failed {
		if reads == 0 || first != 0 {
			t.Fatal("expected inventory only")
		}
		return
	}
	if first == 0 {
		t.Fatal("first board write missing")
	}
	if fixed || freeze {
		if packets != [6]int{1, 0, 0, 1, 1, 1} || modes != 1 {
			t.Fatal(packets, modes)
		}
		t.Log("One write per populated zone", packets)
		return
	}
	if packets[3] != 1 || packets[4] != 1 || packets[5] != 1 {
		t.Fatal(packets)
	}
	t.Logf("%d LED frames, %d mode changes, %d inventories", count, modes, reads)
	if modes != 1 || reads != 2 || count < 20 {
		t.Fatal("stream")
	}
}

func TestServiceStartupRetry(t *testing.T) {
	for _, test := range []struct {
		name                        string
		connected, refresh, waiting bool
		age, want                   time.Duration
	}{
		{"boot", false, false, true, 30 * time.Second, 500 * time.Millisecond},
		{"timeout", false, false, true, 90 * time.Second, 3 * time.Second},
		{"not initial service startup", false, false, false, 0, 3 * time.Second},
		{"handshake failed", true, false, true, 0, 3 * time.Second},
		{"manual refresh", true, true, false, 0, 100 * time.Millisecond},
	} {
		if got := sdkRetry(test.connected, test.refresh, test.waiting, test.age); got != test.want {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}
