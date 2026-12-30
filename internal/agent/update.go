package agent

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const version = "2.0.0-beta.1"

func restart() error {
	path, e := os.Executable()
	if e != nil {
		return e
	}
	cmd := exec.Command(path, "--relaunch")
	return cmd.Start()
}
func waitFree() {
	for k := 0; k < 120; k++ {
		c, e := net.DialTimeout("tcp", addr, 150*time.Millisecond)
		if e != nil {
			time.Sleep(200 * time.Millisecond)
			return
		}
		c.Close()
		time.Sleep(100 * time.Millisecond)
	}
}
func local(action string, dst any) error {
	req, _ := http.NewRequest("POST", site+"/api/"+action, nil)
	req.Header.Set("X-Prism", "1")
	client := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if dst != nil {
		return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(dst)
	}
	return nil
}
func newer(a, b string) bool {
	// Preview installations can upgrade to the stable build of the same
	// version. GitHub offers must still pass the strict stable tag check.
	baseA, _, preA := strings.Cut(a, "-beta.")
	baseB, _, preB := strings.Cut(b, "-beta.")
	var values [2]int
	for j, v := range []string{baseA, baseB} {
		parts := strings.Split(v, ".")
		if len(parts) != 3 {
			return false
		}
		for _, p := range parts {
			x, e := strconv.Atoi(p)
			if e != nil || x < 0 || x > 999 {
				return false
			}
			values[j] = values[j]*1000 + x
		}
	}
	return values[0] > values[1] || values[0] == values[1] && preB && !preA
}
func verify(path string) (string, error) {
	info, e := buildinfo.ReadFile(path)
	if e != nil || info.Path != "prism" || !strings.EqualFold(filepath.Base(path), "PrismRGB.exe") {
		return "", fmt.Errorf("exécutable PrismRGB non reconnu")
	}
	bytes, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(bytes))
	b, e := os.ReadFile(filepath.Join(filepath.Dir(path), "SHA256.txt"))
	if e != nil || !strings.HasPrefix(strings.ToLower(string(b)), sum+" ") {
		return "", fmt.Errorf("SHA256.txt absent ou empreinte incorrecte. Extrais le ZIP complet")
	}
	return sum, nil
}
func backup(path string, b []byte, mode os.FileMode) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	err := f.Close()
	if e != nil {
		return e
	}
	return err
}
func replaceAgent(src, target, sum string) error {
	data, e := os.ReadFile(src)
	if e != nil {
		return e
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
		return fmt.Errorf("fichier de mise à jour modifié")
	}
	dir := filepath.Dir(target)
	stamp := time.Now().Format("20060102-150405.000")
	old := target + "." + stamp + ".bak"
	stage := target + "." + stamp + ".new"
	if e = backup(stage, data, 0700); e != nil {
		return e
	}
	defer os.Remove(stage)
	b, e := os.ReadFile(filepath.Join(dir, "config.json"))
	if e == nil {
		if e = backup(filepath.Join(dir, "config."+stamp+".bak"), b, 0600); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	if e = local("quit", nil); e != nil {
		return e
	}
	waitFree()
	for i := 0; i < 50; i++ {
		e = os.Rename(target, old)
		if e == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if e != nil {
		return e
	}
	launch := func() (*exec.Cmd, error) { cmd := exec.Command(target); cmd.Dir = dir; return cmd, cmd.Start() }
	if e = os.Rename(stage, target); e != nil {
		os.Rename(old, target)
		launch()
		return e
	}
	cmd, e := launch()
	if e == nil {
		for i := 0; i < 70; i++ {
			time.Sleep(150 * time.Millisecond)
			var state struct{ Version string }
			if local("state", &state) == nil && state.Version == version {
				return nil
			}
		}
		cmd.Process.Kill()
		cmd.Wait()
		e = fmt.Errorf("démarrage non confirmé")
	}
	if err := os.Rename(target, stage); err != nil {
		return fmt.Errorf("%v. Sauvegarde : %s", err, old)
	}
	if err := os.Rename(old, target); err != nil {
		return err
	}
	launch()
	return fmt.Errorf("%v, version précédente restaurée", e)
}
