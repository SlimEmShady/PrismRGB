package agent

import (
	"fmt"
	"time"

	"prism/internal/logitech"
)

// Called under hidAccess. Do not select by slot alone: keyboards can share a receiver.
func openMouse(stopping func() bool) (*logitech.Link, error) {
	deadline := time.Now().Add(7 * time.Second)
	for _, paths := range collections() {
		if time.Now().After(deadline) || stopping() {
			break
		}
		r := openReceiver(paths, deadline)
		r.lighting = true
		for _, slot := range []byte{1, 2, 255} {
			if stopping() || time.Now().After(deadline) {
				break
			}
			if !logitech.IsG502(featureName(r.request, slot)) {
				continue
			}
			return logitech.NewLink(func(feature, op byte, args ...byte) []byte {
				release := op == 5 && len(args) == 3 && args[1] == 0
				if stopping() && !release {
					return nil
				}
				time.Sleep(9 * time.Millisecond)
				r.until = time.Now().Add(time.Second)
				return r.request(slot, feature, op, args...)
			}, r.close), nil
		}
		r.close()
	}
	return nil, fmt.Errorf("G502 inaccessible · réveille la souris")
}
