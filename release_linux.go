package main

import (
	"context"
	"fmt"
)

func githubAuth(context.Context) string { return "" }
func askRelease(string) bool            { return false }
func launchRelease(string) error        { return fmt.Errorf("Windows requis") }
func startReleaseCheck()                {}
