package main

import (
	"board"
	"time"
)

func main() {
	time.Sleep(time.Second)
	ds := board.DeepSleep()
	if ds == nil {
		println("deepsleep not supported on", board.Name)
		return
	}
	count := ds.ReadRetained(0)
	println("reset reason:", board.ResetReason().String(), "count:", count)
	ds.WriteRetained(0, count+1)

	if err := ds.WakeAfter(5 * time.Second); err != nil {
		println("WakeAfter error:", err.Error())
		return
	}
	_ = ds.Sleep()
}
