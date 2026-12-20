package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	mem := board.PSRAM()
	if len(mem) == 0 {
		println("no PSRAM available on", board.Name)
		return
	}
	mem[0] = 0x5A
	println("PSRAM size:", len(mem), "readback:", mem[0])
}
