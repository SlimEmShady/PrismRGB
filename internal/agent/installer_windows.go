package agent

import (
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"prism/installer"
	"prism/internal/companion"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const servicePath = `SYSTEM\CurrentControlSet\Services\OpenRGB`
const machineKey = `SOFTWARE\PrismRGB`

// Read the scheduler's machine-wide handoff without elevating the UI.
func readBootPhase() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, machineKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	if mode, _, _ := k.GetIntegerValue("USBStartup"); mode != 3 {
		return ""
	}
	raw, _, _ := k.GetStringValue("BoardBoot")
	ticks, _, _ := kernel.NewProc("GetTickCount64").Call()
	return bootPhase(raw, time.Now(), time.Duration(ticks)*time.Millisecond)
}

func installedRGB() string {
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")} {
		if base == "" {
			continue
		}
		p := filepath.Join(base, "OpenRGB", "OpenRGB.exe")
		if f, e := os.Stat(p); e == nil && !f.IsDir() {
			return p
		}
	}
	return ""
}
func detectSystem() Integration {
	r := Integration{Installed: installedRGB() != ""}
	if k, e := registry.OpenKey(registry.LOCAL_MACHINE, servicePath, registry.QUERY_VALUE); e == nil {
		r.Service = true
		r.Installed = true
		defer k.Close()
		start, _, _ := k.GetIntegerValue("Start")
		delay, _, _ := k.GetIntegerValue("DelayedAutoStart")
		switch start {
		case 2:
			r.Start = "Automatique"
			if delay == 1 {
				r.Start = "Automatique différé"
			}
		case 3:
			r.Start = "Manuel"
		case 4:
			r.Start = "Désactivé"
		}
	}
	if k, e := registry.OpenKey(registry.LOCAL_MACHINE, machineKey, registry.QUERY_VALUE); e == nil {
		_, _, e = k.GetStringValue("PreviousStart")
		r.Managed = e == nil
		mode, _, _ := k.GetIntegerValue("USBStartup")
		r.Guarded = r.Managed && mode == 3
		r.IT5711 = mode == 2 || mode == 3
		r.Adaptive = r.Managed && (mode == 1 || r.IT5711)
		k.Close()
	}
	if r.Guarded && r.Start == "Automatique différé" {
		r.Start = "Démarrage en deux temps"
	} else if r.Adaptive && r.Start == "Automatique différé" {
		r.Start = "Après stabilisation USB"
	} else if r.Managed && !r.Adaptive && r.Start == "Manuel" {
		r.Start = "À la connexion · 10 s"
	}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		const un = `Software\Microsoft\Windows\CurrentVersion\Uninstall`
		k, e := registry.OpenKey(root, un, registry.ENUMERATE_SUB_KEYS)
		if e != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			sub, err := registry.OpenKey(root, un+`\`+n, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			title, _, _ := sub.GetStringValue("DisplayName")
			if strings.EqualFold(title, "OpenRGB") {
				r.Installed = true
				r.Version, _, _ = sub.GetStringValue("DisplayVersion")
				sub.Close()
				return r
			}
			sub.Close()
		}
	}
	return r
}
func psPath() string {
	return filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
}
func policy(mode string) error {
	if mode != "adaptive" && mode != "guarded" && mode != "restore" && mode != "delayed" {
		return fmt.Errorf("option inconnue")
	}
	// Launch the system PowerShell with a fixed script, elevated only for the service settings.
	wrapper := strings.NewReplacer("__MODE__", mode, "__POLICY__", installer.PolicyScript).Replace(installer.PolicyLauncher)
	cmd := exec.Command(psPath(), "-NoProfile", "-NonInteractive", "-Command", wrapper)
	hide(cmd)
	if err := cmd.Run(); err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return policyFailure(e.ExitCode())
		}
		return policyFailure(42)
	}
	return nil
}
func winget(action string) error {
	path := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe")
	args := []string{action, "--id", "OpenRGB.OpenRGB", "--exact", "--source", "winget", "--accept-source-agreements", "--accept-package-agreements", "--silent", "--disable-interactivity"}
	cmd := exec.Command(path, args...)
	hide(cmd)
	return cmd.Run()
}
func manageSystem(a string) string {
	switch a {
	case "inspect":
		return "Détection terminée."
	case "adaptive", "guarded", "delayed":
		r := detectSystem()
		if !r.Service || r.Start == "Désactivé" {
			return "Service OpenRGB absent ou désactivé."
		}
		if err := policy(a); err != nil {
			return err.Error()
		}
		return "Démarrage configuré pour la prochaine session. Aucun service redémarré."
	case "install", "upgrade":
		before := detectSystem()
		if a == "install" && before.Installed {
			return "OpenRGB est déjà installé."
		}
		if a == "upgrade" && !before.Installed {
			return "Aucune installation Windows reconnue."
		}
		if !prompt("Utiliser WinGet pour "+map[string]string{"install": "installer", "upgrade": "mettre à jour"}[a]+" OpenRGB et ses dépendances officielles (dont PawnIO et Visual C++) ? Windows peut demander une autorisation. L’éclairage peut être interrompu.", true) {
			return "Opération annulée."
		}
		if err := winget(a); err != nil {
			if code, ok := err.(*exec.ExitError); ok && uint32(code.ExitCode()) == 0x8A15002B {
				return "Aucune mise à jour applicable proposée par WinGet."
			}
			return "WinGet indisponible ou opération inachevée (" + err.Error() + "). Vérifie App Installer et la source winget."
		}
		if before.Managed && detectSystem().Service {
			// Never recreate the legacy 10-second task during an OpenRGB upgrade.
			mode := "delayed"
			if before.Guarded {
				mode = "guarded"
			} else if before.Adaptive {
				mode = "adaptive"
			}
			if policy(mode) != nil {
				return "OpenRGB actualisé. Vérifie son mode de démarrage dans Réglages."
			}
		}
		return "Opération WinGet terminée. La détection a été actualisée."
	}
	return ""
}
func previousAgent() string {
	p := runningPath()
	if p == "" {
		line, _ := readLogin()
		p = fromRunLine(line)
	}
	if p != "" && strings.EqualFold(filepath.Base(p), "PrismRGB.exe") {
		if b, e := buildinfo.ReadFile(p); e == nil && b.Path == "prism" {
			return p
		}
	}
	return ""
}
func prepare(remove bool) (bool, error) {
	p := previousAgent()
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "PrismRGB")
	dest := filepath.Join(dir, "PrismRGB.exe")
	if remove && !strings.EqualFold(p, dest) {
		p = ""
	}
	running := p != "" && strings.EqualFold(runningPath(), p)
	if running {
		if err := local("quit", nil); err != nil {
			return false, err
		}
		waitFree()
	}
	if remove {
		_ = loginRegistry.ensure(dest, false)
		if detectSystem().Managed && policy("restore") != nil {
			return false, fmt.Errorf("Restauration du service annulée. La tâche est conservée.")
		}
		return false, nil
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return false, e
	}
	if err := backupBeforePreview(dir); err != nil {
		return false, err
	}
	if p == "" {
		if f, e := os.Stat(filepath.Join(dir, "config.json")); e == nil && !f.IsDir() {
			return false, nil
		}
	}
	return running, importSettings(p, dir)
}
func configure() {
	r := detectSystem()
	if !r.Installed {
		if running, _ := openRGBRunning(); !running {
			if err := winget("install"); err != nil {
				prompt("WinGet n’a pas pu installer OpenRGB ("+err.Error()+"). Tu pourras réessayer depuis Réglages.", false)
			}
		}
	}
	r = detectSystem()
	raw, e := os.ReadFile("config.json")
	var cfg Config
	if e == nil && json.Unmarshal(raw, &cfg) == nil && cfg.valid() {
		if r.Service {
			cfg.OpenRGBMode = "external"
		}
		if cfg.Startup {
			if err := startup(true); err != nil {
				prompt(err.Error(), false)
			}
		}
		if data, e := json.MarshalIndent(cfg, "", "  "); e == nil && os.WriteFile("config.tmp", data, 0600) == nil {
			_ = os.Rename("config.tmp", "config.json")
		}
	}
	if r.Service && r.Managed && !r.Adaptive && r.Start == "À la connexion · 10 s" && prompt("Revenir au démarrage différé d’OpenRGB ?\n\nRecommandé si la tour clignote après redémarrage. La tâche de démarrage à 10 secondes sera supprimée pour tous les utilisateurs. Windows pourra attendre quelques minutes avant de lancer OpenRGB. Choisis Non pour conserver le réglage actuel.", true) {
		if policy("delayed") != nil {
			prompt("Modification non confirmée. Dans Réglages, vérifie le démarrage différé avant de redémarrer Windows.", false)
		}
	}
}
func dispatchSetup() {
	if len(os.Args) != 2 {
		return
	}
	var err error
	switch os.Args[1] {
	case "--prepare":
		// The setup helper reports whether it closed a live agent.
		// Old updaters only pass /S, so this must be decided by the new installer.
		var running bool
		running, err = prepare(false)
		if err == nil && running {
			os.Exit(10)
		}
	case "--uninstall":
		_, err = prepare(true)
	case "--configure":
		exe, _ := os.Executable()
		if err = os.Chdir(filepath.Dir(exe)); err == nil {
			configure()
		}
	default:
		return
	}
	if err != nil {
		prompt(err.Error(), false)
		os.Exit(1)
	}
	os.Exit(0)
}

var uiLock sync.Mutex
var uiChild *os.Process
var uiStopping bool

func closeUI() {
	uiLock.Lock()
	defer uiLock.Unlock()
	uiStopping = true
	if uiChild != nil {
		_ = uiChild.Kill()
	}
}

// After recovery the same WebView stays open, reloads the new instance
// and is still closed normally by Quit, Restart and the installer.
func attachDesktop() {
	p := companion.Parent("PrismRGB-UI.exe")
	if p == nil {
		return
	}
	uiLock.Lock()
	uiChild = p
	uiLock.Unlock()
	go func() {
		_, _ = p.Wait()
		uiLock.Lock()
		if uiChild == p {
			uiChild = nil
		}
		uiLock.Unlock()
	}()
}
func browser() {
	uiLock.Lock()
	if uiStopping {
		uiLock.Unlock()
		return
	}
	if uiChild != nil {
		uiLock.Unlock()
		u("ShowWindow").Call(findUI(), 9)
		u("SetForegroundWindow").Call(findUI())
		return
	}
	exe, _ := os.Executable()
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "PrismRGB-UI.exe"))
	e := cmd.Start()
	if e == nil {
		uiChild = cmd.Process
	}
	uiLock.Unlock()
	if e == nil {
		e = cmd.Wait()
		uiLock.Lock()
		uiChild = nil
		if uiStopping {
			e = nil
		}
		uiLock.Unlock()
	}
	if e != nil {
		shell.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(wide(site))), 0, 0, 1)
	}
}
func findUI() uintptr {
	h, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(wide("PrismRGB"))))
	return h
}
