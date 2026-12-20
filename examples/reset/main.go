package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	println("board:", board.Name)
	println("reset reason:", board.ResetReason().String(), "raw:", board.ResetReasonRaw())
	time.Sleep(5 * time.Second)
	board.CPUReset()
}
