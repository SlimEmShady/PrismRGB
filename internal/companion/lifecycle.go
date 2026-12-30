// Package companion coordinates the desktop and lighting processes.
package companion

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Never use an expired HTTP request or lack of input as a reason to restart.
// A second abnormal exit within five minutes needs manual attention.
func CanRecover(code uint32, last, now time.Time) bool {
	const controlCExit = 0xc000013a
	return code != 0 && code != controlCExit && (last.IsZero() || now.Sub(last) >= 5*time.Minute)
}

// Only lifecycle events, never input data, USB identifiers or settings.
func Log(event string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	appendEvent(filepath.Join(filepath.Dir(exe), "session.log"), event)
}

func appendEvent(path, event string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() >= 64<<10 {
		_ = f.Truncate(0)
	}
	fmt.Fprintf(f, "%s pid=%d %s\n", time.Now().Format(time.RFC3339), os.Getpid(), event)
}
