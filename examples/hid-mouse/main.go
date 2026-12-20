package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/hal/usb/hid/mouse"
)

func main() {
	button := board.Button()

	mouse := mouse.Port()
	board.InitUSB()

	for {
		if !button.Get() {
			for j := 0; j < 5; j++ {
				for i := 0; i < 100; i++ {
					mouse.Move(1, 0)
					time.Sleep(1 * time.Millisecond)
				}

				for i := 0; i < 100; i++ {
					mouse.Move(0, 1)
					time.Sleep(1 * time.Millisecond)
				}

				for i := 0; i < 100; i++ {
					mouse.Move(-1, -1)
					time.Sleep(1 * time.Millisecond)
				}
			}

			time.Sleep(100 * time.Millisecond)
		}
	}
}
