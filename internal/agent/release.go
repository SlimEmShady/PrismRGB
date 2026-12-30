package agent

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const releasesAPI = "https://api.github.com/repos/SlimEmShady/PrismRGB/releases"
const maxSetup = 64 << 20

var releaseTag = regexp.MustCompile(`^v(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})$`)
var githubDigest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

type releaseAsset struct {
	ID                  int64
	Size                int64
	Name, Digest, State string
}
type releaseInfo struct {
	Tag               string `json:"tag_name"`
	Body              string `json:"body"`
	Draft, Prerelease bool
	Assets            []releaseAsset
}

func (r releaseInfo) selectSetup(current string) (releaseAsset, error) {
	if r.Draft || r.Prerelease || !releaseTag.MatchString(r.Tag) {
		return releaseAsset{}, fmt.Errorf("version stable invalide")
	}
	v := r.Tag[1:]
	if !newer(v, current) {
		return releaseAsset{}, nil
	}
	for _, a := range r.Assets {
		if a.Name == "PrismRGB-Setup-"+v+"-x64.exe" && a.ID > 0 && a.State == "uploaded" && a.Size > 0 && a.Size <= maxSetup && githubDigest.MatchString(a.Digest) {
			return a, nil
		}
	}
	return releaseAsset{}, fmt.Errorf("installateur Windows ou empreinte SHA-256 indisponible")
}
func releaseRedirect(req *http.Request, via []*http.Request) error {
	req.Header.Del("Authorization")
	if req.URL.Scheme != "https" || len(via) > 4 || req.URL.User != nil || req.URL.Port() != "" {
		return http.ErrUseLastResponse
	}
	switch req.URL.Hostname() {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return nil
	}
	return http.ErrUseLastResponse
}
func releaseRequest(ctx context.Context, route, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", releasesAPI+route, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "PrismRGB/"+version)
	client := http.Client{CheckRedirect: releaseRedirect}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub inaccessible")
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		switch res.StatusCode {
		case 401, 403, 404:
			return nil, fmt.Errorf("Release GitHub indisponible (HTTP %d)", res.StatusCode)
		}
		return nil, fmt.Errorf("GitHub HTTP %d", res.StatusCode)
	}
	return res, nil
}
func stageInstaller(dir string, a releaseAsset, body io.Reader) (string, error) {
	if a.Size < 2 || a.Size > maxSetup || !githubDigest.MatchString(a.Digest) || filepath.Base(a.Name) != a.Name {
		return "", fmt.Errorf("fichier invalide")
	}
	path := filepath.Join(dir, a.Name)
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(body, a.Size+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || n != a.Size || fmt.Sprintf("sha256:%x", hash.Sum(nil)) != a.Digest {
		os.Remove(path)
		return "", fmt.Errorf("taille ou empreinte incorrecte, installation annulée")
	}
	return path, nil
}

// The local API accepts only a reference to the reviewed offer, never a URL,
// asset ID or executable path supplied by the UI. Protected by mu.
type releaseOffer struct {
	latest   releaseInfo
	asset    releaseAsset
	reviewed bool
}
type releaseNote struct{ Version, Body string }
type releasePreview struct {
	Version, ReviewID string
	Notes             []releaseNote
	Partial           bool
}

func readGitHub(ctx context.Context, route string, dst any) error {
	res, err := releaseRequest(ctx, route, "application/vnd.github+json")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(dst) != nil {
		return fmt.Errorf("réponse GitHub invalide")
	}
	return nil
}

// GitHub orders by publication date. A backport can be published after a
// newer version, so filter and sort numerically across all pages.
func previewNotes(current string, offer *releaseOffer, page func(int) ([]releaseInfo, error)) releasePreview {
	target := offer.latest.Tag[1:]
	result := releasePreview{Version: target, ReviewID: offer.asset.Digest, Notes: []releaseNote{{target, offer.latest.Body}}}
	seen := map[string]bool{target: true}
	for i := 1; ; i++ {
		if i > 10 {
			result.Partial = true
			break
		}
		list, err := page(i)
		if err != nil {
			result.Partial = true
			break
		}
		for _, r := range list {
			if r.Draft || r.Prerelease || !releaseTag.MatchString(r.Tag) {
				continue
			}
			v := r.Tag[1:]
			if seen[v] || !newer(v, current) || newer(v, target) {
				continue
			}
			seen[v] = true
			result.Notes = append(result.Notes, releaseNote{v, r.Body})
		}
		if len(list) < 50 {
			break
		}
	}
	sort.Slice(result.Notes, func(i, j int) bool { return newer(result.Notes[i].Version, result.Notes[j].Version) })
	return result
}

func showReleaseNotes(w http.ResponseWriter, req *http.Request, body []byte) {
	var q struct{ Version string }
	mu.Lock()
	offer := s.offer
	ok := !s.Demo && !s.ReleaseBusy && offer != nil && json.Unmarshal(body, &q) == nil && q.Version == s.ReleaseVersion
	mu.Unlock()
	if !ok {
		http.Error(w, "Mise à jour indisponible.", 409)
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), 12*time.Second)
	defer cancel()
	preview := previewNotes(version, offer, func(i int) ([]releaseInfo, error) {
		var rows []releaseInfo
		err := readGitHub(ctx, fmt.Sprintf("?per_page=50&page=%d", i), &rows)
		return rows, err
	})
	mu.Lock()
	ok = s.offer == offer && !s.ReleaseBusy
	if ok {
		offer.reviewed = true
	}
	mu.Unlock()
	if !ok {
		http.Error(w, "Mise à jour modifiée.", 409)
		return
	}
	json.NewEncoder(w).Encode(preview)
}

