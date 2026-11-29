package main

import (
	"bytes"
	"encoding/binary"
	"image/color"
)

// makeICO tekent een 32x32 icoon (Speed Editor met jog-wiel) als .ico (32-bit DIB).
func makeICO(wheel color.RGBA) []byte {
	const W = 32
	px := make([]color.RGBA, W*W)
	set := func(x, y int, c color.RGBA) {
		if x >= 0 && x < W && y >= 0 && y < W {
			px[y*W+x] = c
		}
	}
	body := color.RGBA{45, 45, 48, 255}
	edge := color.RGBA{90, 90, 95, 255}
	key := color.RGBA{205, 205, 210, 255}
	for y := 6; y <= 25; y++ {
		for x := 1; x <= 30; x++ {
			if (x == 1 || x == 30) && (y == 6 || y == 25) {
				continue
			}
			c := body
			if y == 6 || y == 25 || x == 1 || x == 30 {
				c = edge
			}
			set(x, y, c)
		}
	}
	for _, kx := range []int{4, 8, 12} {
		for _, ky := range []int{10, 15, 20} {
			for dy := 0; dy < 3; dy++ {
				for dx := 0; dx < 3; dx++ {
					set(kx+dx, ky+dy, key)
				}
			}
		}
	}
	cx, cy, rr := 22.5, 15.5, 7.0
	for y := 0; y < W; y++ {
		for x := 0; x < W; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			d := dx*dx + dy*dy
			if d <= rr*rr {
				c := wheel
				if d <= 2.2*2.2 {
					c = color.RGBA{wheel.R / 2, wheel.G / 2, wheel.B / 2, 255}
				}
				set(x, y, c)
			}
		}
	}

	var dib bytes.Buffer
	hdr := []any{uint32(40), int32(W), int32(W * 2), uint16(1), uint16(32), uint32(0),
		uint32(W * W * 4), int32(0), int32(0), uint32(0), uint32(0)}
	for _, v := range hdr {
		binary.Write(&dib, binary.LittleEndian, v)
	}
	for y := W - 1; y >= 0; y-- {
		for x := 0; x < W; x++ {
			p := px[y*W+x]
			dib.Write([]byte{p.B, p.G, p.R, p.A})
		}
	}
	dib.Write(make([]byte, W*W/8)) // AND-masker (alles via alpha)

	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, []uint16{0, 1, 1})
	out.Write([]byte{W, W, 0, 0})
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(32))
	binary.Write(&out, binary.LittleEndian, uint32(dib.Len()))
	binary.Write(&out, binary.LittleEndian, uint32(22))
	out.Write(dib.Bytes())
	return out.Bytes()
}

var (
	colActive  = color.RGBA{60, 200, 90, 255}
	colOff     = color.RGBA{140, 140, 145, 255}
	colPaused  = color.RGBA{80, 140, 235, 255}
	colWaiting = color.RGBA{235, 170, 40, 255}
)

func statusColor(s string) color.RGBA {
	switch s {
	case "active":
		return colActive
	case "off":
		return colOff
	case "paused":
		return colPaused
	}
	return colWaiting
}
