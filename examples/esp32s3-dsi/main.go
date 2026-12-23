package main

// Full 480x480 PSRAM double-buffered display demo for the Guition
// ESP32-S3-4848S040 Smart Display (-target=pkg:go.helvionics.tech/board/guition/esp32-s3-4848s040).

import (
	"board"
	"fmt"
	"time"
	"unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

const (
	dispWidth  = board.DisplayWidth
	dispHeight = board.DisplayHeight
)

// Two full 480x480 RGB565BE framebuffers (450 KB each) in external Octal PSRAM.
//
//go:section .psram
var fb [2][dispWidth * dispHeight]uint16

func main() {
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("=== %s Full-FB PSRAM Demo ===\n", board.Name)
	fmt.Printf("fb[0]=0x%X fb[1]=0x%X size=%d bytes each\n",
		uintptr(unsafe.Pointer(&fb[0][0])),
		uintptr(unsafe.Pointer(&fb[1][0])),
		len(fb[0])*2,
	)

	board.InitBacklight()
	board.InitDisplayPanel()
	fmt.Println("ST7701S 3-wire SPI init complete")

	dsi := &esp32.DSI{}
	if err := dsi.InitVideo(board.DisplayLaneConfig(), board.DisplayTimings()); err != nil {
		fmt.Println("InitVideo error:", err)
		return
	}

	drawColorBars(&fb[0])
	if err := dsi.SetFramebuffer(fbBytes(&fb[0])); err != nil {
		fmt.Println("SetFramebuffer error:", err)
		return
	}
	if err := dsi.StartVideo(); err != nil {
		fmt.Println("StartVideo error:", err)
		return
	}
	fmt.Println("Full 480x480 PSRAM streaming started")

	back := 1
	swap := func(label string) {
		start := time.Now()
		_ = dsi.SwapFramebuffer(fbBytes(&fb[back]))
		fmt.Printf("scene=%s fb=%d vsync=%dus\n", label, back, time.Since(start).Microseconds())
		back ^= 1
	}

	for {
		time.Sleep(2 * time.Second)

		drawConcentricRings(&fb[back])
		swap("rings")
		time.Sleep(2 * time.Second)

		drawTestCard(&fb[back])
		swap("testcard")
		time.Sleep(2 * time.Second)

		fmt.Println("scene=bounce (30 frames)")
		bx, by := 40, 60
		vx, vy := 14, 11
		const boxSize = 96
		for frame := range 30 {
			drawBounceFrame(&fb[back], bx, by, boxSize, frame)
			_ = dsi.SwapFramebuffer(fbBytes(&fb[back]))
			back ^= 1
			bx += vx
			by += vy
			if bx <= 8 || bx+boxSize >= dispWidth-8 {
				vx = -vx
			}
			if by <= 8 || by+boxSize >= dispHeight-8 {
				vy = -vy
			}
		}

		drawColorBars(&fb[back])
		swap("colorbars")
	}
}

func fbBytes(buf *[dispWidth * dispHeight]uint16) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(buf)*2)
}

func rgb565BE(r, g, b uint8) uint16 {
	v := uint16(r&0xF8)<<8 | uint16(g&0xFC)<<3 | uint16(b)>>3
	return (v >> 8) | (v << 8)
}

func drawBorder(buf *[dispWidth * dispHeight]uint16, c uint16, thickness int) {
	for y := range dispHeight {
		row := y * dispWidth
		if y < thickness || y >= dispHeight-thickness {
			for x := range dispWidth {
				buf[row+x] = c
			}
		} else {
			for x := range thickness {
				buf[row+x] = c
				buf[row+dispWidth-1-x] = c
			}
		}
	}
}

