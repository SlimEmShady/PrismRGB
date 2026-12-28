package main

import (
	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// The UI process can exit independently. The agent has no WebView dependency.
func main() {
	// An update or startup race can launch this process just before the agent
	// binds its local web server. Wait for the page instead of opening a blank
	// WebView that never retries the first navigation.
	client := http.Client{Timeout: 500 * time.Millisecond}
	ready := false
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		res, err := client.Get("http://127.0.0.1:17841/")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ready {
		os.Exit(3)
	}
	if v, e := webviewloader.GetInstalledVersion(); e != nil || v == "" {
		os.Exit(2)
	}
	data, e := os.UserCacheDir()
	if e != nil {
		os.Exit(2)
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{DataPath: filepath.Join(data, "PrismRGB", "WebView"), AutoFocus: true, WindowOptions: webview2.WindowOptions{Title: "PrismRGB", Center: true, Width: 1250, Height: 840, IconId: 1}})
	if w == nil {
		os.Exit(2)
	}
	defer w.Destroy()
	w.Navigate("http://127.0.0.1:17841/")
	w.Run()
}
