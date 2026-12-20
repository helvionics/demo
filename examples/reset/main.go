// Prints why the chip last reset, then resets it with board.CPUReset.
package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(2 * time.Second)

	println("reset reason:", board.ResetReason().String())
	println("reset reason raw:", board.ResetReasonRaw())

	println("resetting in 3 seconds")
	time.Sleep(3 * time.Second)
	board.CPUReset()
}
