package agent

import (
	"testing"
)

func TestSharedG502Mapping(t *testing.T) {
	d, err := parse(reportedG502(0, 32))
	if err != nil {
		t.Fatal(err)
	}
	local := localMouse()
	m := fit(d, 0)
	m.Enabled = true
	m.MouseAnimate = true
	maps := map[string]Mapping{d.ID: m}
	syncMouseMapping(maps, d, false)
	if maps[local.ID] != m {
		t.Fatal("missing fallback")
	}
	m.Enabled = false
	maps[local.ID] = m
	syncMouseMapping(maps, d, false)
	if maps[d.ID] != m {
		t.Fatal("opt out lost")
	}
	m.Enabled = true
	maps[d.ID] = m
	syncMouseMapping(maps, d, true)
	if maps[local.ID] != m {
		t.Fatal("settings not synchronized")
	}
}
func TestReceiverChanged(t *testing.T) {
	old := s
	defer func() { s = old }()
	s = State{Config: Config{On: true}, Inputs: map[string]Input{"Souris": {At: 120000}}}
	d := localMouse()
	m := fit(d, 0)
	m.Source = "123456789012"
	m.Enabled = true
	if ecoLevel(d, m, 120001) <= 0 {
		t.Fatal("mouse stayed asleep")
	}
	m.Strict = true
	if lastInput(d, m) != 0 {
		t.Fatal("strict input bypassed")
	}
}
