package main

// Full 480x480 PSRAM double-buffered ST7701S display demo using
// go.helvionics.tech/drivers/st7701s and tinygo.org/x/drivers/pixel.
// Target: -target=pkg:go.helvionics.tech/board/guition/esp32-s3-4848s040

import (
	"board"
	"fmt"
	"image/color"
	"time"

	"go.helvionics.tech/drivers/fbdisplay"
	"go.helvionics.tech/drivers/st7701s"
	"tinygo.org/x/drivers/pixel"
)

const (
	dispWidth  = board.DisplayWidth
	dispHeight = board.DisplayHeight
	stripH     = 16
)

func main() {
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("=== %s ST7701S Pixel Driver Demo ===\n", board.Name)

	if err := board.InitDisplayVideo(); err != nil {
		fmt.Println("InitDisplayVideo error:", err)
		return
	}

	cs, sck, sda, bl := board.DisplaySPIPins()
	disp := st7701s.New(board.DSI, cs, sck, sda, bl)
	err := disp.Configure(st7701s.Config{
		Config: fbdisplay.Config{
			Width:  dispWidth,
			Height: dispHeight,
			Framebuffers: [][]byte{
				board.DisplayFramebufferBytes(0),
				board.DisplayFramebufferBytes(1),
			},
		},
	})
	if err != nil {
		fmt.Println("st7701s Configure error:", err)
		return
	}
	fmt.Println("ST7701S double-buffered PSRAM streaming started")

	strip := pixel.NewImage[pixel.RGB565BE](dispWidth, stripH)
	boxImg := pixel.NewImage[pixel.RGB565BE](96, 96)

	present := func(label string) {
		start := time.Now()
		if err := disp.Display(); err != nil {
			fmt.Println("Display error:", err)
			return
		}
		fmt.Printf("scene=%s vsync=%dus\n", label, time.Since(start).Microseconds())
	}

	drawColorBars(&disp, strip)
	present("colorbars")

	for {
		time.Sleep(2 * time.Second)

		drawConcentricRings(&disp, strip)
		present("rings")
		time.Sleep(2 * time.Second)

		drawTestCard(&disp, strip)
		present("testcard")
		time.Sleep(2 * time.Second)

		fmt.Println("scene=bounce (30 frames)")
		bx, by := int16(40), int16(60)
		vx, vy := int16(14), int16(11)
		const boxSize = 96
		for frame := range 30 {
			drawBounceFrame(&disp, boxImg, bx, by, frame)
			_ = disp.Display()
			bx += vx
			by += vy
			if bx <= 8 || bx+boxSize >= dispWidth-8 {
				vx = -vx
			}
			if by <= 8 || by+boxSize >= dispHeight-8 {
				vy = -vy
			}
		}

		drawColorBars(&disp, strip)
		present("colorbars")
	}
}

func drawBorder(d *st7701s.Device, c color.RGBA, thickness int16) {
	w, h := d.Size()
	for i := range thickness {
		d.DrawFastHLine(0, w-1, i, c)
		d.DrawFastHLine(0, w-1, h-1-i, c)
		d.DrawFastVLine(i, 0, h-1, c)
		d.DrawFastVLine(w-1-i, 0, h-1, c)
	}
}

