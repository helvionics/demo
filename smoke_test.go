package demo_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func tinygoBin(t *testing.T) string {
	t.Helper()
	if bin := os.Getenv("TINYGO"); bin != "" {
		return bin
	}
	local := filepath.Join("..", "tinygo", "build", "tinygo")
	if _, err := os.Stat(local); err == nil {
		abs, err := filepath.Abs(local)
		if err == nil {
			return abs
		}
		return local
	}
	bin, err := exec.LookPath("tinygo")
	if err != nil {
		t.Fatalf("tinygo binary not found (set TINYGO env var or build ../tinygo/build/tinygo): %v", err)
	}
	return bin
}

type buildCase struct {
	name      string
	target    string
	pkg       string
	ext       string
	scheduler string
	serial    string
	tags      string
	ldflags   string
}

func runBuildCases(t *testing.T, cases []buildCase) {
	t.Helper()
	bin := tinygoBin(t)
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := filepath.Join(t.TempDir(), "out."+tc.ext)
			args := []string{"build", "-o", out, "-target=" + tc.target}
			if tc.scheduler != "" {
				args = append(args, "-scheduler="+tc.scheduler)
			}
			if tc.serial != "" {
				args = append(args, "-serial="+tc.serial)
			}
			if tc.tags != "" {
				args = append(args, "-tags="+tc.tags)
			}
			if tc.ldflags != "" {
				args = append(args, "-ldflags="+tc.ldflags)
			}
			args = append(args, tc.pkg)

			cmd := exec.Command(bin, args...)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("tinygo %s failed: %v\n%s", strings.Join(args, " "), err, string(output))
			}
			info, err := os.Stat(out)
			if err != nil || info.Size() == 0 {
				t.Fatalf("expected non-empty output %s (err=%v)", out, err)
			}
		})
	}
}

func TestSmokeBoardsRP2(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	boards := []string{
		"pimoroni/tiny-2350",
		"pimoroni/pico-plus2",
		"seeed/xiao-rp2350",
		"seeed/xiao-rp2040",
		"raspberrypi/pico",
		"raspberrypi/pico2",
		"adafruit/feather-rp2040",
	}
	var cases []buildCase
	for _, b := range boards {
		cases = append(cases, buildCase{
			name:   b + "/tasks",
			target: base + b,
			pkg:    "./blinky",
			ext:    "uf2",
		})
	}
	// Scheduler matrix on RP2350 and RP2040.
	for _, b := range []string{"pimoroni/tiny-2350", "raspberrypi/pico"} {
		for _, sched := range []string{"none", "cores"} {
			cases = append(cases, buildCase{
				name:      b + "/" + sched,
				target:    base + b,
				pkg:       "./blinky",
				ext:       "uf2",
				scheduler: sched,
			})
		}
	}
	runBuildCases(t, cases)
}

func TestSmokeBoardsESP32(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	boards := []string{
		"espressif/esp32-generic",
		"espressif/esp32s3-generic",
		"espressif/esp32s3-n16r8-devkit",
		"espressif/esp32c3-generic",
		"espressif/esp32c5-devkitc-1",
		"espressif/esp32c6-generic",
		"espressif/esp32h2-devkitm-1",
		"espressif/esp32p4-nano",
		"seeed/xiao-esp32c3",
		"seeed/xiao-esp32c6",
		"seeed/xiao-esp32s3",
		"adafruit/feather-esp32s3-tft",
		"guition/esp32-s3-4848s040",
		"lilygo/t3-v1.6.1",
		"waveshare/esp32p4-module-devkit",
	}
	var cases []buildCase
	for _, b := range boards {
		cases = append(cases, buildCase{
			name:   b + "/tasks",
			target: base + b,
			pkg:    "./blinky",
			ext:    "bin",
		})
	}
	// Scheduler=none on representative RISC-V and Xtensa boards.
	for _, b := range []string{"espressif/esp32c3-generic", "espressif/esp32s3-generic", "waveshare/esp32p4-module-devkit"} {
		cases = append(cases, buildCase{
			name:      b + "/none",
			target:    base + b,
			pkg:       "./blinky",
			ext:       "bin",
			scheduler: "none",
		})
	}
	// Multicore scheduler=cores on dual-core ESP32 SoCs.
	for _, b := range []string{"espressif/esp32-generic", "espressif/esp32s3-generic", "espressif/esp32p4-nano", "waveshare/esp32p4-module-devkit"} {
		cases = append(cases, buildCase{
			name:      b + "/cores",
			target:    base + b,
			pkg:       "./blinky",
			ext:       "bin",
			scheduler: "cores",
		})
	}
	runBuildCases(t, cases)
}

