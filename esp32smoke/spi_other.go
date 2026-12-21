//go:build !soc.esp32s3

package main

import "go.helvionics.tech/soc/mcu/espressif/esp32"

func defaultSPI() *esp32.SPI { return esp32.SPI2 }
