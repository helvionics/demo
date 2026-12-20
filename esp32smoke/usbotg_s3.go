//go:build soc.esp32s3 && usbotg

package main

import (
	"github.com/helvionics/soc/hal/usb"
	"github.com/helvionics/soc/mcu/espressif/esp32"
)

func initOptionalUSB() {
	esp32.InitUSBOTG()
	if usb.USBCDC != nil {
		_ = usb.USBCDC.WriteByte('!')
	}
}
