package agent

import (
	"bytes"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// One immutable frame at a time. Slow receiver operations never stall the SDK.
type mouseFrame [6 + 8*4]byte
type mouseDriver struct {
	latest        atomic.Pointer[mouseFrame]
	wake          atomic.Bool
	stopOnce      sync.Once
	cancel, done  chan struct{}
	open          func(func() bool) (*mouseLink, error)
	report        func(string)
	link          *mouseLink
	last          *mouseFrame
	retry, verify time.Time
}

var mouse = &mouseDriver{
	cancel: make(chan struct{}), done: make(chan struct{}),
	open:   openMouse,
	report: func(status string) { mu.Lock(); s.MouseStatus = status; mu.Unlock() },
}

func (w *mouseDriver) submit(b []byte) {
	if len(b) != 38 || le.Uint32(b) != 38 || le.Uint16(b[4:]) != 8 {
		w.latest.Store(nil)
		return
	}
	if f := w.latest.Load(); f != nil && bytes.Equal(f[:], b) {
		return
	}
	f := mouseFrame(b)
	w.latest.Store(&f)
}
func (w *mouseDriver) stopping() bool {
	select {
	case <-w.cancel:
		return true
	default:
		return false
	}
}
func (w *mouseDriver) stop() {
	w.stopOnce.Do(func() { close(w.cancel) })
	select {
	case <-w.done:
	case <-time.After(2500 * time.Millisecond):
	}
}
func (w *mouseDriver) start() {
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
				if w.stopping() {
					return
				}
				w.tick(now)
			}
		}
	}()
}
func (w *mouseDriver) tick(now time.Time) {
	if w.latest.Load() == nil && w.link == nil && w.retry.IsZero() {
		return
	}
	// Battery queries and OpenRGB rescans share the same receiver.
	if hidAccess.TryLock() {
		defer hidAccess.Unlock()
		w.step(now)
	}
}
func (w *mouseDriver) disconnect() bool {
	ok := w.link.release()
	w.link = nil
	w.last = nil
	w.retry = time.Time{}
	return ok
}
func (w *mouseDriver) step(now time.Time) {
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
		w.link, err = w.open(w.stopping)
		if err == nil {
			if w.latest.Load() == nil || w.stopping() {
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
