// to override the USB Manufacturer or Product names:
//
// tinygo flash -target circuitplay-express -ldflags="-X main.usbManufacturer='TinyGopher Labs' -X main.usbProduct='GopherKeyboard' -X main.usbSerial='XXXXX'" examples/hid-keyboard
//
// you can also override the VID/PID. however, only set this if you know what you are doing,
// since changing it can make it difficult to reflash some devices.
package main

import (
	"github.com/helvionics/soc/rp2"
	"github.com/helvionics/soc/usb"
	"github.com/helvionics/soc/usb/hid/keyboard"
	"strconv"
	"time"
)

var usbVID, usbPID string
var usbManufacturer, usbProduct, usbSerial string

func main() {
	button := rp2.GPIO15
	button.Configure(rp2.PinConfig{Mode: rp2.PinInputPullup})

	kb := keyboard.Port()
	rp2.InitUSB() // no-op if already init'd by serial.usb

	for {
		if !button.Get() {
			kb.Write([]byte("tinygo"))
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func init() {
	if usbVID != "" {
		vid, _ := strconv.ParseUint(usbVID, 0, 16)
		usb.VendorID = uint16(vid)
	}

	if usbPID != "" {
		pid, _ := strconv.ParseUint(usbPID, 0, 16)
		usb.ProductID = uint16(pid)
	}

	if usbManufacturer != "" {
		usb.Manufacturer = usbManufacturer
	}

	if usbProduct != "" {
		usb.Product = usbProduct
	}

	if usbSerial != "" {
		usb.Serial = usbSerial
	}
}
