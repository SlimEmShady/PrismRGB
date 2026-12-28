package agent

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalSwap(t *testing.T) {
	src := os.Getenv("SIM_EXE")
	if src == "" {
		t.Skip("Set SIM_EXE to the Linux simulation executable")
	}
	data, e := os.ReadFile(src)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "PrismRGB.exe")
	if e = backup(target, data, 0700); e != nil {
		t.Fatal(e)
	}
	cfg := []byte(`{"On":true,"FPS":24,"Profiles":[{"Name":"My sunset","Palette":["#aa33ff"],"Light":50}],"Maps":{}}`)
	if e = backup(filepath.Join(dir, "config.json"), cfg, 0600); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(target)
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer cmd.Process.Kill()
	var state State
	for i := 0; i < 30; i++ {
		if local("state", &state) == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if state.Instance == "" || state.Config.Profiles[0].Name != "My sunset" {
		t.Fatal("simulation not active")
	}
	old := state.Instance
	if e = replaceAgent(src, target, fmt.Sprintf("%x", sha256.Sum256(data))); e != nil {
		t.Fatal(e)
	}
	if e = local("state", &state); e != nil || state.Instance == old {
		t.Fatal(e)
	}
	local("quit", nil)
	waitFree()
	paths, _ := filepath.Glob(filepath.Join(dir, "*.bak"))
	if len(paths) != 2 {
		t.Fatal(paths)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if !bytes.Equal(cfg, after) {
		t.Fatal("settings changed")
	}
	if e = replaceAgent(src, target, "bad"); e == nil {
		t.Fatal("bad digest accepted")
	}
}
