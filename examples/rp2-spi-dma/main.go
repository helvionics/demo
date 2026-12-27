package main

import (
	"board"
	"bytes"
	"fmt"
	"runtime"
	"sync/atomic"
	"time"

	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

func enableLoopback(spi *rp2.SPI) {
	spi.Bus.SSPCR1.ClearBits(reg.SPI0_SSPCR1_SSE)
	spi.Bus.SSPCR1.SetBits(reg.SPI0_SSPCR1_LBM)
	spi.Bus.SSPCR1.SetBits(reg.SPI0_SSPCR1_SSE)
}

func runSPIDMALoopbackTests() (string, bool) {
	var tx [256]byte
	var rx [256]byte
	for i := range tx {
		tx[i] = byte((i*7 + 0x13) & 0xFF)
	}

	spi := board.SPI0
	for mode := uint8(0); mode < 4; mode++ {
		if err := spi.Configure(rp2.SPIConfig{
			Frequency:    10_000_000,
			Mode:         mode,
			SCK:          board.SPI0_SCK_PIN,
			SDO:          board.SPI0_SDO_PIN,
			SDI:          board.SPI0_SDI_PIN,
			DMAThreshold: 32,
		}); err != nil {
			return fmt.Sprintf("[FAIL] Configure mode %d: %v", mode, err), false
		}
		enableLoopback(spi)
		clear(rx[:])
		if err := spi.Tx(tx[:], rx[:]); err != nil || !bytes.Equal(tx[:], rx[:]) {
			return fmt.Sprintf("[FAIL] mode %d DMA loopback: err=%v rx[:8]=%x", mode, err, rx[:8]), false
		}
	}

	// Polled fallback (< 32B threshold).
	clear(rx[:11])
	if err := spi.Tx(tx[:11], rx[:11]); err != nil || !bytes.Equal(tx[:11], rx[:11]) {
		return fmt.Sprintf("[FAIL] polled fallback (11B): err=%v", err), false
	}

	// TX-only DMA (128B).
	if err := spi.Tx(tx[:128], nil); err != nil {
		return fmt.Sprintf("[FAIL] TX-only DMA: %v", err), false
	}

	// RX-only DMA with default 0x00 repeat (128B).
	for i := range 128 {
		rx[i] = 0xAA
	}
	if err := spi.Tx(nil, rx[:128]); err != nil {
		return fmt.Sprintf("[FAIL] RX-only (0x00) DMA: %v", err), false
	}
	for i := range 128 {
		if rx[i] != 0x00 {
			return fmt.Sprintf("[FAIL] RX-only (0x00) byte[%d]=0x%02x", i, rx[i]), false
		}
	}

	// RX-only DMA with custom 0xA5 repeat (128B).
	clear(rx[:128])
	if err := spi.Tx([]byte{0xA5}, rx[:128]); err != nil {
		return fmt.Sprintf("[FAIL] RX-only (0xA5) DMA: %v", err), false
	}
	for i := range 128 {
		if rx[i] != 0xA5 {
			return fmt.Sprintf("[FAIL] RX-only (0xA5) byte[%d]=0x%02x", i, rx[i]), false
		}
	}

	// Post-cleanup full-duplex DMA check.
	clear(rx[:])
	if err := spi.Tx(tx[:], rx[:]); err != nil || !bytes.Equal(tx[:], rx[:]) {
		return fmt.Sprintf("[FAIL] post-cleanup full-duplex: err=%v", err), false
	}

	// Concurrent multi-CS SPIDevice + goroutine yield check.
	devA := spi.NewDevice(rp2.SPIDeviceConfig{
		CS:        board.GP5,
		Frequency: 4_000_000,
		Mode:      rp2.Mode0,
	})
	devB := spi.NewDevice(rp2.SPIDeviceConfig{
		CS:        rp2.NoPin,
		Frequency: 1_000_000,
		Mode:      rp2.Mode3,
	})

	var stopWorker atomic.Bool
	var workerTicks atomic.Uint32
	go func() {
		for !stopWorker.Load() {
			workerTicks.Add(1)
			runtime.Gosched()
		}
	}()

	var failCount atomic.Uint32
	var doneCount atomic.Uint32

	go func() {
		var w, r [256]byte
		for iter := range 10 {
			for i := range w {
				w[i] = byte(0xA0 ^ iter ^ i)
			}
			clear(r[:])
			if err := devA.Tx(w[:], r[:]); err != nil || !bytes.Equal(w[:], r[:]) {
				failCount.Add(1)
			}
		}
		doneCount.Add(1)
	}()

	go func() {
		var cmd, cmdRx [8]byte
		var pay, payRx [256]byte
		for iter := range 10 {
			for i := range cmd {
				cmd[i] = byte(0x50 + iter + i)
			}
			for i := range pay {
				pay[i] = byte(0x33 ^ iter ^ i)
			}
			clear(cmdRx[:])
			clear(payRx[:])
			bus := devB.Begin()
			err1 := bus.Tx(cmd[:], cmdRx[:])
			err2 := bus.Tx(pay[:], payRx[:])
			devB.End()
			if err1 != nil || err2 != nil || !bytes.Equal(cmd[:], cmdRx[:]) || !bytes.Equal(pay[:], payRx[:]) {
				failCount.Add(1)
			}
		}
		doneCount.Add(1)
	}()

	for doneCount.Load() < 2 {
		runtime.Gosched()
	}
	stopWorker.Store(true)

	if failCount.Load() != 0 || workerTicks.Load() == 0 {
		return fmt.Sprintf("[FAIL] concurrent SPIDevice: fails=%d workerTicks=%d", failCount.Load(), workerTicks.Load()), false
	}

	return fmt.Sprintf("modes0-3=OK polled=OK txOnly=OK rxOnly00=OK rxOnlyA5=OK concurrent=20/20 workerTicks=%d", workerTicks.Load()), true
}

func main() {
	board.InitLED()
	summary, ok := runSPIDMALoopbackTests()

	// Visual indicator on RGB LED (active-low): green = pass, red = fail.
	if ok {
		board.LED_GREEN.Low()
	} else {
		board.LED_RED.Low()
	}

	// Periodically print result over USB CDC so a host connecting after boot sees it.
	for {
		fmt.Printf("=== %s RP2 SPI DMA Test ===\r\n%s\r\n", board.Name, summary)
		if ok {
			fmt.Print("RP2_SPI_DMA_TEST_PASS\r\n")
		} else {
			fmt.Print("RP2_SPI_DMA_TEST_FAIL\r\n")
		}
		time.Sleep(1 * time.Second)
	}
}
