package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	for i := 0; i < 16; i++ {
		v, err := board.GetRNG()
		if err != nil {
			println("GetRNG error:", err.Error())
			return
		}
		println("rng:", v)
	}
}
