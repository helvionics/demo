//go:build soc.esp32s3 && usbotg

package main

import (
	"github.com/helvionics/soc/esp32"
	"github.com/helvionics/soc/usb"
)

func initOptionalUSB() {
	esp32.InitUSBOTG()
	if usb.USBCDC != nil {
		_ = usb.USBCDC.WriteByte('!')
	}
}
