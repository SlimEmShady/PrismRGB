package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"prism/internal/companion"
	"time"
)

// The existing desktop window waits on a Windows process handle. There is
// no polling, new service, scheduled task or command exposed to WebView.
func watchAgent(parent *os.Process) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "PrismRGB.exe")
	var last time.Time
	state, err := parent.Wait()
	if err != nil {
		return
	}
	for state != nil {
		code := uint32(state.ExitCode())
		companion.Log(fmt.Sprintf("agent-exit code=0x%08X", code))
		if !companion.CanRecover(code, last, time.Now()) {
			return
		}
		last = time.Now()
		cmd := exec.Command(path, "--recover-ui")
		cmd.Dir = filepath.Dir(path)
		if err := cmd.Start(); err != nil {
			companion.Log("recovery-start-failed")
			return
		}
		_ = cmd.Wait() // A non-zero exit is the event we need to inspect.
		state = cmd.ProcessState
	}
}
