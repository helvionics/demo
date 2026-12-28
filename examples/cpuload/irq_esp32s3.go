//go:build soc.esp32s3

package main

import (
	"runtime/interrupt"
	"time"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	hasIRQ  = true
	irqLine = 18
)

func initIRQ() {
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_FROM_CPU_INTR2].Set(irqLine)
	_ = interrupt.New(irqLine, handleIRQ).Enable()
}

func triggerIRQ() {
	esp.SYSTEM.CPU_INTR_FROM_CPU[2].Set(1)
}

func handleIRQ(interrupt.Interrupt) {
	esp.SYSTEM.CPU_INTR_FROM_CPU[2].Set(0)
	burn(200 * time.Microsecond)
}
