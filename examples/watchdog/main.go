package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(2 * time.Second)
	println("reset reason:", board.ResetReason().String())

	wdt := board.Watchdog()
	if wdt == nil {
		println("watchdog not supported on", board.Name)
		return
	}
	_ = wdt.Configure(1000)
	wdt.Start()

	start := time.Now()
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		wdt.Update()
		println("alive @", time.Since(start).String())
	}

	for {
		time.Sleep(100 * time.Millisecond)
		println("waiting for watchdog reset...")
	}
}
