TINYGO ?= ../tinygo/build/tinygo

.PHONY: smoketest smoketest-rp2 smoketest-esp32 smoketest-drivers smoketest-examples smoketest-overlay

smoketest:
	TINYGO=$(TINYGO) go test -v -timeout=15m .

smoketest-rp2:
	TINYGO=$(TINYGO) go test -v -timeout=10m -run TestSmokeBoardsRP2 .

smoketest-esp32:
	TINYGO=$(TINYGO) go test -v -timeout=10m -run TestSmokeBoardsESP32 .

smoketest-drivers:
	TINYGO=$(TINYGO) go test -v -timeout=10m -run TestSmokeDrivers .

smoketest-examples:
	TINYGO=$(TINYGO) go test -v -timeout=15m -run TestSmokeExamples .

smoketest-overlay:
	TINYGO=$(TINYGO) go test -v -timeout=5m -run TestSmokeOverlay .
