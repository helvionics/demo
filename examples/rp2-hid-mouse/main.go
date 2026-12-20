package main

import (
	"github.com/helvionics/soc/rp2"
	"github.com/helvionics/soc/usb/hid/mouse"
	"time"
)

func main() {
	button := rp2.GPIO15
	button.Configure(rp2.PinConfig{Mode: rp2.PinInputPullup})

	mouse := mouse.Port()

	for {
		if !button.Get() {
			for j := 0; j < 5; j++ {
				for i := 0; i < 100; i++ {
					mouse.Move(1, 0)
					time.Sleep(1 * time.Millisecond)
				}

				for i := 0; i < 100; i++ {
					mouse.Move(0, 1)
					time.Sleep(1 * time.Millisecond)
				}

				for i := 0; i < 100; i++ {
					mouse.Move(-1, -1)
					time.Sleep(1 * time.Millisecond)
				}
			}

			time.Sleep(100 * time.Millisecond)
		}
	}
}
