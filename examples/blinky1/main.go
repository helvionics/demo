package main

import (
	"board"
	"time"
)

func main() {
	board.InitLED()
	for {
		board.SetLED(false)
		time.Sleep(time.Millisecond * 500)

		board.SetLED(true)
		time.Sleep(time.Millisecond * 500)
	}
}
