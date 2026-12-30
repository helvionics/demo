package main

// Live OV5647 MIPI CSI-2 + ISP -> Official Raspberry Pi 7" MIPI DSI viewfinder
// demo with a translucent HUD overlay for Waveshare ESP32-P4-Module-DEV-KIT.
// Target: -target=pkg:go.helvionics.tech/board/waveshare/esp32p4-module-devkit

import (
	"board"
	"fmt"
	"time"

	"go.helvionics.tech/drivers/fbdisplay"
	"go.helvionics.tech/drivers/ov5647"
	"go.helvionics.tech/drivers/rpidisplay"
	"go.helvionics.tech/soc/hal"
)

const (
	dispWidth  = rpidisplay.Width
	dispHeight = rpidisplay.Height
	camWidth   = 800
	camHeight  = 640
	cropTop    = (camHeight - dispHeight) / 2
	cropStart  = cropTop * camWidth * 2
	cropEnd    = (cropTop + dispHeight) * camWidth * 2
)

// Display framebuffers (800x480 RGB565, 64-byte aligned in PSRAM).
//
//go:section .psram
//go:align 64
var dispFBs [2][dispWidth * dispHeight * 2]byte

// Camera capture buffers (800x640 RGB565 from ISP, 64-byte aligned in PSRAM).
//
//go:section .psram
//go:align 64
var camFBs [3][camWidth * camHeight * 2]byte

func main() {
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("=== %s OV5647 MIPI CSI + ISP Viewfinder Demo ===\n", board.Name)

	i2c, err := board.DefaultI2C()
	if err != nil {
		fmt.Println("DefaultI2C error:", err)
		return
	}
	if err := board.I2C0.SetBaudRate(100_000); err != nil {
		fmt.Println("SetBaudRate error:", err)
		return
	}

	// 1. Bring up MIPI DSI and the Official Raspberry Pi 7" Display.
	err = board.InitDSI(rpidisplay.Lanes, rpidisplay.LaneBitRateMbps, hal.PixelFormatRGB565, rpidisplay.DefaultTimings())
	if err != nil {
		fmt.Println("InitDSI error:", err)
		return
	}
	disp := rpidisplay.New(board.DSI, board.DSI, i2c, rpidisplay.DefaultI2CAddr)
	err = disp.Configure(rpidisplay.Config{
		Config: fbdisplay.Config{
			Framebuffers: [][]byte{dispFBs[0][:], dispFBs[1][:]},
		},
	})
	if err != nil {
		fmt.Println("rpidisplay Configure error:", err)
		return
	}
	fmt.Println("MIPI DSI 800x480 RGB565 started")

	// 2. Bring up MIPI CSI-2 + ISP (RAW8 GBRG -> RGB565).
	spec := ov5647.ModeInfo(ov5647.Mode800x640RAW8)
	err = board.InitCSI(spec.NumDataLanes, spec.LaneBitRateMbps, spec.Width, spec.Height, spec.InputFormat, hal.CameraFormatRGB565, spec.BayerOrder)
	if err != nil {
		fmt.Println("InitCSI error:", err)
		return
	}
	err = board.CSI.SetBuffers(camFBs[0][:], camFBs[1][:], camFBs[2][:])
	if err != nil {
		fmt.Println("CSI SetBuffers error:", err)
		return
	}
	if err := board.CSI.Start(); err != nil {
		fmt.Println("CSI Start error:", err)
		return
	}

	// 3. Probe, configure, and start the OV5647 camera sensor.
	cam := ov5647.New(i2c, ov5647.DefaultI2CAddr)
	if err := cam.Configure(ov5647.Config{Mode: ov5647.Mode800x640RAW8}); err != nil {
		fmt.Println("ov5647 Configure error:", err)
		return
	}
	if err := cam.Start(); err != nil {
		fmt.Println("ov5647 Start error:", err)
		return
	}
	fmt.Printf("OV5647 streaming %dx%d @ %dfps -> ISP RGB565 -> DSI\n", spec.Width, spec.Height, spec.FPS)

	// 4. Live viewfinder loop: center-crop 800x640 -> 800x480, draw HUD, swap.
	dispIdx := 1 // dispFBs[0] is active initially after rpidisplay.Configure.
	lastReport := time.Now()
	var shown, lastFPS, tick uint32

	for {
		frame, err := board.CSI.Capture()
		if err != nil {
			phyRX, stopSt := board.CSI.PHYStatus()
			fmt.Printf("CSI Capture error: %v (phy_rx=0x%x stop=0x%x overruns=%d dma_faults=%d)\n",
				err, phyRX, stopSt, board.CSI.OverrunCount(), board.CSI.DMAFaultCount())
			continue
		}

		// Both ISP RGB565 output and DSI RGB565 input are little-endian, so a
		// single contiguous copy transfers the center 800x480 region.
		fb := dispFBs[dispIdx][:]
		copy(fb, frame[cropStart:cropEnd])
		drawHUD(fb, lastFPS, tick)

		if err := board.DSI.SwapFramebuffer(fb); err != nil {
			fmt.Println("DSI SwapFramebuffer error:", err)
		}
		dispIdx ^= 1
		shown++
		tick++

		if elapsed := time.Since(lastReport); elapsed >= time.Second {
			lastFPS = shown
			phyRX, stopSt := board.CSI.PHYStatus()
			fmt.Printf("fps=%d csi_frames=%d dropped=%d overruns=%d csi_dma_faults=%d dsi_frames=%d underruns=%d dsi_dma_faults=%d phy_rx=0x%x stop=0x%x\n",
				shown, board.CSI.FrameCount(), board.CSI.DroppedCount(), board.CSI.OverrunCount(), board.CSI.DMAFaultCount(),
				board.DSI.FrameCount(), board.DSI.UnderrunCount(), board.DSI.DMAFaultCount(), phyRX, stopSt)
			shown = 0
			lastReport = time.Now()
		}
	}
}

