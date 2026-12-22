package main

import (
	"board"
	"crypto/rand"
	"time"

	"go.helvionics.tech/soc/hal/usb"
	_ "go.helvionics.tech/soc/hal/usb/adc/midi"
	_ "go.helvionics.tech/soc/hal/usb/hid/keyboard"
	_ "go.helvionics.tech/soc/hal/usb/hid/mouse"
	_ "go.helvionics.tech/soc/hal/usb/msc"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/deepsleep"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

func main() {
	board.InitLED()

	// USB CDC + generic USB stack
	rp2.InitUSB()
	if usb.USBCDC != nil {
		_ = usb.USBCDC.WriteByte('!')
	}

	// Reset reason & BOOTSEL
	_ = rp2.ResetReason().String()
	_ = rp2.ResetReasonRaw()
	_ = rp2.BootselButton()

	// RNG & crypto/rand
	_, _ = rp2.GetRNG()
	var buf [16]byte
	_, _ = rand.Read(buf[:])

	// Peripherals
	spi0 := &rp2.SPI{Bus: reg.SPI0}
	_ = spi0.Configure(rp2.SPIConfig{SCK: rp2.GPIO2, SDO: rp2.GPIO3, SDI: rp2.GPIO4})
	i2c0 := &rp2.I2C{Bus: reg.I2C0}
	_ = i2c0.Configure(rp2.I2CConfig{SDA: rp2.GPIO4, SCL: rp2.GPIO5})
	_ = board.PWM0.Configure(rp2.PWMConfig{})
	rp2.InitADC()
	adc := rp2.ADC{Pin: rp2.GPIO26}
	adc.Configure(rp2.ADCConfig{})
	_ = adc.Get()
	_ = rp2.Flash.Size()
	_ = rp2.Watchdog.Configure(rp2.WatchdogConfig{TimeoutMillis: 1000})
	rp2.Watchdog.Update()

	// DeepSleep
	_ = deepsleep.WakeAfter(time.Second)
	_ = deepsleep.WakeOnPin(rp2.GPIO6, true)
	deepsleep.WriteRetained(0, 0x1234)
	_ = deepsleep.ReadRetained(0)

	if false {
		_ = deepsleep.Sleep()
		rp2.CPUReset()
		rp2.EnterBootloader()
	}

	for {
		board.ToggleLED()
		time.Sleep(500 * time.Millisecond)
	}
}
