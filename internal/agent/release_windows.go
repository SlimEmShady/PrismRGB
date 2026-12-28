package agent

import (
	"os/exec"
	"path/filepath"

	"time"
)

func askRelease(msg string) bool { return prompt(msg, true) }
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
			checkRelease()
		}
	})
}
