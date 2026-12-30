package agent

import (
	"context"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestStateSubscription(t *testing.T) {
	old := s
	defer func() { s = old }()
	s = State{Change: 7, Instance: "beta"}
	request := func(after uint64, instance string, ctx context.Context) <-chan bool {
		req := httptest.NewRequest("POST", "/api/state", nil).WithContext(ctx)
		req.Header.Set("X-Prism-After", strconv.FormatUint(after, 10))
		req.Header.Set("X-Prism-Instance", instance)
		done := make(chan bool, 1)
		go func() { done <- awaitChange(req) }()
		return done
	}
	expect := func(ch <-chan bool, want bool) {
		t.Helper()
		select {
		case got := <-ch:
			if got != want {
				t.Fatal(got)
			}
		case <-time.After(time.Second):
			t.Fatal("missed event")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	expect(request(6, "beta", ctx), true)
	expect(request(7, "previous", ctx), true)
	a, b := request(7, "beta", ctx), request(7, "beta", ctx)
	select {
	case <-a:
		t.Fatal("did not wait")
	case <-time.After(20 * time.Millisecond):
	}
	mu.Lock()
	changed()
	mu.Unlock()
	expect(a, true)
	expect(b, true)
	c := request(8, "beta", ctx)
	cancel()
	expect(c, false)
}
