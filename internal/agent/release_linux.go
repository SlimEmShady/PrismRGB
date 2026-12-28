package agent

import (
	"fmt"
)

func askRelease(string) bool     { return false }
func launchRelease(string) error { return fmt.Errorf("Windows requis") }
func startReleaseCheck()         {}
