package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestProbeFeedback(t *testing.T) {
	b := readReport([]byte("\"Ouverture\"\n{\"Results\":{}}\n"), nil)
	if b.Error == "" || len(b.Log) != 1 {
		t.Fatal(b)
	}
	b = readReport([]byte("\"Ouverture\"\n"), context.DeadlineExceeded)
	if !strings.Contains(b.Error, "12 s") {
		t.Fatal(b)
	}
	b = readReport([]byte(`{"Results":{"Clavier":{"Percent":71}}}`), nil)
	if b.Error != "" || b.Results["Clavier"].Percent != 71 {
		t.Fatal(b)
	}
}
func TestSecondChannel(t *testing.T) {
	if _, ok := matchReply([]byte{0x11, 1, 8, 0x1c, 31, 2, 0}, 1, 8, 0x1b); ok {
		t.Fatal("unrelated reply")
	}
	b, ok := matchReply([]byte{0x10, 1, 8, 0x1b, 31, 2, 0}, 1, 8, 0x1b)
	if !ok || b[0] != 31 {
		t.Fatal(b)
	}
	for code, kind := range map[uint16]string{0x40b5: "Clavier", 0x4099: "Souris"} {
		q := func(slot, feat, op byte, args ...byte) []byte {
			if feat == 0 && args[1] == 3 {
				return []byte{2}
			}
			if feat == 2 {
				return []byte{0, 0, 0, 0, 0, 0, 4, byte(code >> 8), byte(code), 0, 0, 0, 0}
			}
			return nil
		}
		if model(featureName(q, 1)) != kind {
			t.Fatal(code)
		}
	}
}
func TestOneRecovery(t *testing.T) {
	saved, attempted, next := s, triedRecovery, nextScan
	defer func() { s = saved; triedRecovery = attempted; nextScan = next }()
	now := time.Now().Add(time.Minute)
	s = State{Online: true, Inputs: map[string]Input{"Clavier": {At: now.UnixMilli()}}, Config: Config{Maps: map[string]Mapping{"kbd": {KeyLayout: 1, Enabled: true}}}}
	if !recoverMissing(now) {
		t.Fatal("no recovery")
	}
	<-rescan
	s.Scanning = false
	if recoverMissing(now.Add(time.Minute)) {
		t.Fatal("repeated rescan")
	}
}
