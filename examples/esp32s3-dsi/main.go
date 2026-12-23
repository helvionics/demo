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
	"tinygo.org/x/drivers"
	"tinygo.org/x/drivers/pixel"
)

const (
	dispWidth  = board.DisplayWidth
	dispHeight = board.DisplayHeight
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

	sprite := makeSprite(96)
	gradient := makeGradientBand(dispWidth, 45)
	bullseye := makeBullseye(160)

	present := func(label string) {
		start := time.Now()
		if err := disp.Display(); err != nil {
			fmt.Println("Display error:", err)
			return
		}
		fmt.Printf("scene=%s rot=%d vsync=%dus\n", label, disp.Rotation(), time.Since(start).Microseconds())
	}

	// Render initial scene immediately.
	drawColorBars(&disp, gradient)
	present("colorbars")

	rotations := []drivers.Rotation{
		drivers.Rotation0,
		drivers.Rotation90,
		drivers.Rotation180,
		drivers.Rotation270,
	}

	for {
		time.Sleep(2 * time.Second)

		// Show rotation support with a corner marker + bullseye bitmap.
		for _, rot := range rotations {
			_ = disp.SetRotation(rot)
			drawRotationCard(&disp, bullseye)
			present("rotation")
			time.Sleep(1200 * time.Millisecond)
		}
		_ = disp.SetRotation(drivers.Rotation0)

		// Smooth 30-frame bouncing pixel.Image sprite at VSYNC.
		fmt.Println("scene=bounce (30 frames)")
		bx, by := int16(40), int16(60)
		vx, vy := int16(14), int16(11)
		const boxSize = 96
		for range 30 {
			disp.FillScreen(color.RGBA{R: 12, G: 16, B: 28, A: 255})
			drawBorder(&disp, color.RGBA{R: 0, G: 200, B: 160, A: 255}, 4)
			_ = disp.DrawBitmap(bx, by, sprite)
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

		drawColorBars(&disp, gradient)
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

func drawColorBars(d *st7701s.Device, grad pixel.Image[pixel.RGB565BE]) {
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

	// Blit 4 gradient bands using DrawBitmap.
	for band := range 4 {
		_ = d.DrawBitmap(0, int16(barH+band*45), grad)
	}
	drawBorder(d, color.RGBA{R: 255, G: 255, B: 255, A: 255}, 4)
}

func drawRotationCard(d *st7701s.Device, bullseye pixel.Image[pixel.RGB565BE]) {
	w, h := d.Size()
	d.FillScreen(color.RGBA{R: 24, G: 28, B: 36, A: 255})

	// Top-left red square and top cyan header bar make rotation immediately obvious.
	_ = d.FillRectangle(12, 12, w-24, 36, color.RGBA{R: 0, G: 180, B: 220, A: 255})
	_ = d.FillRectangle(12, 12, 64, 36, color.RGBA{R: 255, G: 60, B: 60, A: 255})

	bw, bh := bullseye.Size()
	_ = d.DrawBitmap((w-int16(bw))/2, (h-int16(bh))/2+16, bullseye)
	drawBorder(d, color.RGBA{R: 255, G: 220, B: 0, A: 255}, 4)
}

func makeGradientBand(w, h int) pixel.Image[pixel.RGB565BE] {
	img := pixel.NewImage[pixel.RGB565BE](w, h)
	for x := range w {
		v := uint8(x * 255 / (w - 1))
		c := pixel.NewColor[pixel.RGB565BE](v, 255-v, v/2+64)
		for y := range h {
			img.Set(x, y, c)
		}
	}
	return img
}

func makeBullseye(size int) pixel.Image[pixel.RGB565BE] {
	img := pixel.NewImage[pixel.RGB565BE](size, size)
	cx, cy := size/2, size/2
	bg := pixel.NewColor[pixel.RGB565BE](24, 28, 36)
	white := pixel.NewColor[pixel.RGB565BE](255, 255, 255)
	cyan := pixel.NewColor[pixel.RGB565BE](0, 220, 255)
	orange := pixel.NewColor[pixel.RGB565BE](255, 140, 0)
	red := pixel.NewColor[pixel.RGB565BE](255, 40, 40)

	for y := range size {
		dy := y - cy
		for x := range size {
			dx := x - cx
			d2 := dx*dx + dy*dy
			c := bg
			switch {
			case d2 <= 14*14:
				c = red
			case d2 >= 38*38 && d2 <= 44*44:
				c = orange
			case d2 >= 68*68 && d2 <= 74*74:
				c = cyan
			case x == cx || y == cy:
				c = white
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func makeSprite(size int) pixel.Image[pixel.RGB565BE] {
	img := pixel.NewImage[pixel.RGB565BE](size, size)
	outline := pixel.NewColor[pixel.RGB565BE](255, 255, 255)
	for y := range size {
		for x := range size {
			if x < 4 || x >= size-4 || y < 4 || y >= size-4 {
				img.Set(x, y, outline)
				continue
			}
			r := uint8(80 + x*170/size)
			g := uint8(240 - y*170/size)
			b := uint8(160)
			img.Set(x, y, pixel.NewColor[pixel.RGB565BE](r, g, b))
		}
	}
	return img
}
