// Package openrgb implements the local SDK wire protocol.
package openrgb

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

var le = binary.LittleEndian

// Client has exactly one owner, the session loop. Command packets are reused
// after Write returns. Reply bytes remain owned by the caller.
type Client struct {
	net.Conn
	packet []byte
	header [16]byte
}

func New(conn net.Conn) *Client { return &Client{Conn: conn} }

func (c *Client) Send(i, k int, b []byte) error {
	size := 16 + len(b)
	if cap(c.packet) < size {
		c.packet = make([]byte, size)
	}
	packet := c.packet[:size]
	copy(packet, "ORGB")
	le.PutUint32(packet[4:], uint32(i))
	le.PutUint32(packet[8:], uint32(k))
	le.PutUint32(packet[12:], uint32(len(b)))
	copy(packet[16:], b)
	c.SetWriteDeadline(time.Now().Add(time.Second))
	n, e := c.Write(packet)
	if e == nil && n != len(packet) {
		return io.ErrShortWrite
	}
	return e
}
func (c *Client) Ask(i, k int, data []byte) ([]byte, error) {
	if e := c.Send(i, k, data); e != nil {
		return nil, e
	}
	c.SetReadDeadline(time.Now().Add(4 * time.Second))
	h := c.header[:]
	if _, e := io.ReadFull(c, h); e != nil {
		return nil, e
	}
	n := le.Uint32(h[12:])
	if string(h[:4]) != "ORGB" || n > 16<<20 || int(le.Uint32(h[8:])) != k {
		return nil, fmt.Errorf("actualisation SDK")
	}
	b := make([]byte, n)
	_, e := io.ReadFull(c, b)
	return b, e
}

func (c *Client) Count() (int, error) {
	b, e := c.Ask(0, 0, nil)
	if e != nil {
		return 0, e
	}
	if len(b) != 4 || le.Uint32(b) > 256 {
		return 0, fmt.Errorf("réponse SDK incorrecte")
	}
	return int(le.Uint32(b)), nil
}
