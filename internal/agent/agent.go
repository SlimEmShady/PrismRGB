package agent

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"prism/frontend"
	"prism/internal/companion"
	"prism/internal/lighting"
)

const addr = "127.0.0.1:17841"
const site = "http://" + addr

type Style = lighting.Style
type Mapping struct {
	Wireless, Eco                                       bool
	Meter                                               string
	NoEco                                               bool
	KeyLayout                                           int
	Keys                                                [32]string
	MouseAnimate                                        bool
	MouseOrder                                          [8]int
	Raw                                                 bool
	Height, Floor                                       int
	Shape                                               string
	Strict                                              bool
	Enabled, Reverse                                    bool
	X, Y, Width, Rotation, Light, Dim, Level, Off, Fade int
	Source                                              string
}
type Config struct {
	Language              string
	NoUpdates             bool
	OpenRGBMode           string
	BoardRevision         int
	BoardFixed            bool
	DirectFixed           bool
	TowerMode             string
	TowerHold             bool
	Guided, WindowsPower  bool
	NoBattery, HideLevels bool
	On, Startup, Lock     bool
	FPS, Index            int
	Profiles              []Style
	Maps                  map[string]Mapping
}
type Input struct {
	Name string
	At   int64
}
type Device struct {
	directMode     []byte
	pixelMode      []byte
	G502, LocalHID bool
	NativeFixed    bool
	activeMode     int
	activeName     string
	activeColor    []byte
	sdkColors      []byte
	native         []byte
	Split          bool
	Global, Matrix bool
	Modes          int
	solid          []byte
	legacyKeys     []int
	Extras         []Extra
	Points         [][2]float64 `json:"-"`
	Shape          string
	ID, Name       string
	Kind, Count    int
	Direct         bool
	Zones          []Zone
	points         [][2]float64
}
type Zone struct {
	Name            string
	Min, Max, Count int
}
type processUsage struct {
	CPU        float64
	WorkingSet uint64
}

type State struct {
	Usage                         *processUsage `json:",omitempty"`
	Change                        uint64
	ReleaseStatus, ReleaseVersion string
	ReleaseBusy                   bool
	offer                         *releaseOffer
	MouseStatus, MouseSearch      string
	MouseSearching                bool
	Integration                   Integration
	primeID                       string
	Missing                       string
	AutoScan                      bool
	ServerOrigin                  string
	WaitingSDK                    bool
	firstFailures                 map[string]int
	Boards                        map[string]boardInfo
	RGBApps                       string
	StartInfo                     string
	StartOK                       bool
	LastLogin                     int64
	SDKStarts                     int
	FirstSDKMillis                int64
	FirstBoardMillis              int64
	BootAdaptive                  bool
	BootPhase                     string
	WindowsLevels                 map[string]Battery
	WindowsBusy                   bool
	WindowsError                  string
	Reading                       bool
	ReadError, ReadLog, ReadBlock string
	ReadStarted, LastManual       int64
	Attempts                      map[string]int64
	Scanning                      bool
	ScanResult                    string
	KeyboardAt                    int64
	MonitoringReady               bool
	Batteries                     map[string]Battery
	LastScan                      int64
	Found                         int
	Version, Instance             string
	Anchors                       map[string][2]float64
	Phase                         float64
	ProbeID                       string
	ProbeZone, ProbeLED           int
	Until                         int64
	Ages                          map[string]int64
	DefaultEffect                 effectSettings
	Config                        Config
	Devices                       []Device
	Inputs                        map[string]Input
	Status, Notice                string
	Ready, Online, Locked, Demo   bool
	Active                        int
	Now                           int64
}

var revision uint64
var mu sync.Mutex
var s = State{Inputs: map[string]Input{}, Status: "Connexion…", Config: Config{BoardRevision: 1, TowerMode: "full", DirectFixed: true, On: true, Lock: true, FPS: 24, Maps: map[string]Mapping{}, Profiles: []Style{defaults[0]}}}
var start = time.Now()
var reload = make(chan bool, 1)

func refresh() {
	select {
	case reload <- true:
	default:
	}
}

