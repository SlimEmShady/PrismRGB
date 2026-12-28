package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// No credentials in configuration, logs or the local HTTP API.
func githubAuth(ctx context.Context) string {
	for _, base := range []string{os.Getenv("ProgramFiles"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")} {
		if !filepath.IsAbs(base) {
			continue
		}
		path := filepath.Join(base, "GitHub CLI", "gh.exe")
		if _, e := os.Stat(path); e != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, path, "auth", "token", "--hostname", "github.com")
		hide(cmd)
		if b, e := cmd.Output(); e == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}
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
