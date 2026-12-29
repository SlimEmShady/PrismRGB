package agent

import (
	"encoding/json"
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
