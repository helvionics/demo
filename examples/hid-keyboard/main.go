package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/usb/hid/keyboard"
)

func main() {
	board.InitLED()
	board.InitUSB()
	kb := keyboard.Port()

	for {
		board.ToggleLED()
		_, _ = kb.Write([]byte("hello\n"))
		time.Sleep(2 * time.Second)
	}
}