func TestSmokeBoardsNRF52(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	boards := []string{
		"adafruit/feather-nrf52840",
		"seeed/xiao-nrf52840",
		"bbc/microbit-v2",
		"nordic/nrf52-dk",
	}
	var cases []buildCase
	for _, b := range boards {
		cases = append(cases, buildCase{
			name:   b + "/tasks",
			target: base + b,
			pkg:    "./blinky",
			ext:    "hex",
		})
	}
	cases = append(cases,
		buildCase{name: "feather-nrf52840/none", target: base + "adafruit/feather-nrf52840", pkg: "./blinky", ext: "hex", scheduler: "none"},
		buildCase{name: "feather-nrf52840/echo", target: base + "adafruit/feather-nrf52840", pkg: "./examples/echo", ext: "hex"},
		buildCase{name: "feather-nrf52840/flash", target: base + "adafruit/feather-nrf52840", pkg: "./examples/flash", ext: "hex"},
		buildCase{name: "feather-nrf52840/deepsleep", target: base + "adafruit/feather-nrf52840", pkg: "./examples/deepsleep", ext: "hex"},
		buildCase{name: "feather-nrf52840/watchdog", target: base + "adafruit/feather-nrf52840", pkg: "./examples/watchdog", ext: "hex"},
		buildCase{name: "feather-nrf52840/hwrng", target: base + "adafruit/feather-nrf52840", pkg: "./examples/hwrng", ext: "hex"},
		buildCase{name: "feather-nrf52840/usb-storage", target: base + "adafruit/feather-nrf52840", pkg: "./examples/usb-storage", ext: "hex"},
	)
	runBuildCases(t, cases)
}

func TestSmokeBoardsSTM32(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	boards := []string{
		"st/bluepill",
		"st/stm32f4disco",
		"st/nucleo-g0b1re",
		"st/nucleo-h753zi",
		"st/nucleo-l432kc",
		"st/nucleo-wl55jc",
	}
	var cases []buildCase
	for _, b := range boards {
		cases = append(cases, buildCase{
			name:   b + "/tasks",
			target: base + b,
			pkg:    "./blinky",
			ext:    "elf",
		})
	}
	cases = append(cases,
		buildCase{name: "bluepill/timer", target: base + "st/bluepill", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "stm32f4disco/timer", target: base + "st/stm32f4disco", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "nucleo-g0b1re/timer", target: base + "st/nucleo-g0b1re", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "nucleo-h753zi/timer", target: base + "st/nucleo-h753zi", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "nucleo-l432kc/timer", target: base + "st/nucleo-l432kc", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "nucleo-wl55jc/timer", target: base + "st/nucleo-wl55jc", pkg: "./stm32smoke", ext: "elf"},
		buildCase{name: "stm32f4disco/none", target: base + "st/stm32f4disco", pkg: "./blinky", ext: "elf", scheduler: "none"},
		buildCase{name: "stm32f4disco/echo-uart", target: base + "st/stm32f4disco", pkg: "./examples/echo", ext: "elf", serial: "uart"},
		buildCase{name: "stm32f4disco/echo-usb", target: base + "st/stm32f4disco", pkg: "./examples/echo", ext: "elf", serial: "usb"},
		buildCase{name: "stm32f4disco/flash", target: base + "st/stm32f4disco", pkg: "./examples/flash", ext: "elf"},
		buildCase{name: "stm32f4disco/hwrng", target: base + "st/stm32f4disco", pkg: "./examples/hwrng", ext: "elf"},
		buildCase{name: "stm32f4disco/usb-storage", target: base + "st/stm32f4disco", pkg: "./examples/usb-storage", ext: "elf", serial: "usb"},
		buildCase{name: "nucleo-h753zi/usb-storage", target: base + "st/nucleo-h753zi", pkg: "./examples/usb-storage", ext: "elf", serial: "usb"},
		buildCase{name: "nucleo-wl55jc/deepsleep", target: base + "st/nucleo-wl55jc", pkg: "./examples/deepsleep", ext: "elf"},
		buildCase{name: "nucleo-g0b1re/watchdog", target: base + "st/nucleo-g0b1re", pkg: "./examples/watchdog", ext: "elf"},
	)
	runBuildCases(t, cases)
}

