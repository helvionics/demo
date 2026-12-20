package main

import (
	"board"
	"time"
)

func main() {
	console := board.Serial()
	_, _ = console.Write([]byte("echo ready on " + board.Name + "\r\n"))

	for {
		if console.Buffered() > 0 {
			if b, err := console.ReadByte(); err == nil {
				_ = console.WriteByte(b)
			}
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}
