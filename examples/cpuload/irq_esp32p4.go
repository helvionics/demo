//go:build soc.esp32p4

package main

import (
	"runtime/interrupt"
	"time"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	hasIRQ  = true
	irqLine = 14
)

func initIRQ() {
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_FROM_CPU_INTR2].Set(irqLine + esp.CLICExtIntrNumOffset)
	_ = interrupt.New(irqLine, handleIRQ).Enable()
}

func triggerIRQ() {
	esp.HP_SYS.CPU_INTR_FROM_CPU[2].Set(1)
}

func handleIRQ(interrupt.Interrupt) {
	esp.HP_SYS.CPU_INTR_FROM_CPU[2].Set(0)
	burn(200 * time.Microsecond)
}
