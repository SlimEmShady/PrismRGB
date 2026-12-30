package logitech

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// One immutable frame at a time. Slow receiver operations never stall the SDK.
type Frame [6 + 8*4]byte
type Driver struct {
	access        *sync.Mutex
	latest        atomic.Pointer[Frame]
	wake          atomic.Bool
	stopOnce      sync.Once
	cancel, done  chan struct{}
	open          func(func() bool) (*Link, error)
	report        func(string)
	link          *Link
	last          *Frame
	retry, verify time.Time
}

func NewDriver(access *sync.Mutex, open func(func() bool) (*Link, error), report func(string)) *Driver {
	return &Driver{access: access, open: open, report: report, cancel: make(chan struct{}), done: make(chan struct{})}
}
func (w *Driver) Wake()             { w.wake.Store(true) }
func (w *Driver) WakePending() bool { return w.wake.Load() }
func (w *Driver) Latest() *Frame    { return w.latest.Load() }
func isBlack(frame []byte) bool {
	for _, v := range frame[6:] {
		if v != 0 {
			return false
		}
	}
	return true
}
func (w *Driver) Submit(b []byte) {
	if len(b) != 38 || binary.LittleEndian.Uint32(b) != 38 || binary.LittleEndian.Uint16(b[4:]) != 8 {
		w.latest.Store(nil)
		return
	}
	if f := w.latest.Load(); f != nil && bytes.Equal(f[:], b) {
		return
	}
	f := Frame(b)
	w.latest.Store(&f)
}
func (w *Driver) Stopping() bool {
	select {
	case <-w.cancel:
		return true
	default:
		return false
	}
}
func (w *Driver) Stop() {
	w.stopOnce.Do(func() { close(w.cancel) })
	select {
	case <-w.done:
	case <-time.After(2500 * time.Millisecond):
	}
}
func (w *Driver) Start() {
	go func() {
		defer close(w.done)
		defer w.disconnect()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-w.cancel:
				return
			case now := <-ticker.C:
				if w.Stopping() {
					return
				}
				w.tick(now)
			}
		}
	}()
}
func (w *Driver) tick(now time.Time) {
	if w.latest.Load() == nil && w.link == nil && w.retry.IsZero() {
		return
	}
	// Battery queries and OpenRGB rescans share the same receiver.
	if w.access.TryLock() {
		defer w.access.Unlock()
		w.step(now)
	}
}
func (w *Driver) disconnect() bool {
	ok := w.link.Release()
	w.link = nil
	w.last = nil
	w.retry = time.Time{}
	return ok
}
func (w *Driver) step(now time.Time) {
	frame := w.latest.Load()
	if frame == nil {
		if w.disconnect() {
			w.report("")
		} else {
			w.report("Restitution non confirmée · rebranche le récepteur")
		}
		return
	}
	woke := !isBlack(frame[:]) && w.wake.Swap(false)
	if !woke && now.Before(w.retry) {
		return
	}
	var err error
	if w.link == nil {
		w.report("Connexion HID++…")
		w.link, err = w.open(w.Stopping)
		if err == nil {
			if w.latest.Load() == nil || w.Stopping() {
				w.disconnect()
				return
			}
			err = w.link.begin(frame)
		}
	}
	if current := w.latest.Load(); current != nil {
		frame = current
	} else {
		w.disconnect()
		return
	}
	changed := frame != w.last
	resumed := w.last != nil && !isBlack(frame[:]) && (woke || isBlack(w.last[:]))
	if resumed {
		changed = true
	}
	verify := w.last == nil || now.After(w.verify) || resumed
	if err == nil && verify && w.last != nil && (changed || !isBlack(frame[:])) {
		err = w.link.check()
		if err == nil && resumed {
			err = w.link.resume(frame)
		}
	}
	if err == nil && changed {
		err = w.link.paint(frame)
		if err == nil && w.last == nil {
			err = w.link.check()
		}
	}
	if err != nil {
		msg := err.Error()
		if !w.disconnect() {
			msg += " · restitution non confirmée"
		}
		w.report(msg)
		delay := 15 * time.Second
		if woke || resumed {
			delay = time.Second
		}
		w.retry = time.Now().Add(delay)
		return
	}
	if verify {
		w.verify = now.Add(10 * time.Second)
	}
	if w.last == nil || resumed || isBlack(frame[:]) != isBlack(w.last[:]) {
		state := "couleurs acceptées"
		if isBlack(frame[:]) {
			state = "trame noire · vérifie la veille et la luminosité"
		}
		w.report(fmt.Sprintf("HID++ actif · profil embarqué %02X-%02X · %s", w.link.profile[0], w.link.profile[1], state))
	}
	w.last = frame
}