func TestSmokeBoardsAVR(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	cases := []buildCase{
		{name: "arduino/uno/tasks", target: base + "arduino/uno", pkg: "./blinky", ext: "hex"},
		{name: "arduino/uno/none", target: base + "arduino/uno", pkg: "./blinky", ext: "hex", scheduler: "none"},
		{name: "arduino/uno/echo", target: base + "arduino/uno", pkg: "./examples/echo", ext: "hex"},
		{name: "arduino/uno/i2c-scan", target: base + "arduino/uno", pkg: "./examples/i2c-scan", ext: "hex"},
		{name: "arduino/uno/serial-none", target: base + "arduino/uno", pkg: "./examples/echo", ext: "hex", serial: "none"},
	}
	runBuildCases(t, cases)
}

func TestSmokeBoardsSAM(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	cases := []buildCase{
		{name: "adafruit/feather-m0/tasks", target: base + "adafruit/feather-m0", pkg: "./blinky", ext: "uf2"},
		{name: "adafruit/feather-m0/none", target: base + "adafruit/feather-m0", pkg: "./blinky", ext: "uf2", scheduler: "none"},
		{name: "adafruit/feather-m0/echo", target: base + "adafruit/feather-m0", pkg: "./examples/echo", ext: "uf2"},
		{name: "adafruit/feather-m0/watchdog", target: base + "adafruit/feather-m0", pkg: "./examples/watchdog", ext: "uf2"},
		{name: "adafruit/feather-m0/hid-keyboard", target: base + "adafruit/feather-m0", pkg: "./examples/hid-keyboard", ext: "uf2"},
		{name: "adafruit/feather-m4/tasks", target: base + "adafruit/feather-m4", pkg: "./blinky", ext: "uf2"},
		{name: "adafruit/feather-m4/none", target: base + "adafruit/feather-m4", pkg: "./blinky", ext: "uf2", scheduler: "none"},
		{name: "adafruit/feather-m4/echo", target: base + "adafruit/feather-m4", pkg: "./examples/echo", ext: "uf2"},
		{name: "adafruit/feather-m4/hwrng", target: base + "adafruit/feather-m4", pkg: "./examples/hwrng", ext: "uf2"},
		{name: "adafruit/feather-m4/usb-storage", target: base + "adafruit/feather-m4", pkg: "./examples/usb-storage", ext: "uf2"},
	}
	runBuildCases(t, cases)
}

