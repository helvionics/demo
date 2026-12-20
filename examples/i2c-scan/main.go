package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	bus, err := board.DefaultI2C()
	if err != nil {
		println("DefaultI2C error:", err.Error())
		return
	}

	var buf [1]byte
	for {
		println("scanning I2C on", board.Name)
		for addr := uint16(0x08); addr < 0x78; addr++ {
			if err := bus.Tx(addr, nil, buf[:]); err == nil {
				println("found device at:", addr)
			}
		}
		time.Sleep(2 * time.Second)
	}
}
