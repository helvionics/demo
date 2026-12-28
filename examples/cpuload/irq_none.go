//go:build !soc.esp32p4 && !soc.esp32s3

package main

// The interrupt check needs a software interrupt, which is specific to the chip.
const hasIRQ = false

func initIRQ()    {}
func triggerIRQ() {}
