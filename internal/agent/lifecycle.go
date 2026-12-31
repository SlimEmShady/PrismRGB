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
	changed()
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
	changed()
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

// PowerShell returns only the failed stage. Never forward raw elevated output
// (which can include paths, device IDs or command text) to the web interface.
func policyFailure(code int) error {
	switch code {
	case 41:
		return fmt.Errorf("Demande d’autorisation Windows annulée (41).")
	case 42:
		return fmt.Errorf("Impossible de lancer PowerShell avec les droits administrateur (42).")
	case 43:
		return fmt.Errorf("Lecture des paramètres de démarrage impossible (43).")
	case 44:
		return fmt.Errorf("Le nom de la tâche est déjà utilisé par un autre programme (44).")
	case 45:
		return fmt.Errorf("Service OpenRGB absent ou désactivé (45).")
	case 46:
		return fmt.Errorf("Inventaire USB indisponible (46).")
	case 47:
		return fmt.Errorf("Impossible de sauvegarder le démarrage initial du service (47).")
	case 48:
		return fmt.Errorf("Impossible de préparer la tâche Windows (48).")
	case 49:
		return fmt.Errorf("Échec du passage du service en démarrage différé (49).")
	case 50:
		return fmt.Errorf("Windows n’a pas enregistré la tâche de démarrage (50).")
	case 51:
		return fmt.Errorf("La tâche enregistrée ne correspond pas au démarrage demandé (51).")
	case 52:
		return fmt.Errorf("Windows n’a pas confirmé le mode de démarrage dans le registre (52).")
	case 53:
		return fmt.Errorf("Impossible de restaurer le démarrage du service (53).")
	}
	return fmt.Errorf("Le script de configuration a échoué avant confirmation du démarrage.")
}

// Keep the first pre-preview configuration even if the installer is rerun.
func backupBeforePreview(dir string) error {
	if !strings.Contains(version, "-beta.") {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "config.pre-v2.1.json")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := backup(path, b, 0600); err != nil {
		return err
	}
	return nil
}
