package agent

import (
	"os/exec"
	"path/filepath"

	"time"
)

// A background launch can offer to open the UI, never to skip the review.
func notifyRelease(v, language string) {
	uiLock.Lock()
	visible := uiChild != nil || uiStopping
	uiLock.Unlock()
	if visible {
		return
	}
	msg := "PrismRGB " + v + " is available. Open PrismRGB to review the update?"
	if language == "fr" {
		msg = "PrismRGB " + v + " est disponible. Ouvrir PrismRGB pour consulter la mise à jour ?"
	}
	if prompt(msg, true) {
		browser()
	}
}
func launchRelease(path string) error {
	cmd := exec.Command(path, "/S")
	cmd.Dir = filepath.Dir(path)
	return cmd.Start()
}
func startReleaseCheck() {
	time.AfterFunc(12*time.Second, func() {
		mu.Lock()
		skip := s.Config.NoUpdates
		mu.Unlock()
		if !skip {
			checkRelease(true)
		}
	})
}
