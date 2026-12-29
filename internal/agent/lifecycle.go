package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

var managing atomic.Bool

type Integration struct {
	Service, Managed, Installed, Busy bool
	Adaptive, Guarded, IT5711         bool
	Start, Result, Version            string
}

func managedAction(a string) bool {
	switch a {
	case "adaptive", "guarded", "delayed", "install", "upgrade", "inspect":
		return true
	}
	return false
}
func manage(a string) {
	if !managing.CompareAndSwap(false, true) {
		return
	}
	mu.Lock()
	s.Integration.Busy = true
	s.Integration.Result = "Opération en cours…"
	mu.Unlock()
	status := manageSystem(a)
	result := detectSystem()
	result.Result = status
	mu.Lock()
	s.Integration = result
	if result.Service {
		s.Config.OpenRGBMode = "external"
		s.Ready = true
		s.WaitingSDK = false
	}
	managing.Store(false)
	mu.Unlock()
	if a == "install" && result.Installed && !result.Service {
		go connectLocal(false)
	}
}
func importSettings(source, dir string) error {
	dst := filepath.Join(dir, "config.json")
	if _, e := os.Stat(dst); e == nil {
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	cfg := s.Config
	cfg.Startup = true
	if source != "" {
		b, e := os.ReadFile(filepath.Join(filepath.Dir(source), "config.json"))
		if e == nil {
			var old Config
			if json.Unmarshal(b, &old) != nil || !old.valid() {
				return fmt.Errorf("Configuration précédente invalide. Original conservé.")
			}
			cfg = old
			migrateBoard(&cfg)
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	if detectSystem().Service {
		cfg.OpenRGBMode = "external"
	} else if cfg.OpenRGBMode == "portable" {
		cfg.OpenRGBMode = ""
	}
	b, e := json.MarshalIndent(cfg, "", "  ")
	if e != nil {
		return e
	}
	return backup(dst, b, 0600)
}
func fromRunLine(line string) string {
	p := strings.TrimSuffix(strings.TrimSpace(line), " --silent")
	p = strings.Trim(p, "\"")
	if !filepath.IsAbs(p) || !strings.EqualFold(filepath.Base(p), "PrismRGB.exe") {
		return ""
	}
	return p
}
