package agent

import (
	"testing"
	"time"
)

func TestColdBatteryPlan(t *testing.T) {
	old := s
	defer func() { s = old }()
	now := time.Now()
	at := now.UnixMilli()
	s = State{Online: true, Devices: []Device{{Name: "G915 X LS"}, {Name: "G502 X PLUS"}}, Inputs: map[string]Input{"Souris": {At: at}}, Attempts: map[string]int64{}, Batteries: map[string]Battery{}, ReadStarted: at}
	want := measurementPlan(now, false)
	if len(want) != 2 {
		t.Fatal("no keyboard input", want)
	}
	sec := func(n int) map[string]bool { return measurementPlan(now.Add(time.Duration(n)*time.Second), false) }
	rememberReadings(want, sampleReport{Results: map[string]Battery{"Souris": {At: at + 500, Percent: 82}}}, at+1000)
	if len(sec(15)) != 0 || !sec(16)["Clavier"] || len(sec(16)) != 1 {
		t.Fatal("retry must target keyboard only")
	}
	rememberReadings(sec(16), sampleReport{}, at+17000)
	if len(sec(61)) > 0 || !sec(62)["Clavier"] {
		t.Fatal("second retry")
	}
	rememberReadings(sec(62), sampleReport{}, at+63000)
	if len(sec(600)) != 0 {
		t.Fatal("idle retries")
	}
	s.Inputs["Clavier"] = Input{At: at + 600000}
	if !sec(600)["Clavier"] || len(sec(600)) != 1 {
		t.Fatal("key wake")
	}
	s.ReadStarted = at + 600000
	rememberReadings(sec(600), sampleReport{Results: map[string]Battery{"Clavier": {Percent: 74, At: at + 601000}}}, at+601000)
	if len(sec(603)) != 0 || len(measurementPlan(now, true)) != 2 {
		t.Fatal("normal schedule")
	}
	s.Inputs["Clavier"] = Input{At: at + 900000}
	if !sec(900)["Clavier"] {
		t.Fatal("five minute refresh")
	}
}
