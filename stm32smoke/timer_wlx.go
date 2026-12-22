//go:build soc.stm32wlx

package main

import "board"

// TIM1 drives the runtime clock on this board.
var timer = board.TIM2
