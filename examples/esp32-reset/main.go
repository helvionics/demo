// Prints why the chip last reset, then resets it with esp32.CPUReset.
package main

import (
	"github.com/helvionics/soc/esp32"
	"time"
)

func main() {
	time.Sleep(2 * time.Second)

	println("reset reason:", esp32.ResetReason().String())
	println("reset reason raw:", esp32.ResetReasonRaw())

	println("resetting in 3 seconds")
	time.Sleep(3 * time.Second)
	esp32.CPUReset()
}
