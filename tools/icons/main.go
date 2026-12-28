// Convert PrismRGB's vector mark into PNG-backed Windows icon resources.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	le := binary.LittleEndian
	h := make([]byte, 6+16*len(sizes))
	h[2] = 1
	h[4] = byte(len(sizes))
	pts := [][2]float64{{0, 33}, {18, 2}, {36, 33}, {14, 33}, {18, 26}, {24, 26}, {18, 15}, {7, 33}}
	for i, n := range sizes {
		img := image.NewNRGBA(image.Rect(0, 0, n, n))
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				hits := 0
				for a := 0; a < 8; a++ {
					for b := 0; b < 8; b++ {
						u := (float64(x) + (float64(a)+.5)/8) * 36 / float64(n)
						v := (float64(y) + (float64(b)+.5)/8) * 36 / float64(n)
						in := false
						for j, p := range pts {
							q := pts[(j+1)%len(pts)]
							if (p[1] > v) != (q[1] > v) && u < (q[0]-p[0])*(v-p[1])/(q[1]-p[1])+p[0] {
								in = !in
							}
						}
						if in {
							hits++
						}
					}
				}
				f := (float64(x) + .5) / float64(n)
				c := color.NRGBA{255, 0, 0, byte(hits * 255 / 64)}
				if f < .58 {
					f /= .58
					c.R = byte(136 + 119*f)
					c.G = byte(86 - 7*f)
					c.B = byte(255 - 89*f)
				} else {
					f = (f - .58) / .42
					c.G = byte(79 + 98*f)
					c.B = byte(166 - 80*f)
				}
				img.SetNRGBA(x, y, c)
			}
		}
		var buf bytes.Buffer
		png.Encode(&buf, img)
		p := h[6+i*16:]
		p[0] = byte(n)
		p[1] = byte(n)
		p[4] = 1
		p[6] = 32
		le.PutUint32(p[8:], uint32(buf.Len()))
		le.PutUint32(p[12:], uint32(len(h)))
		h = append(h, buf.Bytes()...)
	}
	if err := os.WriteFile("frontend/public/favicon.ico", h, 0644); err != nil {
		panic(err)
	}
}
