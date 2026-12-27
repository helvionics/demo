package main

import (
	"board"
	"bytes"
	"fmt"
	"runtime"
	"sync/atomic"
	"time"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Free GPIO pins on ESP32-S3-N16R8-DevKit. Routing SDO and SDI to the same pin
// uses the GPIO matrix for internal loopback without external jumpers.
const (
	spiSCK  = esp32.GPIO12
	spiLoop = esp32.GPIO11
	spiCS0  = esp32.GPIO10
)

var txBuf [256]byte
var rxBuf [256]byte

func runSPIDMALoopbackTests() bool {
	fmt.Println("--- Phase 1: ESP32-S3 SPI2 GDMA Loopback (Modes 0..3, Polled, TX/RX-only) ---")
	for i := range txBuf {
		txBuf[i] = byte((i*7 + 0x13) & 0xFF)
	}

	spi := board.SPI0 // Hardware SPI2 (FSPI)
	for mode := uint8(0); mode < 4; mode++ {
		if err := spi.Configure(esp32.SPIConfig{
			Frequency:    10_000_000,
			Mode:         mode,
			SCK:          spiSCK,
			SDO:          spiLoop,
			SDI:          spiLoop,
			DMAThreshold: 32,
		}); err != nil {
			fmt.Printf("[FAIL] SPI2 Configure mode %d: %v\n", mode, err)
			return false
		}
		clear(rxBuf[:])
		if err := spi.Tx(txBuf[:], rxBuf[:]); err != nil || !bytes.Equal(txBuf[:], rxBuf[:]) {
			fmt.Printf("[FAIL] SPI2 DMA mode %d: err=%v rx[:8]=%x\n", mode, err, rxBuf[:8])
			return false
		}
		fmt.Printf("[PASS] SPI2 GDMA mode %d full-duplex (256B @ 10 MHz)\n", mode)
	}

	// Polled fallback (< 32B threshold).
	clear(rxBuf[:17])
	if err := spi.Tx(txBuf[:17], rxBuf[:17]); err != nil || !bytes.Equal(txBuf[:17], rxBuf[:17]) {
		fmt.Printf("[FAIL] polled fallback (17B): err=%v\n", err)
		return false
	}
	fmt.Println("[PASS] SPI2 polled fallback (17B < 32B threshold)")

	// TX-only GDMA (256B).
	if err := spi.Tx(txBuf[:], nil); err != nil {
		fmt.Println("[FAIL] TX-only GDMA:", err)
		return false
	}
	fmt.Println("[PASS] SPI2 GDMA TX-only (256B)")

	// RX-only GDMA (256B).
	for i := range rxBuf {
		rxBuf[i] = 0x55
	}
	if err := spi.Tx(nil, rxBuf[:]); err != nil {
		fmt.Println("[FAIL] RX-only GDMA:", err)
		return false
	}
	fmt.Println("[PASS] SPI2 GDMA RX-only (256B)")

	// Post-cleanup full-duplex GDMA check.
	clear(rxBuf[:])
	if err := spi.Tx(txBuf[:], rxBuf[:]); err != nil || !bytes.Equal(txBuf[:], rxBuf[:]) {
		fmt.Printf("[FAIL] post-cleanup full-duplex: err=%v\n", err)
		return false
	}
	fmt.Println("[PASS] SPI2 GDMA post-cleanup full-duplex OK")
	return true
}

func runConcurrentSPIDeviceTest() bool {
	fmt.Println("--- Phase 2: Concurrent Multi-CS SPIDevice + Goroutine Yield ---")
	spi := board.SPI0

	devA := spi.NewDevice(esp32.SPIDeviceConfig{
		CS:        spiCS0,
		Frequency: 4_000_000,
		Mode:      esp32.Mode0,
	})
	devB := spi.NewDevice(esp32.SPIDeviceConfig{
		CS:        esp32.NoPin,
		Frequency: 1_000_000,
		Mode:      esp32.Mode3,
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
		fmt.Printf("[FAIL] concurrent SPIDevice: fails=%d workerTicks=%d\n", failCount.Load(), workerTicks.Load())
		return false
	}
	fmt.Printf("[PASS] Concurrent SPIDevice (20 transfers, workerTicks=%d)\n", workerTicks.Load())
	return true
}

func main() {
	time.Sleep(150 * time.Millisecond)

	fmt.Printf("=== %s SPI2 GDMA Test ===\n", board.Name)

	ok1 := runSPIDMALoopbackTests()
	ok2 := runConcurrentSPIDeviceTest()

	if ok1 && ok2 {
		fmt.Println("ESP32S3_SPI_DMA_TEST_PASS")
	} else {
		fmt.Println("ESP32S3_SPI_DMA_TEST_FAIL")
	}

	for {
		time.Sleep(time.Second)
	}
}
