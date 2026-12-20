package main

import (
	"time"

	"github.com/helvionics/soc/esp32"
	"github.com/helvionics/soc/esp32/watchdog"
)

func main() {
	time.Sleep(2 * time.Second)

	println("reset reason:", esp32.ResetReason().String())

	config := watchdog.Config{
		TimeoutMillis: 1000,
	}

	println("configuring watchdog for max 1 second updates")
	_ = watchdog.Configure(config)
	watchdog.Start()

	start := time.Now()
	println("updating watchdog for 3 seconds")
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		watchdog.Update()
		println("alive @", time.Since(start).String())
	}

	start = time.Now()
	println("entering tight loop")
	for {
		time.Sleep(100 * time.Millisecond)
		println("alive @", time.Since(start).String())
	}
}
