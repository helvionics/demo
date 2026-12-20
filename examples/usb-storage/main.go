package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/usb/msc"
)

func main() {
	board.InitLED()
	if flash := board.Flash(); flash != nil {
		msc.Port(flash)
	}
	board.InitUSB()

	for {
		board.ToggleLED()
		time.Sleep(500 * time.Millisecond)
	}
}
