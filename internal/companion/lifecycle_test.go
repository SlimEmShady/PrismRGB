package companion

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecoveryPolicy(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		code uint32
		last time.Time
		want bool
	}{
		{"clean exit", 0, time.Time{}, false},
		{"session ending", 0xc000013a, time.Time{}, false},
		{"runtime crash", 2, time.Time{}, true},
		{"unexpected termination", 0xffffffff, time.Time{}, true},
		{"rapid second failure", 2, now.Add(-299 * time.Second), false},
		{"after stable session", 2, now.Add(-6 * time.Minute), true},
	} {
		if CanRecover(tc.code, tc.last, now) != tc.want {
			t.Fatal(tc.name)
		}
	}
}

func TestBoundedLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.log")
	if err := os.WriteFile(path, make([]byte, 64<<10), 0600); err != nil {
		t.Fatal(err)
	}
	appendEvent(path, "display-change")
	appendEvent(path, "agent-exit code=0x00000002")
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 512 || !strings.Contains(string(data), "display-change\n") || !strings.HasSuffix(string(data), "agent-exit code=0x00000002\n") {
		t.Fatal(err, len(data))
	}
}