// waitForUIReady prevents the desktop WebView from navigating before the
// embedded UI server has started accepting requests.
func waitForUIReady() bool {
	client := http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		res, err := client.Get(site + "/")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return true
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}
func id(x string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(x)))[:12] }
func (c Config) valid() bool {
	if c.Language != "" && c.Language != "fr" && c.Language != "en" {
		return false
	}
	if c.OpenRGBMode != "" && c.OpenRGBMode != "portable" && c.OpenRGBMode != "external" {
		return false
	}
	if len(c.Profiles) < 1 || len(c.Profiles) > 64+len(defaults) || c.Index < 0 || c.Index >= len(c.Profiles) || c.Maps == nil || c.FPS < 5 || c.FPS > 60 {
		return false
	}
	personal := 0
	for _, p := range c.Profiles {
		if !p.Builtin {
			personal++
			if personal > 64 {
				return false
			}
		}
		if len(p.Palette) < 1 || len(p.Palette) > 12 || p.Light < 0 || p.Light > 100 || p.Sat < 0 || p.Sat > 100 {
			return false
		}
		for _, v := range p.Palette {
			if len(v) != 7 || v[0] != '#' {
				return false
			}
			if _, e := strconv.ParseUint(v[1:], 16, 24); e != nil {
				return false
			}
		}
	}
	for _, m := range c.Maps {
		if m.MouseOrder != [8]int{} && !validMouseOrder(m.MouseOrder) {
			return false
		}
		if m.Height < 0 || m.Height > 100 || m.Floor < 0 || m.Floor > 100 || m.Width < 0 || m.Width > 100 || m.Light < 0 || m.Light > 100 || m.Level < 0 || m.Level > 100 || m.Off < 0 || m.Dim < 0 || m.Fade < 0 {
			return false
		}
	}
	return true
}
func save(c Config) error {
	var single *Device
	for i := range s.Devices {
		if s.Devices[i].G502 {
			if single != nil {
				single = nil
				break
			}
			single = &s.Devices[i]
		}
	}
	if single != nil {
		syncMouseMapping(c.Maps, *single, true)
	}
	if s.Integration.Service {
		c.OpenRGBMode = "external"
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if e := os.WriteFile("config.tmp", b, 0600); e != nil {
		return e
	}
	if c.Startup || s.Config.Startup {
		if e := startup(c.Startup); e != nil {
			return e
		}
	}
	if e := os.Rename("config.tmp", "config.json"); e != nil {
		if c.Startup != s.Config.Startup {
			startup(s.Config.Startup)
		}
		return e
	}
	revision++
	changed()
	s.Until = 0
	s.Config = c
	loginStatus()
	s.Active = c.Index
	return nil
}
func Run() {
	dispatchSetup()
	if len(os.Args) == 2 && os.Args[1] == "--battery-probe" {
		probeMain()
		return
	}
	s.Attempts = map[string]int64{}
	exe, _ := os.Executable()
	os.Chdir(filepath.Dir(exe))
	s.Batteries = map[string]Battery{}
	s.Version = version
	s.DefaultEffect = defaultEffect
	s.Instance = fmt.Sprint(os.Getpid(), "-", time.Now().UnixNano())
	s.Anchors = anchors
	if len(os.Args) > 1 && os.Args[1] == "--relaunch" {
		waitFree()
	}
	l, e := net.Listen("tcp", addr)
	silent := len(os.Args) > 1 && os.Args[1] == "--silent"
	recovering := len(os.Args) == 2 && os.Args[1] == "--recover-ui"
	if e != nil {
		if !silent && !recovering {
			if local("open", nil) != nil {
				browser()
			}
		}
		return
	}
	var c Config
	if b, e := os.ReadFile("config.json"); e == nil {
		if json.Unmarshal(b, &c) == nil && c.valid() {
			migrateBoard(&c)
			s.Config = c
			if !strings.Contains(string(b), `"Guided"`) {
				s.Config.Guided = true
				for k, m := range s.Config.Maps {
					if m.KeyLayout > 0 {
						m.Wireless = true
						s.Config.Maps[k] = m
					}
				}
			}
		} else {
			s.Notice = "Configuration illisible, valeurs par défaut chargées."
		}
	}
	s.Config.restoreProfiles()
	s.Integration = detectSystem()
	s.BootAdaptive = s.Integration.Service && s.Integration.Adaptive
	if s.Integration.Service {
		s.Config.OpenRGBMode = "external"
	}
	if path := installedRGB(); path != "" {
		rgbExe = path
	}
	s.Active = s.Config.Index
	_, e = os.Stat(rgbExe)
	s.Ready = e == nil || s.Integration.Service
	if !s.Ready {
		s.Status = "OpenRGB à préparer"
	}
	initLogin(silent)
	if recovering {
		attachDesktop()
		companion.Log("agent-recovered " + version)
	} else {
		companion.Log("agent-start " + version)
	}
	platform()
	go batteryLoop()
	go windowsLoop()
	if !s.Demo {
		mouse.Start()
		go engine()
		if !recovering {
			go launchServer(silent)
			startReleaseCheck()
		}
	}
	go func() {
		for {
			time.Sleep(time.Second)
			mu.Lock()
			interested := false
			for _, profile := range s.Config.Profiles {
				if strings.TrimSpace(profile.App) != "" {
					interested = true
					break
				}
			}
			mu.Unlock()
			if !interested {
				continue
			}
			app := foreground()
			mu.Lock()
			old := s.Active
			s.Active = s.Config.Index
			for i, p := range s.Config.Profiles {
				if app != "" && strings.EqualFold(app, strings.TrimSpace(p.App)) {
					s.Active = i
					break
				}
			}
			if old != s.Active {
				changed()
			}
			mu.Unlock()
		}
	}()
	sub, err := frontend.Files()
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))
	server := http.Server{ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != addr || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != site) {
			w.WriteHeader(403)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Header.Get("X-Prism") != "1" || r.Method != "POST" {
				w.WriteHeader(403)
				return
			}
			api(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})}
	if !silent && !recovering {
		go func() {
			if waitForUIReady() {
				browser()
			}
		}()
	}
	serveLocal(&server, l, addr)
}

