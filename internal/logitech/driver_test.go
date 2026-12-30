package logitech

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestHIDMouse(t *testing.T) {
	for _, test := range []string{"ok", "resume", "host", "busy", "profile", "miss", "reject", "timeout", "short", "host-during", "latehost", "retry", "silent", "baseline"} {
		t.Run(test, func(t *testing.T) {
			reads := 0
			claim, release, frames, blocks := 0, 0, 0, 0
			q := func(f, op byte, a ...byte) []byte {
				switch f {
				case 0:
					if op != 0 {
						t.Fatal("root write")
					}
					switch uint16(a[0])<<8 | uint16(a[1]) {
					case 0x8100:
						return []byte{2}
					case 0x8071:
						return []byte{3}
					case 0x8081:
						return []byte{4}
					}
				case 2:
					if op == 2 {
						reads++
						if test == "baseline" && reads > 1 || test == "latehost" && reads > 4 {
							return []byte{2}
						}
						if test == "retry" && reads == 4 || test == "silent" && reads >= 4 && reads <= 6 {
							return nil
						}

						if test == "host" || test == "host-during" && claim > 0 {
							return []byte{2}
						}
						return []byte{1}
					}
					if op == 1 {
						return []byte{0}
					}
					if op == 4 {
						if test == "profile" && claim > 0 {
							return []byte{0, 3}
						}
						return []byte{0, 2}
					}
					t.Fatal("profile write")
				case 3:
					switch op {
					case 5:
						if a[0] == 0 {
							if test == "busy" {
								return []byte{0, 3}
							}
							return []byte{0, 0, 0}
						}
						if bytes.Equal(a, []byte{1, 3, 5}) {
							claim++
							if test == "timeout" {
								return nil
							}
						} else if bytes.Equal(a, []byte{1, 0, 0}) {
							release++
						} else {
							t.Fatal(a)
						}
						return []byte{1, a[1], a[2]}
					case 0:
						if a[0] == 255 {
							return []byte{255, 0, 1}
						}
						if a[1] == 255 {
							return []byte{0, 0, 0, 0, 2}
						}
						return []byte{0, a[1], 0, a[1]}
					case 1:
						if len(a) != 13 || a[12] != 1 || !(a[1] == 1 && a[0] == 0 || a[1] == 2 && a[0] == 255) {
							t.Fatal("persistent", a)
						}
						if test == "reject" {
							return nil
						}
						return []byte{0}
					}
				case 4:
					switch op {
					case 0:
						b := make([]byte, 16)
						b[1] = a[1]
						if a[1] == 0 && test != "miss" {
							b[2] = 254
							b[3] = 1
						}
						return b
					case 1:
						if len(a) != 16 {
							t.Fatal(a)
						}
						for j := 0; j < 4; j++ {
							if a[j*4] != byte(1+blocks%2*4+j) {
								t.Fatal(a)
							}
						}
						for j := 0; j < 4; j++ {
							led := int(a[j*4])
							if !bytes.Equal(a[j*4+1:j*4+4], []byte{byte(led), 2, 3}) {
								t.Fatal(a)
							}
						}
						blocks++
						if test == "short" && blocks == 2 {
							return nil
						}
						return []byte{0}
					case 7:
						if !bytes.Equal(a, make([]byte, 5)) {
							t.Fatal(a)
						}
						frames++
						return []byte{0}
					}
				}
				t.Fatal(f, op, a)
				return nil
			}
			l := &Link{q: q}
			frame := testMouseFrame()
			var err error
			if test == "resume" {
				l.mode, l.zone, l.pixels = 2, 3, 4
				l.profile = []byte{0, 2}
				l.claimed = true
				err = l.resume(&frame)
			} else {
				err = l.begin(&frame)
			}
			if err == nil {
				err = l.check()
			}
			if err == nil {
				for i := 0; i < 60; i++ {
					if err = l.paint(&frame); err != nil {
						break
					}
				}
			}
			l.Release()
			l.Release()
			ok := test == "resume" || test == "ok" || test == "retry"
			if (err == nil) != ok || claim != release || claim > 1 {
				t.Fatal(err, claim, release)
			}
			if ok && (frames != 60 || blocks != 120 || claim != 1) {
				t.Fatal(frames, blocks)
			}
			if !ok && frames != 0 {
				t.Fatal(frames)
			}
			if (test == "host" || test == "busy" || test == "baseline") && claim > 0 {
				t.Fatal("unexpected claim")
			}
		})
	}
}

func testMouseFrame() Frame {
	b := append([]byte{38, 0, 0, 0}, 8, 0)
	for i := 1; i <= 8; i++ {
		b = append(b, byte(i), 2, 3, 0)
	}
	return Frame(b)
}
func TestMouseWorkerRelease(t *testing.T) {
	var hidAccess sync.Mutex
	n := 0
	var status string
	d := Driver{access: &hidAccess, report: func(msg string) { status = msg }, open: func(func() bool) (*Link, error) { n++; return nil, fmt.Errorf("offline") }}
	frame := testMouseFrame()
	d.Submit(frame[:])
	d.step(time.Now())
	d.step(time.Now())
	if n != 1 || status != "offline" {
		t.Fatal(n, status)
	}
	d.Submit(nil)
	d.step(time.Now())
	if !d.retry.IsZero() {
		t.Fatal("retry")
	}
	var closed, released, frames int
	d.link = &Link{claimed: true, zone: 4, pixels: 5, profile: []byte{0, 2}, close: func() { closed++ }, q: func(f, op byte, a ...byte) []byte {
		if f == 4 && op == 5 && a[1] == 0 {
			released++
		} else if f == 5 && op == 7 {
			frames++
		} else if f != 5 || op != 1 {
			t.Fatal(f, op, a)
		}
		return []byte{1}
	}}
	d.Submit(frame[:])
	d.last = d.latest.Load()
	d.verify = time.Now().Add(time.Minute)
	d.step(time.Now())
	frame[6]++
	d.Submit(frame[:])
	hidAccess.Lock()
	d.tick(time.Now())
	hidAccess.Unlock()
	if frames != 0 {
		t.Fatal("overlap with battery probe")
	}
	d.tick(time.Now())
	d.tick(time.Now())
	d.Submit(nil)
	d.tick(time.Now())
	d.tick(time.Now())
	if closed != 1 || released != 1 || frames != 1 {
		t.Fatal(closed, released, frames)
	}
}

func TestWakeResendsUnchangedColor(t *testing.T) {
	count := 0
	link := &Link{claimed: true, mode: 2, zone: 3, pixels: 4, profile: []byte{0, 2}}
	link.q = func(f, op byte, a ...byte) []byte {
		switch {
		case f == 2 && op == 2:
			return []byte{1}
		case f == 2 && op == 4:
			return []byte{0, 2}
		case f == 3 && op == 5 && a[0] == 0:
			return []byte{0, 3}
		case f == 4 && op == 1:
			return []byte{0}
		case f == 4 && op == 7:
			count++
			return []byte{0}
		default:
			t.Fatalf("unexpected command %d %d", f, op)
			return nil
		}
	}
	now := time.Now()
	d := Driver{access: new(sync.Mutex), report: func(string) {}, link: link, retry: now.Add(15 * time.Second), verify: now.Add(10 * time.Second)}
	frame := testMouseFrame()
	d.Submit(frame[:])
	d.last = d.latest.Load()
	d.wake.Store(true)
	d.step(now)
	d.step(now.Add(time.Millisecond * 100))
	if count != 1 {
		t.Fatal(count)
	}
}
