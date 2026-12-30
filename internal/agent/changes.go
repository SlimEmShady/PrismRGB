package agent

import (
	"net/http"
	"strconv"
	"time"
)

// Guarded by mu. One broadcast wakes all desktops. No subscriber goroutines
// and no allocations per event when the desktop is closed.
var waiting chan struct{}

func changed() {
	s.Change++
	if waiting != nil {
		close(waiting)
		waiting = nil
	}
}

// Keep the original immediate response for tools. A desktop can send the
// last observed change and process ID to wait for an update without losing
// events between requests. Time-based fields use a bounded heartbeat.
func awaitChange(r *http.Request) bool {
	after, err := strconv.ParseUint(r.Header.Get("X-Prism-After"), 10, 64)
	if err != nil {
		return true
	}
	mu.Lock()
	if s.Change != after || s.Instance != r.Header.Get("X-Prism-Instance") {
		mu.Unlock()
		return true
	}
	if waiting == nil {
		waiting = make(chan struct{})
	}
	ch := waiting
	mu.Unlock()
	delay := 4 * time.Second
	if r.Header.Get("X-Prism-Live") == "1" {
		delay = 1200 * time.Millisecond
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-r.Context().Done():
		return false
	case <-ch:
	case <-timer.C:
	}
	return true
}
