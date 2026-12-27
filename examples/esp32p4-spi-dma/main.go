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

// Free GPIO pins on the Waveshare ESP32-P4-Module-DEV-KIT 40-pin header.
// Routing SDO and SDI to the same pin uses the GPIO matrix for internal loopback.
const (
	spiSCK  = esp32.GPIO3
	spiLoop = esp32.GPIO4
	spiCS0  = esp32.GPIO5
)

//go:align 64
var txBuf [256]byte

//go:align 64
var rxBuf [256]byte

//go:align 64
var unalignedBacking [256]byte

func runSPIDMALoopbackTests() bool {
	fmt.Println("--- Phase 1: ESP32-P4 SPI2 AXI-GDMA Loopback (Modes 0..3, Unaligned, TX/RX-only) ---")
	for i := range txBuf {
		txBuf[i] = byte((i*7 + 0x13) & 0xFF)
	}

	spi := board.SPI2
	for mode := uint8(0); mode < 4; mode++ {
		if err := spi.Configure(esp32.SPIConfig{
			Frequency:    10_000_000,
			Mode:         mode,
			SCK:          spiSCK,
			SDO:          spiLoop,
			SDI:          spiLoop,
			DMAThreshold: 64,
		}); err != nil {
			fmt.Printf("[FAIL] SPI2 Configure mode %d: %v\n", mode, err)
			return false
		}
		clear(rxBuf[:])
		if err := spi.Tx(txBuf[:], rxBuf[:]); err != nil || !bytes.Equal(txBuf[:], rxBuf[:]) {
			fmt.Printf("[FAIL] SPI2 DMA mode %d: err=%v rx[:8]=%x\n", mode, err, rxBuf[:8])
			return false
		}
		fmt.Printf("[PASS] SPI2 AXI-GDMA mode %d full-duplex (256B @ 10 MHz)\n", mode)
	}

	// Unaligned RX slice with dirty sentinel bytes sharing 64-byte L1 D-Cache lines.
	for i := range unalignedBacking {
		unalignedBacking[i] = 0xA5
	}
	rxSlice := unalignedBacking[7 : 7+200]
	if err := spi.Tx(txBuf[:200], rxSlice); err != nil {
		fmt.Println("[FAIL] unaligned RX Tx:", err)
		return false
	}
	if !bytes.Equal(txBuf[:200], rxSlice) {
		fmt.Printf("[FAIL] unaligned RX mismatch: got[:8]=%x\n", rxSlice[:8])
		return false
	}
	for i := range 7 {
		if unalignedBacking[i] != 0xA5 {
			fmt.Printf("[FAIL] head sentinel[%d] corrupted: 0x%02x\n", i, unalignedBacking[i])
			return false
		}
	}
	for i := 207; i < len(unalignedBacking); i++ {
		if unalignedBacking[i] != 0xA5 {
			fmt.Printf("[FAIL] tail sentinel[%d] corrupted: 0x%02x\n", i, unalignedBacking[i])
			return false
		}
	}
	fmt.Println("[PASS] SPI2 AXI-GDMA unaligned RX (64B head/mid/tail split, sentinels intact)")

	// Polled fallback (< 64B threshold).
	clear(rxBuf[:17])
	if err := spi.Tx(txBuf[:17], rxBuf[:17]); err != nil || !bytes.Equal(txBuf[:17], rxBuf[:17]) {
		fmt.Printf("[FAIL] polled fallback (17B): err=%v\n", err)
		return false
	}
	fmt.Println("[PASS] SPI2 polled fallback (17B < 64B threshold)")

	// TX-only AXI-GDMA (256B).
	if err := spi.Tx(txBuf[:], nil); err != nil {
		fmt.Println("[FAIL] TX-only AXI-GDMA:", err)
		return false
	}
	fmt.Println("[PASS] SPI2 AXI-GDMA TX-only (256B)")

	// RX-only AXI-GDMA (256B).
	for i := range rxBuf {
		rxBuf[i] = 0x55
	}
	if err := spi.Tx(nil, rxBuf[:]); err != nil {
		fmt.Println("[FAIL] RX-only AXI-GDMA:", err)
		return false
	}
	fmt.Println("[PASS] SPI2 AXI-GDMA RX-only (256B)")

	// Post-cleanup full-duplex AXI-GDMA check.
	clear(rxBuf[:])
	if err := spi.Tx(txBuf[:], rxBuf[:]); err != nil || !bytes.Equal(txBuf[:], rxBuf[:]) {
		fmt.Printf("[FAIL] post-cleanup full-duplex: err=%v\n", err)
		return false
	}
	fmt.Println("[PASS] SPI2 AXI-GDMA post-cleanup full-duplex OK")
	return true
}

func runConcurrentSPIDeviceTest() bool {
	fmt.Println("--- Phase 2: Concurrent Multi-CS SPIDevice + Goroutine Yield ---")
	spi := board.SPI2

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
	board.InitLED()

	fmt.Printf("=== %s SPI2 AXI-GDMA Test ===\n", board.Name)

	ok1 := runSPIDMALoopbackTests()
	ok2 := runConcurrentSPIDeviceTest()

	if ok1 && ok2 {
		fmt.Println("ESP32P4_SPI_DMA_TEST_PASS")
	} else {
		fmt.Println("ESP32P4_SPI_DMA_TEST_FAIL")
	}

	for {
		board.ToggleLED()
		time.Sleep(500 * time.Millisecond)
	}
}
