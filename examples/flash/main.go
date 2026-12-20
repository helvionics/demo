package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	flash := board.Flash()
	if flash == nil {
		println("flash not supported on", board.Name)
		return
	}
	println("flash size:", flash.Size(), "erase block:", flash.EraseBlockSize(), "write block:", flash.WriteBlockSize())

	buf := make([]byte, flash.WriteBlockSize())
	if _, err := flash.ReadAt(buf, 0); err != nil {
		println("read error:", err.Error())
		return
	}
	println("first byte:", buf[0])
}