func drawColorBars(d *st7701s.Device, strip pixel.Image[pixel.RGB565BE]) {
	bars := [8]color.RGBA{
		{R: 255, G: 255, B: 255, A: 255},
		{R: 255, G: 255, B: 0, A: 255},
		{R: 0, G: 255, B: 255, A: 255},
		{R: 0, G: 255, B: 0, A: 255},
		{R: 255, G: 0, B: 255, A: 255},
		{R: 255, G: 0, B: 0, A: 255},
		{R: 0, G: 0, B: 255, A: 255},
		{R: 0, G: 0, B: 0, A: 255},
	}
	const barW = dispWidth / 8
	const barH = 300
	for i, c := range bars {
		_ = d.FillRectangle(int16(i*barW), 0, barW, barH, c)
	}

	// Render 4 separate R, G, B, and grayscale gradient bands via DrawBitmap.
	row := strip.LimitHeight(1)
	for band := range 4 {
		for x := range dispWidth {
			v := uint8(x * 255 / (dispWidth - 1))
			var c pixel.RGB565BE
			switch band {
			case 0:
				c = pixel.NewRGB565BE(v, 0, 0)
			case 1:
				c = pixel.NewRGB565BE(0, v, 0)
			case 2:
				c = pixel.NewRGB565BE(0, 0, v)
			default:
				c = pixel.NewRGB565BE(v, v, v)
			}
			row.Set(x, 0, c)
		}
		yStart := barH + band*45
		for y := yStart; y < yStart+45; y++ {
			_ = d.DrawBitmap(0, int16(y), row)
		}
	}
	drawBorder(d, color.RGBA{R: 255, G: 255, B: 255, A: 255}, 4)
}

func drawConcentricRings(d *st7701s.Device, strip pixel.Image[pixel.RGB565BE]) {
	const cx, cy = dispWidth / 2, dispHeight / 2
	for y0 := 0; y0 < dispHeight; y0 += stripH {
		for sy := range stripH {
			y := y0 + sy
			dy := y - cy
			dy2 := dy * dy
			b := uint8((y * 255) / dispHeight)
			for x := range dispWidth {
				dx := x - cx
				d2 := dx*dx + dy2
				r := uint8((d2 >> 8) & 0xFF)
				g := uint8((x * 255) / dispWidth)
				if (d2/1200)%2 == 0 {
					strip.Set(x, sy, pixel.NewRGB565BE(r, g, b))
				} else {
					strip.Set(x, sy, pixel.NewRGB565BE(255-r, 255-g, b))
				}
			}
		}
		_ = d.DrawBitmap(0, int16(y0), strip)
	}
	drawBorder(d, color.RGBA{R: 255, G: 220, B: 0, A: 255}, 4)
}

func drawTestCard(d *st7701s.Device, strip pixel.Image[pixel.RGB565BE]) {
	bgDark := pixel.NewRGB565BE(24, 28, 36)
	bgLight := pixel.NewRGB565BE(48, 56, 72)
	grid := pixel.NewRGB565BE(96, 112, 136)
	white := pixel.NewRGB565BE(255, 255, 255)
	cyan := pixel.NewRGB565BE(0, 220, 255)
	orange := pixel.NewRGB565BE(255, 140, 0)
	red := pixel.NewRGB565BE(255, 40, 40)

	const cx, cy = dispWidth / 2, dispHeight / 2
	for y0 := 0; y0 < dispHeight; y0 += stripH {
		for sy := range stripH {
			y := y0 + sy
			dy := y - cy
			dy2 := dy * dy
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
					c = red
				}
				if x == cx || y == cy {
					c = white
				}
				strip.Set(x, sy, c)
			}
		}
		_ = d.DrawBitmap(0, int16(y0), strip)
	}
	drawBorder(d, color.RGBA{R: 255, G: 255, B: 255, A: 255}, 4)
}

func drawBounceFrame(d *st7701s.Device, box pixel.Image[pixel.RGB565BE], bx, by int16, frame int) {
	d.FillScreen(color.RGBA{R: 12, G: 16, B: 28, A: 255})

	bw, bh := box.Size()
	fill := pixel.NewRGB565BE(uint8(80+frame*5), uint8(240-frame*5), uint8(120+frame*4))
	outline := pixel.NewRGB565BE(255, 255, 255)
	for y := range bh {
		isEdgeY := y < 4 || y >= bh-4
		for x := range bw {
			if isEdgeY || x < 4 || x >= bw-4 {
				box.Set(x, y, outline)
			} else {
				box.Set(x, y, fill)
			}
		}
	}
	_ = d.DrawBitmap(bx, by, box)
	drawBorder(d, color.RGBA{R: 0, G: 200, B: 160, A: 255}, 4)
}
