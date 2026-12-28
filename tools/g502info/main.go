// Diagnostic en lecture seule. Seuls les paquets OpenRGB 0 et 1 sont envoyés.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

var le = binary.LittleEndian

func readSDK(c net.Conn, index, kind uint32) ([]byte, error) {
	if kind > 1 {
		return nil, fmt.Errorf("lecture uniquement")
	}
	size := 4 * kind
	req := []byte("ORGB")
	for _, v := range []uint32{index, kind, size} {
		req = le.AppendUint32(req, v)
	}
	if kind == 1 {
		req = le.AppendUint32(req, 0)
	} // SDK v0 comme PrismRGB
	c.SetDeadline(time.Now().Add(4 * time.Second))
	if _, e := c.Write(req); e != nil {
		return nil, e
	}
	var h [16]byte
	if _, e := io.ReadFull(c, h[:]); e != nil {
		return nil, e
	}
	n := le.Uint32(h[12:])
	if string(h[:4]) != "ORGB" || le.Uint32(h[8:]) != kind || n > 16<<20 {
		return nil, fmt.Errorf("inventaire modifie ou invalide, reessaie")
	}
	data := make([]byte, n)
	_, e := io.ReadFull(c, data)
	return data, e
}
func describe(data []byte) (result string, err error) {
	defer func() {
		if recover() != nil {
			result = ""
			err = fmt.Errorf("description SDK incomplete")
		}
	}()
	b := bytes.NewReader(data)
	take := func(n int) []byte {
		if n > b.Len() {
			panic("overflow")
		}
		i := len(data) - b.Len()
		b.Seek(int64(n), io.SeekCurrent)
		return data[i : i+n]
	}
	u := func() uint32 { return le.Uint32(take(4)) }
	short := func() int { return int(le.Uint16(take(2))) }
	str := func() string { return strings.TrimRight(string(take(short())), "\x00") }
	u()
	if u() != 6 || !strings.Contains(strings.ToUpper(str()), "G502") {
		return "", nil
	}
	for i := 0; i < 4; i++ {
		take(short())
	} // pas de serie ni chemin dans le rapport
	count, active := short(), u()
	if count > 256 {
		panic("modes")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "G502 | SDK v0 | %d modes | actif #%d\n", count, active)
	for i := 0; i < count; i++ {
		name := str()
		value, flags := u(), u()
		take(8)
		low, high := u(), u()
		take(8)
		mode, n := u(), short()
		take(n * 4)
		fmt.Fprintf(&out, "#%d %.48q val=%d flags=0x%X type=%d couleurs=%d [%d-%d]\n", i, name, value, flags, mode, n, low, high)
	}
	zones := short()
	for i := 0; i < zones; i++ {
		take(short())
		take(16)
		take(short())
	}
	fmt.Fprintf(&out, "%d zones | %d LED\n", zones, short())
	return out.String(), nil
}
func report(c net.Conn) error {
	data, e := readSDK(c, 0, 0)
	if e != nil {
		return e
	}
	if len(data) != 4 || le.Uint32(data) > 256 {
		return fmt.Errorf("inventaire invalide")
	}
	found := false
	for i := uint32(0); i < le.Uint32(data); i++ {
		d, e := readSDK(c, i, 1)
		if e != nil {
			return e
		}
		msg, e := describe(d)
		if e != nil {
			return e
		}
		if msg != "" {
			fmt.Print(msg)
			found = true
		}
	}
	if !found {
		return fmt.Errorf("G502 absente de la liste OpenRGB. Reveille-la puis reessaie")
	}
	return nil
}
func main() {
	fmt.Println("PrismRGB | Diagnostic G502 - lecture seule")
	c, e := net.DialTimeout("tcp", "127.0.0.1:6742", 3*time.Second)
	if e == nil {
		e = report(c)
		c.Close()
	}
	if e != nil {
		fmt.Println("OpenRGB :", e)
	}
	fmt.Println("\nEntree pour fermer.")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
