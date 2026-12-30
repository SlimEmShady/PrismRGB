package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// A separate copy of the agent performs the short HID exchange. The UI,
// tray and OpenRGB socket stay in the parent, including during driver timeouts.
type sampleRequest struct {
	Want  map[string]bool
	Hints map[string]hint
}
type hint struct {
	Group, Name string
	Slot        byte
}
type sampleReport struct {
	Results map[string]Battery
	Hints   map[string]hint
	Log     []string
	Error   string
}

var known = map[string]hint{}

func stage(format string, args ...any) {
	b, _ := json.Marshal(fmt.Sprintf(format, args...))
	fmt.Println(string(b))
}
func probeMain() {
	var req sampleRequest
	if json.NewDecoder(os.Stdin).Decode(&req) != nil {
		return
	}
	stage("Démarrage du lecteur de batterie")
	report := probeDevices(req)
	json.NewEncoder(os.Stdout).Encode(report)
}
func readReport(data []byte, err error) sampleReport {
	var report sampleReport
	var notes []string
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}
		var note string
		if json.Unmarshal(line, &note) == nil {
			notes = append(notes, note)
			continue
		}
		if json.Unmarshal(line, &report) != nil {
			continue
		}
	}
	if len(notes) > 28 {
		notes = append(notes[:8], notes[len(notes)-20:]...)
	}
	report.Log = notes
	switch {
	case err == context.DeadlineExceeded:
		report.Error = "Lecture interrompue après 12 s. Tu peux réessayer."
	case err != nil:
		report.Error = "Lecteur interrompu par Windows. Relance la mesure."
	case report.Results == nil:
		report.Error = "Le lecteur n’a pas renvoyé de résultat."
	case len(report.Results) == 0 && report.Error == "":
		report.Error = "Aucune mesure. Consulte le diagnostic USB ci-dessous."
	}
	return report
}
func sample(want map[string]bool) sampleReport {
	path, e := os.Executable()
	if e != nil {
		return sampleReport{Error: "Exécutable introuvable"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--battery-probe")
	hide(cmd)
	input, _ := json.Marshal(sampleRequest{want, known})
	cmd.Stdin = bytes.NewReader(input)
	cmd.WaitDelay = 500 * time.Millisecond
	data, e := cmd.Output()
	if ctx.Err() != nil {
		e = ctx.Err()
	}
	report := readReport(data, e)
	if report.Hints != nil {
		known = report.Hints
	}
	return report
}
func featureName(q query, slot byte) string {
	name := deviceName(q, slot)
	if model(name) != "" {
		return name
	}
	if idx := findFeature(q, slot, 3); idx != 0 {
		data := q(slot, idx, 0)
		if len(data) >= 13 {
			for i := 7; i < 13; i += 2 {
				switch uint16(data[i])<<8 | uint16(data[i+1]) {
				case 0x40b5, 0xc356:
					return "G915 X LS"
				case 0x4099, 0xc095:
					return "G502 X PLUS"
				}
			}
		}
	}
	return name
}
func matchReply(b []byte, slot, feature, op byte) ([]byte, bool) {
	if len(b) < 7 || (b[0] != 0x10 && b[0] != 0x11) || (b[1] != slot && !(slot == 255 && b[1] == 0)) {
		return nil, false
	}
	if b[2] == feature && b[3] == op {
		return b[4:], true
	}
	if (b[2] == 0xff || b[2] == 0x8f) && b[3] == feature && b[4] == op {
		return nil, true
	}
	return nil, false
}
func scanBlock(now time.Time) string {
	switch {
	case s.Config.NoBattery:
		return "Lecture désactivée. Active-la et applique les réglages."
	case s.Locked:
		return "Session verrouillée."
	case s.Scanning:
		return "Détection du matériel en cours."
	case !s.Online && !s.Demo:
		return "Connexion OpenRGB en attente."
	case now.Before(stableAfter):
		return fmt.Sprintf("Stabilisation USB · encore %d s", int(stableAfter.Sub(now).Seconds())+1)
	}
	return ""
}

// The first sample is independent of Raw Input. Expired readings never
// retrigger the boot sequence. Retries are per device and bounded.
func measurementPlan(now time.Time, manual bool) map[string]bool {
	want := map[string]bool{}
	for _, kind := range []string{"Clavier", "Souris"} {
		if !hasModel(kind) {
			continue
		}
		if manual {
			want[kind] = true
			continue
		}
		if s.Demo {
			continue
		}
		last := s.Attempts[kind]
		level := s.Batteries[kind].At
		elapsed := now.UnixMilli() - last
		if level == 0 && s.firstFailures[kind] < 3 {
			wait := [3]int64{0, 15000, 45000}[s.firstFailures[kind]]
			if elapsed >= wait {
				want[kind] = true
			}
			continue
		}
		if now.UnixMilli()-s.Inputs[kind].At >= 10000 {
			continue
		}
		interval := int64(300000)
		if level < last {
			interval = 60000
		}
		if elapsed >= interval {
			want[kind] = true
		}
	}
	return want
}
func rememberReadings(want map[string]bool, report sampleReport, finished int64) {
	if s.firstFailures == nil {
		s.firstFailures = map[string]int{}
	}
	for kind := range want {
		s.Attempts[kind] = finished
		if b, ok := report.Results[kind]; ok {
			s.Batteries[kind] = b
			// Compare successful samples to the actual query start, not its end.
			s.Attempts[kind] = s.ReadStarted
			delete(s.firstFailures, kind)
		} else if s.Batteries[kind].At == 0 && s.firstFailures[kind] < 3 {
			s.firstFailures[kind]++
		}
	}
}

// Caller holds mu. Reserve the scan before acknowledging a manual request.
func startReading(now time.Time, manual bool) string {
	if s.Reading {
		return "Une lecture est déjà en cours."
	}
	if reason := scanBlock(now); reason != "" {
		return reason
	}
	if manual && now.UnixMilli()-s.LastManual < 15000 {
		return "Attends 15 s entre deux relevés manuels."
	}
	want := measurementPlan(now, manual)
	if len(want) == 0 {
		if manual {
			return "Aucun modèle LIGHTSPEED compatible détecté."
		}
		return ""
	}
	if manual {
		s.LastManual = now.UnixMilli()
	}
	s.Reading = true
	changed()
	s.ReadStarted = now.UnixMilli()
	s.ReadError = ""
	go readBatteries(want)
	return ""
}
func readBatteries(want map[string]bool) {
	hidAccess.Lock()
	defer hidAccess.Unlock()
	mu.Lock()
	reason := scanBlock(time.Now())
	mu.Unlock()
	report := sampleReport{Error: reason}
	if reason == "" {
		report = sample(want)
	}
	mu.Lock()
	defer mu.Unlock()
	s.Reading = false
	changed()
	s.LastScan = time.Now().UnixMilli()
	s.Found = len(report.Results)
	s.ReadError = report.Error
	s.ReadLog = strings.Join(report.Log, "\n")
	if reason == "" {
		rememberReadings(want, report, s.LastScan)
	}
}
func batteryLoop() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for range t.C {
		mu.Lock()
		now := time.Now()
		if !recoverMissing(now) {
			startReading(now, false)
		}
		mu.Unlock()
	}
}
