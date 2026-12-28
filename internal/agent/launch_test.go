package agent

import (
	"slices"
	"testing"
)

func TestServerLaunchModes(t *testing.T) {
	common := []string{"--server", "--server-host", "127.0.0.1", "--server-port", "6742", "--noautoconnect"}
	if !slices.Equal(serverArgs(""), append(common, "--gui", "--startminimized")) {
		t.Fatal("expected user settings and minimized UI")
	}
	if !slices.Equal(serverArgs("portable"), append(common, "--localconfig")) {
		t.Fatal("portable mode must retain local settings")
	}
	if serverArgs("external") != nil || !deferLaunch("external") {
		t.Fatal("external mode cannot launch OpenRGB")
	}
}