var lastMouseDiscovery time.Time

func activity(key, name string) {
	mu.Lock()
	nowTime := time.Now()
	now := nowTime.UnixMilli()
	searchMouseNow := false
	if key == "Souris" {
		mouse.Wake()
		if s.Online && !s.Demo && !hasG502(s.Devices) && nowTime.Sub(lastMouseDiscovery) >= 20*time.Second {
			lastMouseDiscovery = nowTime
			searchMouseNow = true
		}
	}
	// Re-arm only on a new keyboard wake, never during continuous typing.
	if key == "Clavier" && !s.Scanning && now-s.Inputs[key].At >= 60000 {
		triedRecovery = false
	}
	s.Inputs[key] = Input{name, now}
	mu.Unlock()
	if searchMouseNow {
		select {
		case searchMouse <- struct{}{}:
		default:
		}
	}
}
func defaultMap(i int) Mapping {
	return Mapping{X: 50, Y: 15 + i%5*17, Width: 65, Light: 100, Dim: 30, Level: 15, Off: 60, Fade: 500}
}
func lastInput(d Device, m Mapping) int64 {
	if m.Source == "" {
		return 0
	}
	at := s.Inputs[m.Source].At
	if d.G502 && len(m.Source) == 12 && !m.Strict {
		at = max(at, s.Inputs["Souris"].At)
	}
	if d.Kind == 5 && len(m.Source) == 12 && !m.Strict {
		at = max(at, s.Inputs["Clavier"].At)
	}
	return at
}
func brightness(m Mapping, now int64) float64 { return levelFor(Device{}, m, now) }
func levelFor(d Device, m Mapping, now int64) float64 {
	if !s.Config.On || !m.Enabled || s.Locked && s.Config.Lock {
		return 0
	}
	level := float64(m.Light) / 100
	if m.Source == "" {
		return level
	}
	at := lastInput(d, m)
	if at == 0 {
		if (d.Kind == 5 && m.Source != "Tous") || (len(m.Source) == 12 && m.Strict) {
			return level
		}
		at = start.UnixMilli()
	}
	idle := int(now - at)
	for _, stage := range [][2]int{{m.Dim, m.Level}, {m.Off, 0}} {
		if stage[0] > 0 && idle >= stage[0]*1000 {
			k := math.Min(1, float64(idle-stage[0]*1000+1)/float64(max(1, m.Fade)))
			level *= 1 - k*(1-float64(stage[1])/100)
		}
	}
	return level
}
