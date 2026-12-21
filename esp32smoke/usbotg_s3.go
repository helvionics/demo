//go:build soc.esp32s3 && usbotg

package main

import (
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initOptionalUSB() {
	esp32.InitUSBOTG()
	if usb.USBCDC != nil {
		_ = usb.USBCDC.WriteByte('!')
	}
}
