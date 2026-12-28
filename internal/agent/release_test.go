package agent

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

func exampleAsset() releaseAsset {
	return releaseAsset{ID: 91, Name: "PrismRGB-Setup-1.1.0-x64.exe", Size: 4, State: "uploaded", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("MZ11")))}
}
func TestReleaseChoice(t *testing.T) {
	r := releaseInfo{Tag: "v1.1.0", Assets: []releaseAsset{exampleAsset()}}
	for _, v := range []string{"1.0.5", "1.1.0", "1.1.1", "1.10.0"} {
		a, e := r.selectSetup(v)
		if e != nil || (a.ID > 0) != (v == "1.0.5") {
			t.Fatal(v, e)
		}
	}
	for _, change := range []func(*releaseInfo){
		func(r *releaseInfo) { r.Prerelease = true }, func(r *releaseInfo) { r.Draft = true },
		func(r *releaseInfo) { r.Tag = "v1.1.0-beta" }, func(r *releaseInfo) { r.Assets[0].Name = "other.exe" },
		func(r *releaseInfo) { r.Assets[0].Digest = "" }, func(r *releaseInfo) { r.Assets[0].Size = maxSetup + 1 },
	} {
		x := releaseInfo{Tag: r.Tag, Assets: []releaseAsset{exampleAsset()}}
		change(&x)
		if _, e := x.selectSetup("1.0.5"); e == nil {
			t.Fatal(x)
		}
	}
}
func TestReleaseIntegrity(t *testing.T) {
	for _, body := range []string{"MZ11", "MZ", "MZ12", "MZ11more"} {
		dir := t.TempDir()
		path, err := stageInstaller(dir, exampleAsset(), strings.NewReader(body))
		if body == "MZ11" {
			b, e := os.ReadFile(path)
			if err != nil || e != nil || string(b) != body {
				t.Fatal(err, e)
			}
		} else if list, _ := os.ReadDir(dir); err == nil || len(list) > 0 {
			t.Fatal(body)
		}
	}
}
func TestReleaseRedirect(t *testing.T) {
	for _, url := range []string{"https://release-assets.githubusercontent.com/file", "https://example.com", "http://release-assets.githubusercontent.com/file"} {
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Authorization", "Bearer fixture")
		err := releaseRedirect(req, nil)
		if req.Header.Get("Authorization") != "" || (err == nil) != strings.HasPrefix(url, "https://release-assets.") {
			t.Fatal(url)
		}
	}
}