func TestSmokeBoardsNXP(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	cases := []buildCase{
		{name: "pjrc/teensy40/tasks", target: base + "pjrc/teensy40", pkg: "./blinky", ext: "hex"},
		{name: "pjrc/teensy40/none", target: base + "pjrc/teensy40", pkg: "./blinky", ext: "hex", scheduler: "none"},
		{name: "pjrc/teensy40/echo", target: base + "pjrc/teensy40", pkg: "./examples/echo", ext: "hex"},
		{name: "pjrc/teensy40/i2c-scan", target: base + "pjrc/teensy40", pkg: "./examples/i2c-scan", ext: "hex"},
		{name: "pjrc/teensy40/usb-storage", target: base + "pjrc/teensy40", pkg: "./examples/usb-storage", ext: "hex"},
		{name: "pjrc/teensy41/tasks", target: base + "pjrc/teensy41", pkg: "./blinky", ext: "hex"},
	}
	runBuildCases(t, cases)
}

func TestSmokeBoardsBCM(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	boards := []string{
		"raspberrypi/pi-1b",
		"raspberrypi/pi-2b",
		"raspberrypi/pi-3b",
		"raspberrypi/pi-4b",
		"raspberrypi/pi-zero-w",
	}
	var cases []buildCase
	for _, b := range boards {
		cases = append(cases,
			buildCase{name: b + "/tasks", target: base + b, pkg: "./blinky", ext: "elf"},
			buildCase{name: b + "/echo", target: base + b, pkg: "./examples/echo", ext: "elf"},
		)
	}
	for _, b := range []string{"raspberrypi/pi-2b", "raspberrypi/pi-3b", "raspberrypi/pi-4b"} {
		cases = append(cases, buildCase{
			name:      b + "/cores",
			target:    base + b,
			pkg:       "./blinky",
			ext:       "elf",
			scheduler: "cores",
		})
	}
	cases = append(cases,
		buildCase{name: "raspberrypi/pi-3b/none", target: base + "raspberrypi/pi-3b", pkg: "./blinky", ext: "elf", scheduler: "none"},
		buildCase{name: "raspberrypi/pi-3b/serial-none", target: base + "raspberrypi/pi-3b", pkg: "./examples/echo", ext: "elf", serial: "none"},
	)
	runBuildCases(t, cases)
}

func TestSmokeDrivers(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	cases := []buildCase{
		{name: "rp2smoke/tiny-2350/tasks", target: base + "pimoroni/tiny-2350", pkg: "./rp2smoke", ext: "uf2", scheduler: "tasks"},
		{name: "rp2smoke/tiny-2350/none", target: base + "pimoroni/tiny-2350", pkg: "./rp2smoke", ext: "uf2", scheduler: "none"},
		{name: "rp2smoke/tiny-2350/cores", target: base + "pimoroni/tiny-2350", pkg: "./rp2smoke", ext: "uf2", scheduler: "cores"},
		{name: "rp2smoke/pico/tasks", target: base + "raspberrypi/pico", pkg: "./rp2smoke", ext: "uf2", scheduler: "tasks"},
		{name: "rp2smoke/pico/cores", target: base + "raspberrypi/pico", pkg: "./rp2smoke", ext: "uf2", scheduler: "cores"},
		{name: "esp32smoke/esp32c3", target: base + "espressif/esp32c3-generic", pkg: "./esp32smoke", ext: "bin"},
		{name: "esp32smoke/esp32c5", target: base + "espressif/esp32c5-devkitc-1", pkg: "./esp32smoke", ext: "bin"},
		{name: "esp32smoke/esp32c6", target: base + "espressif/esp32c6-generic", pkg: "./esp32smoke", ext: "bin"},
		{name: "esp32smoke/esp32p4", target: base + "waveshare/esp32p4-module-devkit", pkg: "./esp32smoke", ext: "bin"},
		{name: "esp32smoke/esp32p4/cores", target: base + "waveshare/esp32p4-module-devkit", pkg: "./esp32smoke", ext: "bin", scheduler: "cores"},
		{name: "esp32smoke/esp32/cores", target: base + "espressif/esp32-generic", pkg: "./esp32smoke", ext: "bin", scheduler: "cores"},
		{name: "esp32smoke/esp32s3/cores+usbotg", target: base + "espressif/esp32s3-generic", pkg: "./esp32smoke", ext: "bin", scheduler: "cores", tags: "usbotg"},
	}
	runBuildCases(t, cases)
}

