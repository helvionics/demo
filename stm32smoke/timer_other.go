//go:build !soc.stm32wlx

package main

import "board"

var timer = board.TIM1