func checkRelease(startup bool) {
	mu.Lock()
	if s.Demo || s.ReleaseBusy {
		mu.Unlock()
		return
	}
	s.ReleaseBusy = true
	changed()
	s.ReleaseStatus = "Recherche sur GitHub…"
	s.offer = nil
	s.ReleaseVersion = ""
	mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	var latest releaseInfo
	var asset releaseAsset
	err := readGitHub(ctx, "/latest", &latest)
	if err == nil {
		asset, err = latest.selectSetup(version)
	}
	mu.Lock()
	s.ReleaseBusy = false
	switch {
	case err != nil:
		s.ReleaseStatus = err.Error()
	case asset.ID == 0:
		s.ReleaseStatus = "PrismRGB est à jour."
	default:
		s.offer = &releaseOffer{latest: latest, asset: asset}
		s.ReleaseVersion = latest.Tag[1:]
		s.ReleaseStatus = "PrismRGB " + latest.Tag + " disponible."
	}
	changed()
	v, lang := s.ReleaseVersion, s.Config.Language
	mu.Unlock()
	if startup && v != "" {
		notifyRelease(v, lang)
	}
}

// Caller holds mu. Reserve the exact offer before starting the download.
func confirmRelease(target, reviewID string) bool {
	if s.Demo || s.ReleaseBusy || s.offer == nil || !s.offer.reviewed || s.ReleaseVersion != target || s.offer.asset.Digest != reviewID {
		return false
	}
	asset := s.offer.asset
	s.ReleaseBusy = true
	s.ReleaseStatus = "Téléchargement de v" + target + "…"
	go func() {
		err := installRelease(asset)
		mu.Lock()
		defer mu.Unlock()
		s.ReleaseBusy = false
		if err != nil {
			s.ReleaseStatus = err.Error()
			return
		}
		s.ReleaseStatus = "Installation lancée."
		s.ReleaseVersion = ""
		s.offer = nil
	}()
	return true
}

func installRelease(asset releaseAsset) error {
	ctx2, stop := context.WithTimeout(context.Background(), 3*time.Minute)
	defer stop()
	resp, err := releaseRequest(ctx2, fmt.Sprintf("/assets/%d", asset.ID), "application/octet-stream")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	dir, err := os.MkdirTemp("", "PrismRGB-update-")
	if err != nil {
		return err
	}
	path, err := stageInstaller(dir, asset, resp.Body)
	if err == nil {
		err = launchRelease(path)
	}
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	return nil
}
