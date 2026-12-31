package agent

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"time"
)

func api(w http.ResponseWriter, r *http.Request) {
	// Never hold the lighting lock while waiting for a client to send its body.
	limit := int64(1024)
	switch r.URL.Path {
	case "/api/save":
		limit = 524288
	case "/api/integration":
		limit = 512
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/api/release-notes" {
		showReleaseNotes(w, r, body)
		return
	}
	if r.URL.Path == "/api/state" {
		if !awaitChange(r) {
			return
		}
		payload, err := stateSnapshot()
		if err != nil {
			http.Error(w, "État indisponible", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(payload)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	switch r.URL.Path {
	case "/api/check-release":
		if !s.Demo {
			go checkRelease(false)
		}
	case "/api/install-release":
		var q struct{ Version, ReviewID string }
		if json.Unmarshal(body, &q) != nil || !confirmRelease(q.Version, q.ReviewID) {
			http.Error(w, "Mise à jour indisponible.", 409)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	case "/api/rgb-apps":
		s.RGBApps = rgbApps()
		changed()
	case "/api/startup-settings":
		go startupSettings()
	case "/api/windows":
		if !s.Config.WindowsPower || s.Locked || s.WindowsBusy || time.Since(lastWindows) < 15*time.Second {
			http.Error(w, "Active la lecture Windows, applique et attends 15 s entre deux relevés.", 409)
			return
		}
		startWindows()
	case "/api/save":
		var c Config
		if json.Unmarshal(body, &c) != nil || !c.valid() || !c.hasDefaults() {
			http.Error(w, "Réglages invalides", 400)
			return
		}
		if e := save(c); e != nil {
			http.Error(w, e.Error(), 500)
		}
	case "/api/board-init":
		var q request
		if json.Unmarshal(body, &q) != nil || q.ID == "" {
			w.WriteHeader(400)
			return
		}
		for _, d := range s.Devices {
			if d.ID == q.ID && s.Online && !s.Scanning && s.primeID == "" && s.Boards[d.ID].PrimeUntil <= time.Now().UnixMilli() && canPrime(d, time.Now()) && ecoLevel(d, s.Config.Maps[d.ID], time.Now().UnixMilli()) > 0 {
				s.primeID = q.ID
				return
			}
		}
		http.Error(w, "Active la Z890 en Direct groupé, vérifie la luminosité et attends la fin des tests.", 409)
	case "/api/board-test":
		var q request
		if json.Unmarshal(body, &q) != nil {
			w.WriteHeader(400)
			return
		}
		if q.ID == "" {
			s.Until = 0
			return
		}
		for _, d := range s.Devices {
			if d.ID == q.ID && isBoard(d) && d.Direct && d.Count > 0 && s.Config.On && !s.Locked && s.Config.Maps[d.ID].Enabled && (s.Demo || s.Online) {
				s.ProbeID = d.ID
				s.ProbeZone = -1
				s.ProbeLED = 0
				s.Until = time.Now().Add(15 * time.Second).UnixMilli()
				return
			}
		}
		http.Error(w, "Active la carte mère et l’éclairage général puis applique.", 400)
	case "/api/test":
		var q request
		if json.Unmarshal(body, &q) != nil {
			w.WriteHeader(400)
			return
		}
		s.Until = 0
		if q.ID == "" {
			return
		}
		for _, d := range s.Devices {
			if d.ID == q.ID && d.Direct && s.Config.On && s.Config.Maps[d.ID].Enabled && q.Zone >= 0 && q.Zone < len(d.Zones) && q.Size >= 0 && q.Size <= d.Zones[q.Zone].Count {
				s.ProbeID = q.ID
				s.ProbeZone = q.Zone
				s.ProbeLED = q.Size
				s.Until = time.Now().UnixMilli() + 8000
				return
			}
		}
		http.Error(w, "Active le pilotage et applique les réglages avant le test.", 400)
	case "/api/resize":
		s.Until = 0
		var q request
		if json.Unmarshal(body, &q) != nil || !s.Online {
			w.WriteHeader(400)
			return
		}
		select {
		case resize <- q:
		default:
			w.WriteHeader(409)
		}
	case "/api/connect":
		go connect()
	case "/api/mouse-search":
		if !s.Online || s.Demo || s.Scanning || s.MouseSearching || hasG502(s.Devices) {
			http.Error(w, "Recherche indisponible.", 409)
			return
		}
		select {
		case searchMouse <- struct{}{}:
			w.WriteHeader(202)
		default:
			w.WriteHeader(409)
		}
	case "/api/rescan":
		if !s.Online || s.Demo || s.Scanning || time.Now().Before(nextScan) {
			http.Error(w, "Attends la connexion OpenRGB et 15 s entre deux recherches.", 409)
			return
		}
		select {
		case rescan <- struct{}{}:
			s.AutoScan = false
			s.Scanning = true
			triedRecovery = true
			nextScan = time.Now().Add(15 * time.Second)
			s.ScanResult = "Recherche des périphériques…"
		default:
			http.Error(w, "Recherche déjà en cours", 409)
		}
	case "/api/refresh":
		refresh()
	case "/api/battery":
		if reason := startReading(time.Now(), true); reason != "" {
			http.Error(w, reason, 409)
			return
		}
		w.WriteHeader(202)
	case "/api/restart":
		if e := restart(); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		time.AfterFunc(300*time.Millisecond, func() { quit("restart") })
	case "/api/open":
		go browser()
	case "/api/integration":
		var q struct{ Action string }
		if json.Unmarshal(body, &q) != nil || !managedAction(q.Action) || s.Demo || managing.Load() {
			http.Error(w, "Action indisponible.", 409)
			return
		}
		go manage(q.Action)
		w.WriteHeader(202)
	case "/api/quit":
		time.AfterFunc(250*time.Millisecond, func() { quit("api") })
	default:
		http.NotFound(w, r)
	}
}

// Copy mutable state under the lighting lock. A suspended WebView may stop
// reading its socket, so release the lock before writing the response.
func stateSnapshot() ([]byte, error) {
	mu.Lock()
	if time.Since(lastLoginCheck) > 5*time.Second {
		loginStatus()
	}
	s.Now = time.Now().UnixMilli()
	s.Missing = ""
	if s.Online {
		s.Missing = missingInput()
	}
	s.KeyboardAt = s.Inputs["Clavier"].At
	s.ReadBlock = scanBlock(time.Now())
	s.MonitoringReady = s.ReadBlock == ""
	s.Ages = map[string]int64{}
	for _, d := range s.Devices {
		m := s.Config.Maps[d.ID]
		if eco(d, m) && m.Source == "" {
			m.Source = activityKind(d)
		}
		at := lastInput(d, m)
		if at > 0 {
			s.Ages[d.ID] = (s.Now - at) / 1000
		} else {
			s.Ages[d.ID] = -1
		}
	}
	// Inventory, anchors and profile slices are immutable once installed.
	// Copy only maps that can change while encoding.
	snapshot := s
	snapshot.Inputs = maps.Clone(s.Inputs)
	snapshot.Config.Maps = maps.Clone(s.Config.Maps)
	snapshot.Boards = maps.Clone(s.Boards)
	snapshot.Attempts = maps.Clone(s.Attempts)
	snapshot.Batteries = maps.Clone(s.Batteries)
	snapshot.WindowsLevels = maps.Clone(s.WindowsLevels)
	mu.Unlock()
	snapshot.Usage = agentUsage()
	return json.Marshal(snapshot)
}
