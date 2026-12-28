package agent

import (
	"bytes"
	"testing"
)

func TestExplicitPixelModes(t *testing.T) {
	for _, name := range []string{"Static", "Steady", "Custom", "Breath"} {
		for _, flags := range []int{32, 32 | 512} {
			b := staticFixture(flags)
			i := bytes.Index(b, []byte("Static"))
			copy(b[i:], name)
			le.PutUint32(b[i+7+32:], 1)
			d, e := parse(b)
			want := flags == 32 && name != "Breath"
			if e != nil || d.Direct != want || d.Global || (d.pixelMode != nil) != want {
				t.Fatal(name, flags, e, d)
			}
			if want && (int(le.Uint32(d.pixelMode)) != len(d.pixelMode) || !bytes.Contains(d.pixelMode, []byte(name))) {
				t.Fatal("descriptor")
			}
		}
	}
}
func TestLayoutReplacement(t *testing.T) {
	a, _ := parse(fixture())
	b, _ := parse(fixture())
	b.Points[0], b.Points[1] = b.Points[1], b.Points[0]
	if sameControllers([]Device{a}, []Device{b}) {
		t.Fatal("matrix change missed")
	}
}
func FuzzController(f *testing.F) {
	for _, b := range [][]byte{fixture(), staticFixture(64), reportedG502(0, 32), nil} {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		d, e := parse(b)
		if e != nil {
			return
		}
		if len(d.Points) != d.Count || d.Global && d.Direct {
			t.Fatal("layout or modes")
		}
		if d.G502 && (d.Global || d.pixelMode != nil || d.directMode != nil || d.solid != nil || d.Direct && d.Count != 8) {
			t.Fatal("mouse routing")
		}
	})
}