// rgb565 packs 8-bit R, G, B into a little-endian RGB565 pixel value.
func rgb565(r, g, b uint8) uint16 {
	return uint16(r&0xF8)<<8 | uint16(g&0xFC)<<3 | uint16(b)>>3
}

func putPixel(fb []byte, x, y int, c uint16) {
	if x < 0 || x >= dispWidth || y < 0 || y >= dispHeight {
		return
	}
	off := (y*dispWidth + x) * 2
	fb[off] = byte(c)
	fb[off+1] = byte(c >> 8)
}

func fillRect(fb []byte, x, y, w, h int, c uint16) {
	lo, hi := byte(c), byte(c>>8)
	for dy := range h {
		row := (y + dy) * dispWidth * 2
		for dx := range w {
			off := row + (x+dx)*2
			fb[off] = lo
			fb[off+1] = hi
		}
	}
}

// dimRect darkens a rectangular region by 50% for a translucent HUD bar.
func dimRect(fb []byte, x, y, w, h int) {
	for dy := range h {
		row := (y + dy) * dispWidth * 2
		for dx := range w {
			off := row + (x+dx)*2
			px := uint16(fb[off]) | uint16(fb[off+1])<<8
			px = (px >> 1) & 0x7BEF
			fb[off] = byte(px)
			fb[off+1] = byte(px >> 8)
		}
	}
}

