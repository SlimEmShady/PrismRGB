package openrgb

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

// A fresh SDK connection must not inherit stale headers or buffered payloads.
func TestReconnectAndResize(t *testing.T) {
	for attempt := 0; attempt < 64; attempt++ {
		a, b := net.Pipe()
		a.SetDeadline(time.Now().Add(2 * time.Second))
		b.SetDeadline(time.Now().Add(2 * time.Second))
		client, server := New(a), New(b)
		done := make(chan error, 1)
		go func() {
			defer b.Close()
			for _, n := range []int{966, 38, 0, 486} {
				packet := make([]byte, n+16)
				if _, err := io.ReadFull(b, packet); err != nil {
					done <- err
					return
				}
				if string(packet[:4]) != "ORGB" || int(le.Uint32(packet[12:])) != n || !bytes.Equal(packet[16:], bytes.Repeat([]byte{byte(attempt)}, n)) {
					done <- io.ErrUnexpectedEOF
					return
				}
				if err := server.Send(0, 1, packet[16:]); err != nil {
					done <- err
					return
				}
			}
			done <- nil
		}()
		for _, n := range []int{966, 38, 0, 486} {
			data := bytes.Repeat([]byte{byte(attempt)}, n)
			got, err := client.Ask(0, 1, data)
			if err != nil || !bytes.Equal(got, data) {
				a.Close()
				t.Fatal(attempt, n, err)
			}
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if _, err := client.Count(); err == nil {
			t.Fatal("disconnection not detected")
		}
		a.Close()
	}
}
