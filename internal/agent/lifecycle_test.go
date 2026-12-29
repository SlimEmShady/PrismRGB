package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportSettings(t *testing.T) {
	old := t.TempDir()
	dir := t.TempDir()
	in := filepath.Join(old, "config.json")
	path := filepath.Join(old, "PrismRGB.exe")
	data := []byte(`{"Startup":true,"FPS":60,"OpenRGBMode":"external","On":true,"Profiles":[{"Name":"Ma palette","Palette":["#123456"]}],"Maps":{"tower":{"Enabled":true}}}`)
	if e := os.WriteFile(in, data, 0600); e != nil {
		t.Fatal(e)
	}
	if e := importSettings(path, dir); e != nil {
		t.Fatal(e)
	}
	var got Config
	out, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if json.Unmarshal(out, &got) != nil || got.FPS != 60 || !got.Startup || got.OpenRGBMode != "external" || got.Profiles[0].Name != "Ma palette" || !got.Maps["tower"].Enabled {
		t.Fatal(got)
	}
	if e := importSettings("", dir); e != nil {
		t.Fatal(e)
	}
	again, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	raw, _ := os.ReadFile(in)
	if string(again) != string(out) || string(raw) != string(data) {
		t.Fatal("overwritten settings")
	}
}
func TestManageAllowlist(t *testing.T) {
	if managedAction("fast") || !managedAction("guarded") || !managedAction("adaptive") || !managedAction("delayed") || !managedAction("upgrade") || managedAction("restore") || managedAction("cmd.exe") || managedAction("fast;echo") {
		t.Fatal("allowlist")
	}
}
func TestLogonPolicy(t *testing.T) {
	raw, e := os.ReadFile("../../installer/service.ps1")
	if e != nil {
		t.Fatal(e)
	}
	body := string(raw)
	if strings.Count(body, "Restart-Service") != 1 || !strings.Contains(body, "Restart-Service -Name OpenRGB -ErrorAction Stop") {
		t.Fatal("expected a single non-forced OpenRGB restart")
	}
	for _, token := range []string{"PT20S", "Start-Service -Name OpenRGB", "[Environment]::SystemDirectory", "PreviousStart", "Set-ServicePolicy 'delayed-auto'"} {
		if !strings.Contains(body, token) {
			t.Fatal(token)
		}
	}
	for _, token := range []string{"PT10S", "Restart-Service -Force", "Stop-Service", "PrismRGB.exe", "$env:LOCALAPPDATA"} {
		if strings.Contains(body, token) {
			t.Fatal(token)
		}
	}
}

func TestPolicyLauncher(t *testing.T) {
	policy, err := os.ReadFile("../../installer/service.ps1")
	if err != nil {
		t.Fatal(err)
	}
	launcher, err := os.ReadFile("../../installer/launch.ps1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(policy), "\"") || strings.Contains(string(policy), "\n'@") {
		t.Fatal("embedded task must keep the launcher string and command quotes intact")
	}
	for _, token := range []string{"__MODE__", "__POLICY__", "-Verb RunAs", "exit $p.ExitCode", "exit $stage"} {
		if strings.Count(string(launcher), token) != 1 {
			t.Fatal(token)
		}
	}
	for code := 41; code <= 53; code++ {
		if !strings.Contains(policyFailure(code).Error(), fmt.Sprintf("(%d)", code)) {
			t.Fatal(code)
		}
	}
	if policyFailure(1).Error() == policyFailure(41).Error() {
		t.Fatal("script failure shown as UAC cancellation")
	}
}
