package main

import (
	"board"
	"crypto/rand"
	"time"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/mcu/espressif/esp32/deepsleep"
	"go.helvionics.tech/soc/mcu/espressif/esp32/reg"
	"go.helvionics.tech/soc/mcu/espressif/esp32/watchdog"
)

func main() {
	board.InitLED()
	initOptionalUSB()

	// Reset reason
	_ = esp32.ResetReason().String()
	_ = esp32.ResetReasonRaw()

	// RNG & crypto/rand
	_, _ = esp32.GetRNG()
	var buf [16]byte
	_, _ = rand.Read(buf[:])

	// Peripherals
	i2c0 := &esp32.I2C{Bus: reg.I2C0}
	_ = i2c0.Configure(esp32.I2CConfig{SDA: esp32.GPIO4, SCL: esp32.GPIO5})
	_ = defaultSPI().Configure(esp32.SPIConfig{SCK: esp32.GPIO6, SDO: esp32.GPIO7, SDI: esp32.GPIO2})
	_ = esp32.Flash.Size()
	_ = watchdog.Configure(watchdog.Config{TimeoutMillis: 1000})
	watchdog.Update()

	// DeepSleep
	_ = deepsleep.WakeAfter(time.Second)
	deepsleep.WriteRetained(0, 0x1234)
	_ = deepsleep.ReadRetained(0)

	if false {
		_ = deepsleep.Sleep()
		esp32.CPUReset()
	}

	for {
		board.ToggleLED()
		time.Sleep(500 * time.Millisecond)
	}
}
