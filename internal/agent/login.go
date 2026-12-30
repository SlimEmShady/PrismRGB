package agent

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf16"
)

func loginCommand(path string) (string, error) {
	if path == "" || strings.ContainsAny(path, "\x00\"") {
		return "", fmt.Errorf("Chemin de lancement invalide.")
	}
	line := `"` + path + `" --silent`
	if len(utf16.Encode([]rune(line))) > 260 {
		return "", fmt.Errorf("Chemin de démarrage trop long. Déplace PrismRGB dans un dossier plus court.")
	}
	return line, nil
}

type loginStore struct {
	get func() (string, error)
	put func(string) error
}

func (r loginStore) ensure(path string, on bool) error {
	want, e := loginCommand(path)
	if !on {
		want = ""
	} else if e != nil {
		return e
	}
	cur, e := r.get()
	if e != nil {
		return e
	}
	if strings.EqualFold(cur, want) {
		return nil
	}
	if !on && !strings.EqualFold(cur, `"`+path+`" --silent`) {
		return fmt.Errorf("Une autre installation occupe l’entrée de démarrage PrismRGB.")
	}
	if e = r.put(want); e != nil {
		return e
	}
	cur, e = r.get()
	if e != nil {
		return e
	}
	if !strings.EqualFold(cur, want) {
		return fmt.Errorf("La commande de démarrage n’a pas été enregistrée.")
	}
	return nil
}
func startup(on bool) error {
	path, e := os.Executable()
	if e != nil {
		return e
	}
	return loginRegistry.ensure(path, on)
}

var lastLoginCheck time.Time

func loginStatus() {
	lastLoginCheck = time.Now()
	path, _ := os.Executable()
	want, e := loginCommand(path)
	actual, err := loginRegistry.get()
	s.StartOK = false
	switch {
	case err != nil:
		s.StartInfo = "Lecture du démarrage impossible · " + err.Error()
	case actual == "" && !s.Config.Startup:
		s.StartInfo = "Démarrage désactivé."
	case e != nil:
		s.StartInfo = e.Error()
	case actual == "":
		s.StartInfo = "Entrée de démarrage absente."
	case !strings.EqualFold(actual, want):
		s.StartInfo = "L’entrée pointe vers une autre installation."
	case !s.Config.Startup:
		s.StartInfo = "Commande présente malgré le réglage désactivé."
	case disabledByOS():
		s.StartInfo = "Démarrage désactivé dans Windows. Active PrismRGB dans Applications → Démarrage."
	default:
		s.StartOK = true
		s.StartInfo = "Commande vérifiée pour cette installation · ouverture de session Windows."
	}
}
func initLogin(silent bool) {
	if silent {
		_ = os.WriteFile("last-login.txt", []byte(time.Now().Format(time.RFC3339)), 0600)
	}
	if b, e := os.ReadFile("last-login.txt"); e == nil {
		if t, e := time.Parse(time.RFC3339, string(b)); e == nil {
			s.LastLogin = t.UnixMilli()
		}
	}
	if s.Config.Startup {
		if e := startup(true); e != nil {
			s.Notice = "Démarrage Windows · " + e.Error()
		}
	}
	loginStatus()
}