func drawColorBars(buf *[dispWidth * dispHeight]uint16) {
	bars := [8]uint16{
		rgb565BE(255, 255, 255),
		rgb565BE(255, 255, 0),
		rgb565BE(0, 255, 255),
		rgb565BE(0, 255, 0),
		rgb565BE(255, 0, 255),
		rgb565BE(255, 0, 0),
		rgb565BE(0, 0, 255),
		rgb565BE(0, 0, 0),
	}
	const barH = 300
	for y := range barH {
		row := y * dispWidth
		for x := range dispWidth {
			buf[row+x] = bars[x*8/dispWidth]
		}
	}
	for y := barH; y < dispHeight; y++ {
		row := y * dispWidth
		band := (y - barH) / 45
		for x := range dispWidth {
			v := uint8(x * 255 / (dispWidth - 1))
			switch band {
			case 0:
				buf[row+x] = rgb565BE(v, 0, 0)
			case 1:
				buf[row+x] = rgb565BE(0, v, 0)
			case 2:
				buf[row+x] = rgb565BE(0, 0, v)
			default:
				buf[row+x] = rgb565BE(v, v, v)
			}
		}
	}
	drawBorder(buf, rgb565BE(255, 255, 255), 4)
}

func drawConcentricRings(buf *[dispWidth * dispHeight]uint16) {
	const cx, cy = dispWidth / 2, dispHeight / 2
	for y := range dispHeight {
		dy := y - cy
		dy2 := dy * dy
		row := y * dispWidth
		for x := range dispWidth {
			dx := x - cx
			d2 := dx*dx + dy2
			r := uint8((d2 >> 8) & 0xFF)
			g := uint8((x * 255) / dispWidth)
			b := uint8((y * 255) / dispHeight)
			if (d2/1200)%2 == 0 {
				buf[row+x] = rgb565BE(r, g, b)
			} else {
				buf[row+x] = rgb565BE(255-r, 255-g, b)
			}
		}
	}
	drawBorder(buf, rgb565BE(255, 220, 0), 4)
}

func drawTestCard(buf *[dispWidth * dispHeight]uint16) {
	bgDark := rgb565BE(24, 28, 36)
	bgLight := rgb565BE(48, 56, 72)
	grid := rgb565BE(96, 112, 136)
	white := rgb565BE(255, 255, 255)
	cyan := rgb565BE(0, 220, 255)
	orange := rgb565BE(255, 140, 0)

	const cx, cy = dispWidth / 2, dispHeight / 2
	for y := range dispHeight {
		dy := y - cy
		dy2 := dy * dy
		row := y * dispWidth
		for x := range dispWidth {
			dx := x - cx
			d2 := dx*dx + dy2

			c := bgDark
			if ((x/40)+(y/40))%2 == 0 {
				c = bgLight
			}
			if x%40 == 0 || y%40 == 0 {
				c = grid
			}
			switch {
			case d2 >= 218*218 && d2 <= 222*222:
				c = white
			case d2 >= 158*158 && d2 <= 162*162:
				c = cyan
			case d2 >= 78*78 && d2 <= 82*82:
				c = orange
			case d2 <= 16*16:
				c = rgb565BE(255, 40, 40)
			}
			if x == cx || y == cy {
				c = white
			}
			buf[row+x] = c
		}
	}
	drawBorder(buf, white, 4)
}

func drawBounceFrame(buf *[dispWidth * dispHeight]uint16, bx, by, size, frame int) {
	bg := rgb565BE(12, 16, 28)
	for i := range buf {
		buf[i] = bg
	}
	fill := rgb565BE(uint8(80+frame*5), uint8(240-frame*5), uint8(120+frame*4))
	outline := rgb565BE(255, 255, 255)
	for y := by; y < by+size; y++ {
		row := y * dispWidth
		isEdgeY := y < by+4 || y >= by+size-4
		for x := bx; x < bx+size; x++ {
			if isEdgeY || x < bx+4 || x >= bx+size-4 {
				buf[row+x] = outline
			} else {
				buf[row+x] = fill
			}
		}
	}
	drawBorder(buf, rgb565BE(0, 200, 160), 4)
}
