package main

import (
	"time"

	"github.com/helvionics/soc/rp2"
)

func main() {
	time.Sleep(2 * time.Second)

	println("reset reason:", rp2.ResetReason().String())

	config := rp2.WatchdogConfig{
		TimeoutMillis: 1000,
	}

	println("configuring watchdog for max 1 second updates")
	_ = rp2.Watchdog.Configure(config)
	rp2.Watchdog.Start()

	start := time.Now()
	println("updating watchdog for 3 seconds")
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		rp2.Watchdog.Update()
		println("alive @", time.Since(start).String())
	}

	start = time.Now()
	println("entering tight loop")
	for {
		time.Sleep(100 * time.Millisecond)
		println("alive @", time.Since(start).String())
	}
}
