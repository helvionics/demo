# Helvionics Demos (`go.helvionics.tech/demo`)

Runnable TinyGo examples and board showcases built on [go.helvionics.tech/board](https://github.com/helvionics/board), [go.helvionics.tech/drivers](https://github.com/helvionics/drivers), and [go.helvionics.tech/soc](https://github.com/helvionics/soc).

## Layout

- `examples/` — Portable applications using only virtual `import "board"` and `go.helvionics.tech/soc/hal`:
  `bench-goro`, `blinky`, `deepsleep`, `echo`, `embed`, `flash`, `hid-keyboard`, `hid-mouse`, `hwrng`, `i2c-scan`, `memstats`, `psram`, `rand`, `reset`, `serial`, `time-offset`, `usb-midi`, `usb-storage`, `watchdog`.
- `boards/<vendor>/<board>/` — Hardware-specific demos matching `go.helvionics.tech/board/<vendor>/<board>`:
  - `boards/guition/esp32-s3-4848s040/dsi` — 480×480 PSRAM double-buffered ST7701S display demo.
  - `boards/waveshare/esp32p4-module-devkit/dsi` — 800×480 PSRAM double-buffered Official Raspberry Pi 7" MIPI DSI display demo.
  - `boards/waveshare/esp32p4-module-devkit/csi` — Live OV5647 MIPI CSI-2 + ISP → Raspberry Pi 7" MIPI DSI viewfinder demo.

## Building & Flashing

```bash
# Pimoroni Tiny 2350 (RP2350, multicore blinky)
tinygo flash -monitor -scheduler=cores \
  -target=pkg:go.helvionics.tech/board/pimoroni/tiny-2350 ./examples/blinky

# Pimoroni Tiny 2350 (USB CDC echo)
tinygo flash -monitor \
  -target=pkg:go.helvionics.tech/board/pimoroni/tiny-2350 ./examples/echo

# ESP32-S3-N16R8-DevKit (1 MB PSRAM test)
tinygo flash -monitor \
  -target=pkg:go.helvionics.tech/board/espressif/esp32s3-n16r8-devkit ./examples/psram

# Waveshare ESP32-P4-Module-DEV-KIT (live MIPI CSI-2 to DSI camera viewfinder)
tinygo flash -monitor \
  -target=pkg:go.helvionics.tech/board/waveshare/esp32p4-module-devkit \
  ./boards/waveshare/esp32p4-module-devkit/csi
```
