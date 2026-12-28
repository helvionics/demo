# Helvionics Demos (`go.helvionics.tech/demo`)

Out-of-tree TinyGo applications, portable upstream examples, and smoke tests targeting [go.helvionics.tech/board](https://github.com/helvionics/board) and [go.helvionics.tech/soc](https://github.com/helvionics/soc).

## Contents

- `blinky/` — Minimal LED blinky using virtual `import "board"`.
- `rp2smoke/` — RP2 driver smoke test (GPIO, UART, SPI, I2C, PWM, ADC, Flash, RNG, Watchdog, DeepSleep, USB).
- `esp32smoke/` — ESP32 driver smoke test across ESP32/S3/C3/C5/C6.
- `stm32smoke/` — STM32 timer smoke test (board-owned `TIMx` with update and compare interrupts).
- `examples/` — 20 portable examples faithfully ported from `tinygo/src/examples/`:
  `bench-goro`, `blinky1`, `deepsleep`, `echo`, `embed`, `empty`, `flash`, `hid-keyboard`, `hid-mouse`, `hwrng`, `i2c-scan`, `memstats`, `psram`, `rand`, `reset`, `serial`, `time-offset`, `usb-midi`, `usb-storage`, `watchdog`.
- `smoke_test.go` / `Makefile` — 153-subtest cross-compilation and `tinygo info -overlay` verification suite.

## CPU Load

`examples/cpuload` runs known loads, and prints `PASS` if `go.helvionics.tech/soc/cpuload` measures them correctly. It needs `-tags=cpuload`, and `-stack-size=8KB` on boards with large default stacks, such as `esp32p4-nano`.

## Building & Flashing

```bash
# Pimoroni Tiny 2350 (RP2350, multicore)
tinygo flash -monitor -scheduler=cores \
  -target=pkg:go.helvionics.tech/board/pimoroni/tiny-2350 ./blinky

# Pimoroni Tiny 2350 (USB CDC echo)
tinygo flash -monitor \
  -target=pkg:go.helvionics.tech/board/pimoroni/tiny-2350 ./examples/echo

# ESP32-S3-N16R8-DevKit (1 MB PSRAM test)
tinygo flash -monitor \
  -target=pkg:go.helvionics.tech/board/espressif/esp32s3-n16r8-devkit ./examples/psram
```

## Smoke Tests

```bash
make smoketest
```

Override the compiler binary with `TINYGO=/path/to/tinygo make smoketest`.

> **Note:** When developing against local sibling checkouts of `board` and `soc`, keep the `replace` directives in `go.mod` (or a parent `go.work`).
