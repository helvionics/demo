package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/usb/hid/mouse"
)

func main() {
	board.InitLED()
	board.InitUSB()
	m := mouse.Port()

	for {
		board.ToggleLED()
		m.Move(10, 0)
		time.Sleep(500 * time.Millisecond)
		m.Move(-10, 0)
		time.Sleep(500 * time.Millisecond)
	}
}
