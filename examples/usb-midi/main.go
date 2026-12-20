package main

import (
	"board"
	"time"

	"github.com/helvionics/soc/usb/adc/midi"
)

func main() {
	board.InitLED()
	board.InitUSB()
	m := midi.Port()

	for {
		board.ToggleLED()
		m.NoteOn(0, 0, midi.C4, 0x40)
		time.Sleep(250 * time.Millisecond)
		m.NoteOff(0, 0, midi.C4, 0x40)
		time.Sleep(750 * time.Millisecond)
	}
}