func TestSmokeExamples(t *testing.T) {
	const (
		rp2350  = "pkg:go.helvionics.tech/board/pimoroni/tiny-2350"
		rp2350b = "pkg:go.helvionics.tech/board/pimoroni/pico-plus2"
		esp32c3 = "pkg:go.helvionics.tech/board/espressif/esp32c3-generic"
		esp32s3 = "pkg:go.helvionics.tech/board/espressif/esp32s3-generic"
		esp32p4 = "pkg:go.helvionics.tech/board/waveshare/esp32p4-module-devkit"
	)

	var cases []buildCase
	portable := []string{
		"empty", "serial", "memstats", "embed", "rand", "time-offset", "bench-goro", "blinky1", "echo",
		"flash", "deepsleep", "watchdog", "reset", "hwrng", "i2c-scan",
	}
	for _, ex := range portable {
		cases = append(cases,
			buildCase{name: ex + "/rp2350", target: rp2350, pkg: "./examples/" + ex, ext: "uf2"},
			buildCase{name: ex + "/esp32c3", target: esp32c3, pkg: "./examples/" + ex, ext: "bin"},
			buildCase{name: ex + "/esp32p4", target: esp32p4, pkg: "./examples/" + ex, ext: "bin"},
		)
	}

	cases = append(cases,
		buildCase{name: "psram/pico-plus2", target: rp2350b, pkg: "./examples/psram", ext: "uf2"},
		buildCase{name: "psram/esp32", target: "pkg:go.helvionics.tech/board/espressif/esp32-generic", pkg: "./examples/psram", ext: "bin", tags: "soc.psram", ldflags: "-extldflags=--defsym=__psram_size=4M"},
		buildCase{name: "psram/esp32s3-n16r8", target: "pkg:go.helvionics.tech/board/espressif/esp32s3-n16r8-devkit", pkg: "./examples/psram", ext: "bin"},
		buildCase{name: "psram/esp32p4-module-devkit", target: esp32p4, pkg: "./examples/psram", ext: "bin"},
		buildCase{name: "esp32s3-dsi/guition-4848s040", target: "pkg:go.helvionics.tech/board/guition/esp32-s3-4848s040", pkg: "./examples/esp32s3-dsi", ext: "bin"},
		buildCase{name: "esp32p4-dsi/waveshare-p4-devkit", target: esp32p4, pkg: "./examples/esp32p4-dsi", ext: "bin"},
	)

	for _, tc := range []struct{ name, target, schedulers string }{
		{"esp32", "pkg:go.helvionics.tech/board/espressif/esp32-generic", "tasks cores"},
		{"esp32c3", esp32c3, "tasks"},
		{"esp32p4", esp32p4, "tasks cores"},
		{"esp32s3", esp32s3, "tasks cores"},
	} {
		for _, scheduler := range strings.Fields(tc.schedulers) {
			cases = append(cases, buildCase{name: "cpuload/" + tc.name + "/" + scheduler, target: tc.target, pkg: "./examples/cpuload", ext: "bin", scheduler: scheduler, tags: "cpuload"})
		}
	}

	usbExamples := []string{"hid-keyboard", "hid-mouse", "usb-midi", "usb-storage"}
	for _, ex := range usbExamples {
		cases = append(cases,
			buildCase{name: ex + "/rp2350", target: rp2350, pkg: "./examples/" + ex, ext: "uf2"},
			buildCase{name: ex + "/esp32s3-usbotg", target: esp32s3, pkg: "./examples/" + ex, ext: "bin", tags: "usbotg"},
		)
	}

	runBuildCases(t, cases)
}

