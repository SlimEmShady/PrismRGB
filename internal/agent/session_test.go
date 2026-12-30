package agent

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Simulate a WebView suspended after requesting /api/state.
type stalledWriter struct {
	*httptest.ResponseRecorder
	writing, resume chan struct{}
}

func (w stalledWriter) Write(b []byte) (int, error) {
	close(w.writing)
	<-w.resume
	return len(b), nil
}
func TestSuspendedViewDoesNotBlockLighting(t *testing.T) {
	old := s
	defer func() { s = old }()
	w := stalledWriter{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
	done := make(chan struct{})
	go func() { defer close(done); api(w, httptest.NewRequest("POST", "/api/state", nil)) }()
	defer func() { close(w.resume); <-done }()
	select {
	case <-w.writing:
	case <-time.After(time.Second):
		t.Fatal("no state")
	}
	if !mu.TryLock() {
		t.Fatal("suspended client blocks lighting and Windows events")
	}
	mu.Unlock()
}

func TestRestoreListener(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })}
	done := make(chan struct{})
	go func() { defer close(done); serveLocal(server, l, address) }()
	defer server.Close()
	l.Close()
	client := &http.Client{Timeout: time.Second}
	limit := time.Now().Add(4 * time.Second)
	for {
		r, e := client.Get("http://" + address)
		if e == nil {
			r.Body.Close()
			if r.StatusCode != 204 {
				t.Fatal(r.StatusCode)
			}
			break
		}
		if time.Now().After(limit) {
			t.Fatal(e)
		}
		time.Sleep(50 * time.Millisecond)
	}
	server.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reopened on intentional shutdown")
	}
}

func TestG915LockAndCadence(t *testing.T) {
	d, e := parse(fixture())
	if e != nil {
		t.Fatal(e)
	}
	old := s
	oldMouse := mouse
	mouse = newMouseDriver()
	defer func() {
		refreshMu.Lock()
		if pending != nil {
			pending.Stop()
			pending = nil
		}
		refreshMu.Unlock()
		mouse = oldMouse
		s = old
	}()
	m := defaultMap(0)
	m.Enabled, m.NoEco = true, true
	if capRate(d, m, 60) != 20 || capRate(d, m, 10) != 10 || capRate(Device{Kind: 5}, m, 60) != 60 {
		t.Fatal("controller limits")
	}
	s = State{Config: Config{Lock: true, On: true, FPS: 24, Profiles: []Style{{Effect: "Vague", Speed: 100, Light: 100, Sat: 100, Palette: []string{"#ff0000", "#0000ff"}}}, Maps: map[string]Mapping{d.ID: m}}}
	a, z := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- newSDK(a).run() }()
	defer func() { z.Close(); a.Close(); <-done }()
	z.SetReadDeadline(time.Now().Add(4 * time.Second))
	var first, last time.Time
	var shortest, longest time.Duration
	var count int
	for {
		var h [16]byte
		if _, e := io.ReadFull(z, h[:]); e != nil {
			t.Fatal(e, count)
		}
		b := make([]byte, le.Uint32(h[12:]))
		if _, e := io.ReadFull(z, b); e != nil {
			t.Fatal(e)
		}
		switch le.Uint32(h[8:]) {
		case 0:
			newSDK(z).Send(0, 0, word(1))
		case 1:
			newSDK(z).Send(0, 1, fixture())
		case 1050:
			count++
			if count == 1 {
				first = time.Now()
				last = first
				shortest = time.Second
			} else if count <= 21 {
				now := time.Now()
				shortest = min(shortest, now.Sub(last))
				longest = max(longest, now.Sub(last))
				last = now
			}
			if count == 21 {
				elapsed := time.Since(first)
				t.Logf("G915: 20 intervals in %v, global 24 fps, min %v max %v", elapsed, shortest, longest)
				if elapsed < 900*time.Millisecond || elapsed > 1400*time.Millisecond {
					t.Fatal(elapsed)
				}
				if !setLocked(true) || setLocked(true) {
					t.Fatal("lock")
				}
			}
			if count == 22 {
				if !isBlack(b) {
					t.Fatal("lit on lock")
				}
				if !setLocked(false) || setLocked(false) {
					t.Fatal("unlock")
				}
			}
			if count == 23 {
				if isBlack(b) {
					t.Fatal("no light after unlock")
				}
				return
			}
		}
	}
}

func TestG915LateFrame(t *testing.T) {
	next := time.Now()
	late := next.Add(49 * time.Millisecond)
	if !due(late, &next, 20) || due(late.Add(time.Millisecond), &next, 20) {
		t.Fatal("back-to-back writes after stall")
	}
}
