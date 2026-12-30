package main

// Full 800x480 PSRAM double-buffered Official Raspberry Pi 7" MIPI DSI display
// demo using go.helvionics.tech/drivers/rpidisplay and tinygo.org/x/drivers/pixel.
// Target: -target=pkg:go.helvionics.tech/board/waveshare/esp32p4-module-devkit

import (
	"board"
	"fmt"
	"image/color"
	"time"

	"go.helvionics.tech/drivers/fbdisplay"
	"go.helvionics.tech/drivers/rpidisplay"
	"go.helvionics.tech/soc/hal"
	"tinygo.org/x/drivers/pixel"
)

const (
	dispWidth  = rpidisplay.Width
	dispHeight = rpidisplay.Height
	stripH     = 16
)

// The DSI driver needs framebuffers that start on a cache line.
//
//go:section .psram
//go:align 64
var framebuffers [2][dispWidth * dispHeight * 2]byte

func main() {
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("=== %s Raspberry Pi 7\" MIPI DSI Demo ===\n", board.Name)

	i2c, err := board.DefaultI2C()
	if err != nil {
		fmt.Println("DefaultI2C error:", err)
		return
	}
	// Run I2C0 at 100 kHz for the display's 0x45 MCU (DefaultI2C defaults to 400 kHz).
	if err := board.I2C0.SetBaudRate(100_000); err != nil {
		fmt.Println("SetBaudRate error:", err)
		return
	}

	err = board.InitDSI(rpidisplay.Lanes, rpidisplay.LaneBitRateMbps, hal.PixelFormatRGB565, rpidisplay.DefaultTimings())
	if err != nil {
		fmt.Println("InitDSI error:", err)
		return
	}

	disp := rpidisplay.New(board.DSI, board.DSI, i2c, rpidisplay.DefaultI2CAddr)
	err = disp.Configure(rpidisplay.Config{
		Config: fbdisplay.Config{
			Framebuffers: [][]byte{framebuffers[0][:], framebuffers[1][:]},
		},
	})
	if err != nil {
		fmt.Println("rpidisplay Configure error:", err)
		return
	}
	fmt.Println("MIPI DSI 800x480 RGB565 double-buffered scanout started")

	strip := pixel.NewImage[pixel.RGB565BE](dispWidth, stripH)
	boxImg := pixel.NewImage[pixel.RGB565BE](96, 96)

	present := func(label string) {
		start := time.Now()
		if err := disp.Display(); err != nil {
			fmt.Println("Display error:", err)
		}
		fmt.Printf("scene=%s vsync=%dus frames=%d underruns=%d dma_faults=%d\n",
			label, time.Since(start).Microseconds(), board.DSI.FrameCount(), board.DSI.UnderrunCount(), board.DSI.DMAFaultCount())
	}

	drawColorBars(&disp, strip)
	present("colorbars")

	for {
		time.Sleep(2 * time.Second)

		drawTestCard(&disp, strip)
		present("testcard")
		time.Sleep(2 * time.Second)

		// Exercise PWM backlight dimming on the display MCU.
		for _, lvl := range []uint8{64, 140, 255} {
			_ = disp.SetBrightness(lvl)
			time.Sleep(300 * time.Millisecond)
		}

		fmt.Println("scene=bounce (60 frames)")
		bx, by := int16(40), int16(60)
		vx, vy := int16(12), int16(9)
		const boxSize = 96
		for frame := range 60 {
			drawBounceFrame(&disp, boxImg, bx, by, frame)
			if err := disp.Display(); err != nil {
				fmt.Println("Display error:", err)
			}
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

func drawBorder(d *rpidisplay.Device, c color.RGBA, thickness int16) {
	w, h := d.Size()
	_ = d.FillRectangle(0, 0, w, thickness, c)
	_ = d.FillRectangle(0, h-thickness, w, thickness, c)
	_ = d.FillRectangle(0, 0, thickness, h, c)
	_ = d.FillRectangle(w-thickness, 0, thickness, h, c)
}

func drawColorBars(d *rpidisplay.Device, strip pixel.Image[pixel.RGB565BE]) {
	bars := [8]color.RGBA{
		{255, 255, 255, 255},
		{255, 255, 0, 255},
		{0, 255, 255, 255},
		{0, 255, 0, 255},
		{255, 0, 255, 255},
		{255, 0, 0, 255},
		{0, 0, 255, 255},
		{0, 0, 0, 255},
	}
	barW := dispWidth / 8
	for i, c := range bars {
		_ = d.FillRectangle(int16(i*barW), 0, int16(barW), dispHeight-96, c)
	}
	for y := dispHeight - 96; y < dispHeight; y += stripH {
		for x := range dispWidth {
			g := uint8((x * 255) / (dispWidth - 1))
			px := pixel.NewColor[pixel.RGB565BE](g, g, g)
			for dy := range stripH {
				strip.Set(x, dy, px)
			}
		}
		_ = d.DrawBitmap(0, int16(y), strip)
	}
	drawBorder(d, color.RGBA{255, 255, 255, 255}, 4)
}

func drawTestCard(d *rpidisplay.Device, strip pixel.Image[pixel.RGB565BE]) {
	d.FillScreen(color.RGBA{18, 22, 32, 255})
	for x := int16(40); x < dispWidth; x += 40 {
		d.DrawFastVLine(x, 0, dispHeight-1, color.RGBA{42, 50, 68, 255})
	}
	for y := int16(40); y < dispHeight; y += 40 {
		d.DrawFastHLine(0, dispWidth-1, y, color.RGBA{42, 50, 68, 255})
	}
	d.DrawFastHLine(0, dispWidth-1, dispHeight/2, color.RGBA{240, 240, 240, 255})
	d.DrawFastVLine(dispWidth/2, 0, dispHeight-1, color.RGBA{240, 240, 240, 255})

	_ = d.FillRectangle(24, 24, 64, 64, color.RGBA{255, 0, 0, 255})
	_ = d.FillRectangle(dispWidth-88, 24, 64, 64, color.RGBA{0, 255, 0, 255})
	_ = d.FillRectangle(24, dispHeight-88, 64, 64, color.RGBA{0, 128, 255, 255})
	_ = d.FillRectangle(dispWidth-88, dispHeight-88, 64, 64, color.RGBA{255, 220, 0, 255})

	// Smooth RGB horizontal ramp in the center band.
	for y := 200; y < 280; y += stripH {
		for x := range dispWidth {
			r := uint8((x * 255) / (dispWidth - 1))
			b := uint8(255 - r)
			px := pixel.NewColor[pixel.RGB565BE](r, 96, b)
			for dy := range stripH {
				strip.Set(x, dy, px)
			}
		}
		_ = d.DrawBitmap(0, int16(y), strip)
	}
	drawBorder(d, color.RGBA{255, 255, 255, 255}, 4)
}

func drawBounceFrame(d *rpidisplay.Device, box pixel.Image[pixel.RGB565BE], bx, by int16, frame int) {
	d.FillScreen(color.RGBA{12, 16, 26, 255})
	drawBorder(d, color.RGBA{70, 110, 180, 255}, 4)

	phase := uint8(frame * 8)
	bw, bh := box.Size()
	for y := range bh {
		for x := range bw {
			r := uint8((x * 255) / (bw - 1))
			g := uint8((y * 255) / (bh - 1))
			b := phase
			box.Set(x, y, pixel.NewColor[pixel.RGB565BE](r, g, b))
		}
	}
	_ = d.DrawBitmap(bx, by, box)
}
