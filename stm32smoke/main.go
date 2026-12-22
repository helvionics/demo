package main

import (
	"board"
	"time"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

func main() {
	board.InitLED()

	// A board-owned timer next to the one that drives the runtime clock.
	_ = timer.Configure(stm32.PWMConfig{Period: 1e6})
	_ = timer.SetWraparoundInterrupt(func() {})
	_ = timer.SetMatchInterrupt(0, func(uint8) {})
	timer.Set(0, timer.Top()/2)

	for {
		board.ToggleLED()
		time.Sleep(500 * time.Millisecond)
	}
}