func drawHUD(fb []byte, fps, tick uint32) {
	white := rgb565(245, 245, 245)
	green := rgb565(64, 240, 128)
	red := rgb565(240, 48, 48)

	// Translucent top status bar.
	dimRect(fb, 0, 0, dispWidth, 34)

	// Pulsing REC indicator dot.
	if (tick/10)%2 == 0 {
		fillRect(fb, 16, 11, 12, 12, red)
	}
	drawText(fb, 36, 10, "LIVE  OV5647  800X480", 2, white)

	// Right-aligned FPS readout (zero allocations).
	var fpsBuf [6]byte
	fpsBuf[0], fpsBuf[1], fpsBuf[2], fpsBuf[3] = 'F', 'P', 'S', ':'
	fpsBuf[4] = byte('0' + (fps/10)%10)
	fpsBuf[5] = byte('0' + fps%10)
	drawText(fb, dispWidth-92, 10, string(fpsBuf[:]), 2, green)

	// Corner framing brackets.
	const m, arm, t = 24, 32, 2
	// Top-left (below HUD bar)
	fillRect(fb, m, 48, arm, t, white)
	fillRect(fb, m, 48, t, arm, white)
	// Top-right
	fillRect(fb, dispWidth-m-arm, 48, arm, t, white)
	fillRect(fb, dispWidth-m-t, 48, t, arm, white)
	// Bottom-left
	fillRect(fb, m, dispHeight-m-t, arm, t, white)
	fillRect(fb, m, dispHeight-m-arm, t, arm, white)
	// Bottom-right
	fillRect(fb, dispWidth-m-arm, dispHeight-m-t, arm, t, white)
	fillRect(fb, dispWidth-m-t, dispHeight-m-arm, t, arm, white)

	// Center reticle crosshair.
	cx, cy := dispWidth/2, dispHeight/2
	fillRect(fb, cx-16, cy, 10, 2, green)
	fillRect(fb, cx+8, cy, 10, 2, green)
	fillRect(fb, cx, cy-16, 2, 10, green)
	fillRect(fb, cx, cy+8, 2, 10, green)
	putPixel(fb, cx, cy, red)
	putPixel(fb, cx+1, cy, red)
	putPixel(fb, cx, cy+1, red)
	putPixel(fb, cx+1, cy+1, red)
}

func drawText(fb []byte, x, y int, s string, scale int, c uint16) {
	for i := range len(s) {
		g := glyph5x7(s[i])
		for col := range 5 {
			bits := g[col]
			for row := range 7 {
				if bits&(1<<row) != 0 {
					fillRect(fb, x+col*scale, y+row*scale, scale, scale, c)
				}
			}
		}
		x += 6 * scale
	}
}

// glyph5x7 returns a minimal 5x7 bitmap for uppercase HUD characters and digits.
func glyph5x7(ch byte) [5]byte {
	switch ch {
	case '0':
		return [5]byte{0x3E, 0x51, 0x49, 0x45, 0x3E}
	case '1':
		return [5]byte{0x00, 0x42, 0x7F, 0x40, 0x00}
	case '2':
		return [5]byte{0x42, 0x61, 0x51, 0x49, 0x46}
	case '3':
		return [5]byte{0x21, 0x41, 0x45, 0x4B, 0x31}
	case '4':
		return [5]byte{0x18, 0x14, 0x12, 0x7F, 0x10}
	case '5':
		return [5]byte{0x27, 0x45, 0x45, 0x45, 0x39}
	case '6':
		return [5]byte{0x3C, 0x4A, 0x49, 0x49, 0x30}
	case '7':
		return [5]byte{0x01, 0x71, 0x09, 0x05, 0x03}
	case '8':
		return [5]byte{0x36, 0x49, 0x49, 0x49, 0x36}
	case '9':
		return [5]byte{0x06, 0x49, 0x49, 0x29, 0x1E}
	case ':':
		return [5]byte{0x00, 0x36, 0x36, 0x00, 0x00}
	case 'E':
		return [5]byte{0x7F, 0x49, 0x49, 0x49, 0x41}
	case 'F':
		return [5]byte{0x7F, 0x09, 0x09, 0x09, 0x01}
	case 'I':
		return [5]byte{0x00, 0x41, 0x7F, 0x41, 0x00}
	case 'L':
		return [5]byte{0x7F, 0x40, 0x40, 0x40, 0x40}
	case 'O':
		return [5]byte{0x3E, 0x41, 0x41, 0x41, 0x3E}
	case 'P':
		return [5]byte{0x7F, 0x09, 0x09, 0x09, 0x06}
	case 'S':
		return [5]byte{0x46, 0x49, 0x49, 0x49, 0x31}
	case 'V':
		return [5]byte{0x1F, 0x20, 0x40, 0x20, 0x1F}
	case 'X':
		return [5]byte{0x63, 0x14, 0x08, 0x14, 0x63}
	default:
		return [5]byte{}
	}
}
