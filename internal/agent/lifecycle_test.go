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
	if !managedAction("fast") || !managedAction("upgrade") || managedAction("restore") || managedAction("cmd.exe") || managedAction("fast;echo") {
		t.Fatal("allowlist")
	}
}
func TestLogonPolicy(t *testing.T) {
	raw, e := os.ReadFile("../../installer/service.ps1")
	if e != nil {
		t.Fatal(e)
	}
	body := string(raw)
	for _, token := range []string{"PT10S", "start OpenRGB", "[Environment]::SystemDirectory", "PreviousStart", "Set-ServicePolicy 'delayed-auto'"} {
		if !strings.Contains(body, token) {
			t.Fatal(token)
		}
	}
	for _, token := range []string{"Restart-Service", "Stop-Service", "PrismRGB.exe", "$env:LOCALAPPDATA"} {
		if strings.Contains(body, token) {
			t.Fatal(token)
		}
	}
	if strings.Index(body, "Register-ScheduledTask -TaskName") > strings.Index(body, "Set-ServicePolicy 'demand'") {
		t.Fatal("task must be verified before disabling autostart")
	}
}
