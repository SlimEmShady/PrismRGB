package agent

import (
	"errors"
	"net"
	"net/http"
	"time"
)

// Repeated notifications and timer checks must not restart OpenRGB.
func setLocked(locked bool) bool {
	mu.Lock()
	changed := s.Locked != locked
	s.Locked = locked
	mu.Unlock()
	if changed && !locked {
		mouse.wake.Store(true)
		scheduleRefresh()
	}
	return changed
}

// Loss of a listener on resume used to end Run and orphan the desktop
// window. Keep the hardware loops running while restoring the local API.
func serveLocal(server *http.Server, listener net.Listener, address string) {
	for {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			return
		}
		for {
			time.Sleep(time.Second)
			listener, err = net.Listen("tcp", address)
			if err == nil {
				break
			}
		}
	}
}
