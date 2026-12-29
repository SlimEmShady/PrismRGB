package agent

import (
	"fmt"
)

func notifyRelease(string, string) {}
func launchRelease(string) error   { return fmt.Errorf("Windows requis") }
func startReleaseCheck()           {}
