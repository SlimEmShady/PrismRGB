package main

import (
	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"os"
	"path/filepath"
)

// The UI process can exit independently. The agent has no WebView dependency.
func main() {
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
