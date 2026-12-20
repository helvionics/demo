//go:build !soc.esp32s3

package main

import "github.com/helvionics/soc/mcu/espressif/esp32"

func defaultSPI() *esp32.SPI { return esp32.SPI2 }
