// Prints why the chip last reset, then resets it with rp2.CPUReset.
package main

import (
	"github.com/helvionics/soc/rp2"
	"time"
)

func main() {
	time.Sleep(2 * time.Second)

	println("reset reason:", rp2.ResetReason().String())
	println("reset reason raw:", rp2.ResetReasonRaw())

	println("resetting in 3 seconds")
	time.Sleep(3 * time.Second)
	rp2.CPUReset()
}
