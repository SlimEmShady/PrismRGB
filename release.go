package main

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
	"sync/atomic"
	"time"
)

const releasesAPI = "https://api.github.com/repos/SlimEmShady/PrismRGB/releases/"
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
func releaseRequest(ctx context.Context, route, accept, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", releasesAPI+route, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "PrismRGB/"+version)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{CheckRedirect: releaseRedirect}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub inaccessible")
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		switch res.StatusCode {
		case 401, 403, 404:
			return nil, fmt.Errorf("accès GitHub indisponible (%d). Pour le dépôt privé, connecte GitHub CLI avec gh auth login", res.StatusCode)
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

var checkingRelease atomic.Bool

func releaseStatus(msg string) { mu.Lock(); s.ReleaseStatus = msg; mu.Unlock() }
func checkRelease() {
	if !checkingRelease.CompareAndSwap(false, true) {
		return
	}
	defer checkingRelease.Store(false)
	releaseStatus("Recherche sur GitHub…")
	if err := runRelease(); err != nil {
		releaseStatus(err.Error())
	}
}
func runRelease() error {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	token := githubAuth(ctx)
	res, err := releaseRequest(ctx, "latest", "application/vnd.github+json", token)
	if err != nil {
		return err
	}
	var r releaseInfo
	err = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&r)
	res.Body.Close()
	if err != nil {
		return fmt.Errorf("réponse GitHub invalide")
	}
	asset, err := r.selectSetup(version)
	if err != nil {
		return err
	}
	if asset.ID == 0 {
		releaseStatus("PrismRGB est à jour.")
		return nil
	}
	releaseStatus("PrismRGB " + r.Tag + " disponible.")
	if !askRelease("PrismRGB " + r.Tag + " est disponible sur GitHub.\n\nTélécharger et installer maintenant ? L’éclairage sera interrompu pendant la mise à jour. Applique tes réglages avant de continuer.") {
		return nil
	}
	releaseStatus("Téléchargement de " + r.Tag + "…")
	ctx2, stop := context.WithTimeout(context.Background(), 3*time.Minute)
	defer stop()
	resp, err := releaseRequest(ctx2, fmt.Sprintf("assets/%d", asset.ID), "application/octet-stream", token)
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
	releaseStatus("Installation lancée.")
	return nil
}
