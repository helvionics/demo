//go:build !soc.esp32s3

package main

import (
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

func defaultSPI() *esp32.SPI { return &esp32.SPI{Bus: reg.SPI2} }
