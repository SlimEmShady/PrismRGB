package agent

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func nativeFixture() ([]byte, int, int) {
	b := bytes.Replace(fixture(), []byte("G915"), []byte("Z890 AORUS"), 1)
	le.PutUint32(b[4:], 0)
	le.PutUint16(b[8:], 11)
	start := bytes.Index(b, []byte("Direct")) - 2
	le.PutUint16(b[start-6:], 2)
	boundary := bytes.Index(b, []byte("Keys")) - 4
	extra := staticFixture(64)
	field := bytes.Index(extra, []byte("Static")) - 2
	static := extra[field : bytes.Index(extra, []byte("Keys"))-4]
	le.PutUint16(static[len(static)-2:], 1)
	result := append([]byte{}, b[:boundary]...)
	result = append(result, static...)
	color := len(result)
	result = append(result, 0, 0, 0, 0)
	result = append(result, b[boundary:]...)
	off := bytes.Index(result, []byte("Keys"))
	le.PutUint16(result[off-2:], 10)
	result = bytes.Replace(result, []byte("Keys"), []byte("ARGB_V2_1"), 1)
	le.PutUint32(result, uint32(len(result)))
	return result, start - 4, color
}
func TestNativeOneWrite(t *testing.T) {
	data, active, color := nativeFixture()
	d, e := parse(data)
	if e != nil || !d.NativeFixed || !d.Direct {
		t.Fatal(e, d)
	}
	old := s
	defer func() { s = old }()
	m := defaultMap(0)
	m.Enabled = true
	s = State{Config: Config{BoardFixed: true, On: true, FPS: 24, Profiles: []Style{{Effect: "Vague", Speed: 45, Light: 100, Sat: 100, Palette: []string{"#123456", "#abcdef"}}}, Maps: map[string]Mapping{d.ID: m}}}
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
	reads, writes := 0, 0
	z.SetReadDeadline(time.Now().Add(8500 * time.Millisecond))
	for {
		h := make([]byte, 16)
		if _, e := io.ReadFull(z, h); e != nil {
			t.Fatal(e)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		switch le.Uint32(h[8:]) {
		case 50:
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			reads++
			if reads == 3 {
				data[color] = 0xFF
			}
			newSDK(z).Send(0, 1, data)
			if reads == 3 {
				time.Sleep(100 * time.Millisecond)
				mu.Lock()
				info := s.Boards[d.ID]
				mu.Unlock()
				if writes != 1 || info.Reads != 2 || !info.Native || !strings.Contains(info.Verification, "modifiée") {
					t.Fatal(writes, info)
				}
				t.Log("Native Static once, two checks, external colour change detected")
				return
			}
		case 1101:
			writes++
			if writes != 1 || le.Uint32(b[4:]) != 1 || !bytes.Equal(b[len(b)-4:], []byte{0x12, 0x34, 0x56, 0}) {
				t.Fatal(writes, b)
			}
			le.PutUint32(data[active:], 1)
			copy(data[color:], b[len(b)-4:])
		default:
			t.Fatal("unexpected SDK command", le.Uint32(h[8:]))
		}
	}
}
