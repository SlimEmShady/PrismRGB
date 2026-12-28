package agent

// 32-bit DIB with a one-bit AND mask, ready for CreateIconFromResourceEx.
var digits = map[rune]string{
	'0': "111101101101111", '1': "010110010010111", '2': "111001111100111", '3': "111001111001111", '4': "101101111001001", '5': "111100111001111", '6': "111100111101111", '7': "111001010010010", '8': "111101111101111", '9': "111101111001111", '–': "000000111000000",
}

func badge(kind string, b Battery, now int64) []byte {
	data := make([]byte, 40+4096+128)
	le.PutUint32(data, 40)
	le.PutUint32(data[4:], 32)
	le.PutUint32(data[8:], 64)
	data[12] = 1
	data[14] = 32
	pixel := func(x, y int, c uint32) { le.PutUint32(data[40+4*((31-y)*32+x):], c) }
	text := []rune(display(b, now))
	color := uint32(0xffbf9aff)
	if kind == "Souris" {
		color = 0xff54e2ed
	}
	bg := uint32(0xff121423)
	if text[0] != '–' {
		if b.Charging {
			bg = 0xff06683e
		} else if b.Percent <= 20 {
			bg = 0xffb62931
		}
	}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			fill := bg
			if y >= 27 {
				fill = color
			}
			pixel(x, y, fill)
		}
	}
	width := 4
	if len(text) == 3 {
		width = 2
	}
	x0 := (32 - (4*len(text)-1)*width) / 2
	for j, d := range text {
		for i, bit := range digits[d] {
			if bit == '1' {
				for dy := 0; dy < 4; dy++ {
					for dx := 0; dx < width; dx++ {
						pixel(x0+(j*4+i%3)*width+dx, 3+(i/3)*4+dy, 0xffffffff)
					}
				}
			}
		}
	}
	return data
}