func TestSmokeSerialModes(t *testing.T) {
	const base = "pkg:go.helvionics.tech/board/"
	cases := []buildCase{
		{name: "rp2350/usb", target: base + "pimoroni/tiny-2350", pkg: "./examples/echo", ext: "uf2", serial: "usb"},
		{name: "rp2350/uart", target: base + "pimoroni/tiny-2350", pkg: "./examples/echo", ext: "uf2", serial: "uart"},
		{name: "rp2350/none", target: base + "pimoroni/tiny-2350", pkg: "./examples/echo", ext: "uf2", serial: "none"},
		{name: "esp32c3/usb", target: base + "espressif/esp32c3-generic", pkg: "./examples/echo", ext: "bin", serial: "usb"},
		{name: "esp32c3/uart", target: base + "espressif/esp32c3-generic", pkg: "./examples/echo", ext: "bin", serial: "uart"},
		{name: "esp32c3/none", target: base + "espressif/esp32c3-generic", pkg: "./examples/echo", ext: "bin", serial: "none"},
		{name: "esp32s3/usb", target: base + "espressif/esp32s3-generic", pkg: "./examples/echo", ext: "bin", serial: "usb"},
		{name: "esp32s3/usbotg", target: base + "espressif/esp32s3-generic", pkg: "./examples/echo", ext: "bin", serial: "usb", tags: "usbotg"},
		{name: "esp32s3/uart", target: base + "espressif/esp32s3-generic", pkg: "./examples/echo", ext: "bin", serial: "uart"},
		{name: "esp32s3/none", target: base + "espressif/esp32s3-generic", pkg: "./examples/echo", ext: "bin", serial: "none"},
		{name: "esp32p4/usb", target: base + "waveshare/esp32p4-module-devkit", pkg: "./examples/echo", ext: "bin", serial: "usb"},
		{name: "esp32p4/uart", target: base + "waveshare/esp32p4-module-devkit", pkg: "./examples/echo", ext: "bin", serial: "uart"},
		{name: "esp32p4/none", target: base + "waveshare/esp32p4-module-devkit", pkg: "./examples/echo", ext: "bin", serial: "none"},
	}
	runBuildCases(t, cases)
}

func TestSmokeOverlay(t *testing.T) {
	bin := tinygoBin(t)
	targets := []string{
		"pkg:go.helvionics.tech/board/pimoroni/tiny-2350",
		"pkg:go.helvionics.tech/board/espressif/esp32c3-generic",
		"pkg:go.helvionics.tech/board/waveshare/esp32p4-module-devkit",
	}
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			out, err := exec.Command(bin, "info", "-json", "-target="+target).CombinedOutput()
			if err != nil {
				t.Fatalf("tinygo info failed: %v\n%s", err, string(out))
			}
			var info struct {
				GOROOT    string   `json:"goroot"`
				Overlay   string   `json:"overlay"`
				GOOS      string   `json:"goos"`
				GOARCH    string   `json:"goarch"`
				BuildTags []string `json:"build_tags"`
			}
			if err := json.Unmarshal(out, &info); err != nil {
				t.Fatalf("failed to parse tinygo info json: %v", err)
			}
			if info.Overlay == "" {
				t.Fatal("expected non-empty overlay path from tinygo info")
			}
			cmd := exec.Command("go", "list",
				"-overlay="+info.Overlay,
				"-tags="+strings.Join(info.BuildTags, ","),
				"-f", "{{.ImportPath}}",
				"./blinky", "board",
			)
			cmd.Env = append(os.Environ(),
				"GOROOT="+info.GOROOT,
				"GOOS="+info.GOOS,
				"GOARCH="+info.GOARCH,
			)
			listOut, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("go list -overlay failed: %v\n%s", err, string(listOut))
			}
			if !strings.Contains(string(listOut), "board") {
				t.Fatalf("expected board package in go list output, got:\n%s", string(listOut))
			}
		})
	}
}
