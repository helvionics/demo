//go:build !(soc.esp32s3 && usbotg)

package main

func initOptionalUSB() {}
