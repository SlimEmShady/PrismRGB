package agent

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestReleaseRange(t *testing.T) {
	offer := &releaseOffer{latest: releaseInfo{Tag: "v1.10.1", Body: "current target"}, asset: exampleAsset()}
	history := previewNotes("1.3.4", offer, func(i int) ([]releaseInfo, error) {
		switch i {
		case 1:
			rows := make([]releaseInfo, 50)
			copy(rows, []releaseInfo{{Tag: "v1.3.4"}, {Tag: "v1.3.3"}, {Tag: "v1.10.1"}, {Tag: "v1.10.2"}, {Tag: "wrong"}, {Tag: "v1.4.0", Draft: true}, {Tag: "v1.9.9", Prerelease: true}, {Tag: "v1.3.5", Body: "first"}})
			return rows, nil
		case 2:
			return []releaseInfo{{Tag: "v1.10.0"}, {Tag: "v1.3.5"}, {Tag: "v1.9.0"}}, nil
		}
		t.Fatal(i)
		return nil, nil
	})
	if history.Partial || len(history.Notes) != 4 || history.Notes[0].Body != "current target" || history.Notes[3].Body != "first" {
		t.Fatal(history)
	}
	for i, v := range []string{"1.10.1", "1.10.0", "1.9.0", "1.3.5"} {
		if history.Notes[i].Version != v {
			t.Fatal(i, history.Notes)
		}
	}
	partial := previewNotes("1.3.4", offer, func(int) ([]releaseInfo, error) { return nil, fmt.Errorf("offline") })
	if !partial.Partial || len(partial.Notes) != 1 || partial.Notes[0].Body != "current target" {
		t.Fatal(partial)
	}
}

func TestUpdateRequiresReviewedVersion(t *testing.T) {
	old := s
	defer func() { s = old }()
	a := exampleAsset()
	s = State{ReleaseVersion: "1.1.0", offer: &releaseOffer{asset: a}}
	if confirmRelease("1.1.0", a.Digest) {
		t.Fatal("skipped preview")
	}
	s.offer.reviewed = true
	if confirmRelease("1.1.1", a.Digest) || confirmRelease("1.1.0", "other") {
		t.Fatal("stale review")
	}
	s.ReleaseBusy = true
	if confirmRelease("1.1.0", a.Digest) {
		t.Fatal("duplicate install")
	}
}

type mockReleases func(*http.Request) (*http.Response, error)

func (f mockReleases) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCheckAndReviewDoNotDownload(t *testing.T) {
	old, transport := s, http.DefaultTransport
	defer func() { s, http.DefaultTransport = old, transport }()
	s = State{}
	asset := exampleAsset()
	asset.Name = "PrismRGB-Setup-2.2.0-x64.exe"
	target := releaseInfo{Tag: "v2.2.0", Body: "Target", Assets: []releaseAsset{asset}}
	calls := 0
	http.DefaultTransport = mockReleases(func(r *http.Request) (*http.Response, error) {
		calls++
		var data any
		switch r.URL.String() {
		case releasesAPI + "/latest":
			data = target
		case releasesAPI + "?per_page=50&page=1":
			data = []releaseInfo{target, {Tag: "v2.1.0", Body: "Earlier"}, {Tag: "v" + version}}
		default:
			t.Fatalf("unexpected request %s", r.URL)
		}
		blob, _ := json.Marshal(data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(blob)))}, nil
	})
	checkRelease(false)
	if s.ReleaseVersion != "2.2.0" || s.ReleaseBusy || calls != 1 {
		t.Fatal(s.ReleaseStatus, calls)
	}
	post := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		api(w, httptest.NewRequest("POST", "/api/"+path, strings.NewReader(body)))
		return w
	}
	if post("release-notes", `{"Version":"2.1.0"}`).Code != 409 {
		t.Fatal("stale offer")
	}
	response := post("release-notes", `{"Version":"2.2.0"}`)
	var p releasePreview
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &p) != nil || p.Partial || len(p.Notes) != 2 || p.Notes[1].Body != "Earlier" || p.ReviewID != asset.Digest || calls != 2 || !s.offer.reviewed {
		t.Fatal(response.Body.String(), calls)
	}
	if post("install-release", `{"Version":"2.2.0","ReviewID":"wrong"}`).Code != 409 || calls != 2 {
		t.Fatal("unreviewed installer")
	}
}

func TestStableAfterBeta(t *testing.T) {
	if !newer("2.0.0", "2.0.0-beta.1") || newer("1.5.1", "2.0.0-beta.1") || newer("2.0.0-beta.1", "2.0.0") {
		t.Fatal("stable upgrade path")
	}
}
