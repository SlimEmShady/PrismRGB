package agent

import "os/exec"
import "time"

func hide(*exec.Cmd)        {}
func browser()              {}
func foreground() string    { return "" }
func readBootPhase() string { return "" }
func platform() {
	s.Demo = true
	s.Status = "Simulation locale"
	s.Devices = []Device{{ID: "mic", Name: "HyperX QuadCast S", Kind: 8, Count: 2, Direct: true}, {ID: "mouse", Name: "G502 X PLUS", Kind: 6, G502: true, Count: 8, Direct: true, Zones: []Zone{{"LIGHTSYNC", 8, 8, 8}}}, {ID: "kbd", Name: "G915 X LS", Kind: 5, Count: 121, Direct: true, Zones: []Zone{{"Keyboard", 106, 106, 106}, {"Extras", 15, 15, 15}}}, {ID: "tower", Name: "Z890 AORUS ELITE WIFI7", Kind: 0, Count: 255, Direct: true, Zones: []Zone{{"ARGB_V2_1", 0, 256, 240}, {"ARGB_V2_2", 0, 256, 0}, {"ARGB_V2_3", 0, 256, 0}, {"Chipset Accent", 1, 1, 1}, {"LED_C", 1, 1, 1}, {"I/O Cover", 13, 13, 13}}}}
	for i, d := range s.Devices {
		s.Devices[i].Split = splitBoard(d)
		s.Devices[i].NativeFixed = s.Devices[i].Split
		s.Devices[i].Modes = 1
		s.Devices[i].Shape = shape(d)
		if is915(d) {
			names := make([]string, 121)
			codes := make([]uint32, 121)
			names[15] = "Key: Pause/Break"
			codes[15] = 0x45
			names[107] = "Media Play/Pause"
			codes[107] = 0x9b
			names[115] = "Key: G8"
			codes[115] = 0xbb
			mapKeys(&s.Devices[i], names, codes)
		}
		m := fit(d, i)
		m.Enabled = true
		s.Config.Maps[d.ID] = m
	}
}

func probeDevices(req sampleRequest) sampleReport {
	stage("Simulation sans récepteur USB")
	return sampleReport{Results: map[string]Battery{}}
}

func removeIcons() {}

func readWindowsLevels() (map[string]Battery, error) {
	return map[string]Battery{"demo": {Name: "Casque de démonstration", Percent: 73, At: time.Now().UnixMilli()}}, nil
}

var simulatedLine string
var loginRegistry = loginStore{func() (string, error) { return simulatedLine, nil }, func(line string) error { simulatedLine = line; return nil }}

func disabledByOS() bool { return false }
func startupSettings()   {}
func rgbApps() string    { return "Simulation · aucun processus Windows." }

func openRGBRunning() (bool, error) { return false, nil }

func dispatchSetup()               {}
func detectSystem() Integration    { return Integration{} }
func manageSystem(a string) string { return "Simulation" }
func attachDesktop()               {}
func closeUI()                     {}
func installedRGB() string         { return "" }

func agentUsage() *processUsage { return nil }
