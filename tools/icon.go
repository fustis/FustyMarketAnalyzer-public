//go:build ignore

// Build the Windows icon from the same geometry used for the wordmark in web/mark.svg.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func pixel(x, y float64) color.RGBA {
	a, b := math.Max(0, math.Abs(x-24)-10), math.Max(0, math.Abs(y-24)-10)
	if a*a+b*b > 169 {
		return color.RGBA{}
	}
	if x >= 11 && ((y >= 12 && y <= 19 && x <= 39-(y-12)*5/7) ||
		(y >= 23 && y <= 30 && x <= 32-(y-23)*5/7) ||
		(y >= 34 && y <= 40 && x <= 25-(y-34)*5/6)) {
		return color.RGBA{16, 22, 16, 255}
	}
	return color.RGBA{192, 244, 119, 255}
}
func render(n int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	const scale = 8
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var r, g, b, a int
			for j := 0; j < scale; j++ {
				for k := 0; k < scale; k++ {
					v := pixel((float64(x*scale+k)+.5)*48/float64(n*scale), (float64(y*scale+j)+.5)*48/float64(n*scale))
					r += int(v.R)
					g += int(v.G)
					b += int(v.B)
					a += int(v.A)
				}
			}
			const count = scale * scale
			img.SetRGBA(x, y, color.RGBA{byte(r / count), byte(g / count), byte(b / count), byte(a / count)})
		}
	}
	var p bytes.Buffer
	if err := png.Encode(&p, img); err != nil {
		panic(err)
	}
	return p.Bytes()
}
func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256}
	var head, body bytes.Buffer
	little := func(v any) {
		if err := binary.Write(&head, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	little([3]uint16{0, 1, uint16(len(sizes))})
	for _, s := range sizes {
		b := render(s)
		little([4]byte{byte(s), byte(s), 0, 0})
		little([2]uint16{1, 32})
		little([2]uint32{uint32(len(b)), uint32(6 + len(sizes)*16 + body.Len())})
		body.Write(b)
	}
	if err := os.WriteFile("assets/fusty.ico", append(head.Bytes(), body.Bytes()...), 0644); err != nil {
		panic(err)
	}
}
