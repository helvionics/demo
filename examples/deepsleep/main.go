// Deep sleep with a timer and a pin as wake sources.
//
// Each wake is a reset. The wake count stays in a retained register.
package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/hal"
)

func main() {
	time.Sleep(2 * time.Second)

	ds := board.DeepSleep()

	reason := board.ResetReason()
	count := uint32(0)
	if reason == hal.ResetDeepSleep {
		count = ds.ReadRetained(0) + 1
	}
	ds.WriteRetained(0, count)
	println("reset reason:", reason.String(), "wake count:", count)

	if err := ds.WakeAfter(10 * time.Second); err != nil {
		println("timer wake:", err.Error())
	}
	if err := ds.WakeOnPin(false); err != nil {
		println("pin wake:", err.Error())
	}

	println("deep sleep for 10 seconds, or until the wake pin goes low")
	time.Sleep(100 * time.Millisecond)
	if err := ds.Sleep(); err != nil {
		println("sleep:", err.Error())
	}
}
