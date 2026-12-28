// This example runs known loads and checks that cpuload measures them. Build it
// with -tags=cpuload, and with -scheduler=tasks or -scheduler=cores. On boards
// with large default stacks, such as esp32p4-nano, add -stack-size=8KB.
package main

import (
	"runtime"
	"time"

	"go.helvionics.tech/soc/cpuload"
)

const (
	percent = 100 // Shares are in units of 0.01%.
	window  = 2 * time.Second
)

const (
	burnWorkload cpuload.Workload = iota + 1
	childWorkload
	irqWorkload
	gcWorkload
	channelWorkload
)

var (
	failed bool
	ring   [16][]byte
	round  int
)

func check(ok bool, what string) {
	if !ok {
		println("  FAIL:", what)
		failed = true
	}
}

func near(got, want int) bool {
	return got >= want-percent && got <= want+percent
}

func burn(d time.Duration) {
	for start := time.Now(); time.Since(start) < d; {
	}
}

// every calls f once per period, without drift. When the CPU is overloaded, other
// goroutines still get a turn.
func every(period time.Duration, f func()) {
	for next := time.Now(); ; {
		f()
		next = next.Add(period)
		if d := time.Until(next); d > 0 {
			time.Sleep(d)
		} else {
			runtime.Gosched()
		}
	}
}

// load is the difference of two snapshots.
type load cpuload.Snapshot

// share returns the part of the time of one core that is in d.
func (l *load) share(core int, d time.Duration) int {
	return int(d * 100 * percent / l[core].Total())
}

// user returns the share of a workload, summed over all cores.
func (l *load) user(w cpuload.Workload) (sum int) {
	for core := range l {
		sum += l.share(core, l[core].User[w])
	}
	return sum
}

func measure(name string) (l load) {
	var before, after cpuload.Snapshot
	start := time.Now()
	cpuload.Read(&before)
	time.Sleep(window)
	wall := time.Since(start)
	cpuload.Read(&after)

	println(name)
	for core := range l {
		t := after[core].Sub(before[core])
		l[core] = t
		print("  core ", core, ", 0.01%: idle ", l.share(core, t.Idle), " sched ", l.share(core, t.Sched),
			" spin ", l.share(core, t.Spin), " gc ", l.share(core, t.GC), " isr ", l.share(core, t.ISR), " user")
		for _, d := range t.User {
			print(" ", l.share(core, d))
		}
		println()
		diff := t.Total() - wall
		check(diff.Abs() <= wall/1000, "the sum of all times is not the wall time")
	}
	return l
}

func measureCost() {
	const n = 10_000
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	mallocs := stats.Mallocs

	start := time.Now()
	for range n {
		cpuload.SetWorkload(0)
	}
	println("SetWorkload:", time.Since(start).Nanoseconds()/n, "ns")

	var s cpuload.Snapshot
	start = time.Now()
	for range n {
		cpuload.Read(&s)
	}
	println("Read:", time.Since(start).Nanoseconds()/n, "ns")

	runtime.ReadMemStats(&stats)
	check(stats.Mallocs == mallocs, "cpuload allocates memory")
}

func checkMonotonic() {
	var a, b cpuload.Snapshot
	for range 20_000 {
		cpuload.Read(&a)
		cpuload.Read(&b)
		for core := range a {
			d := b[core].Sub(a[core])
			ok := d.Sched >= 0 && d.Idle >= 0 && d.Spin >= 0 && d.GC >= 0 && d.ISR >= 0
			for _, u := range d.User {
				ok = ok && u >= 0
			}
			if !ok {
				check(false, "a counter went backwards")
				return
			}
		}
	}
}

func main() {
	time.Sleep(2 * time.Second)
	if !cpuload.Enabled {
		println("Build with -tags=cpuload.")
		return
	}
	println("cpuload, cores:", cpuload.NumCores)
	measureCost()

	l := measure("quiet")
	for core := range l {
		check(l.share(core, l[core].Idle) >= 99*percent, "idle is below 99%")
		check(l.share(core, l[core].Spin) == 0, "spin is not 0")
	}

	go func() {
		cpuload.SetWorkload(burnWorkload)
		every(10*time.Millisecond, func() { burn(3 * time.Millisecond) })
	}()
	go func() {
		cpuload.SetWorkload(childWorkload)
		// The new goroutine inherits the workload.
		go every(10*time.Millisecond, func() { burn(time.Millisecond) })
	}()
	l = measure("goroutines, 30% and 10%")
	check(near(l.user(burnWorkload), 30*percent), "the first goroutine is not at 30%")
	check(near(l.user(childWorkload), 10*percent), "the second goroutine is not at 10%")

	if hasIRQ {
		initIRQ()
		go func() {
			cpuload.SetWorkload(irqWorkload)
			every(2*time.Millisecond, triggerIRQ)
		}()
		l = measure("interrupts on core 0, 10%")
		check(near(l.share(0, l[0].ISR), 10*percent), "interrupts are not at 10%")
	}

	noGC := l
	go func() {
		cpuload.SetWorkload(gcWorkload)
		every(time.Millisecond, func() {
			for range 10 {
				ring[round%len(ring)] = make([]byte, 2048)
				round++
			}
		})
	}()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	collections := stats.NumGC
	l = measure("garbage collection")
	runtime.ReadMemStats(&stats)
	println("  collections:", stats.NumGC-collections)
	for core := range l {
		check(l[core].GC > 0, "there is no garbage collection time")
		// Without a hook, the pause of the other core counts as an interrupt.
		check(near(l.share(core, l[core].ISR), noGC.share(core, noGC[core].ISR)), "garbage collection counts as interrupts")
	}

	ping, pong := make(chan int), make(chan int)
	go func() {
		cpuload.SetWorkload(channelWorkload)
		for v := range ping {
			pong <- v
		}
	}()
	go func() {
		cpuload.SetWorkload(channelWorkload)
		for {
			ping <- 1
			<-pong
		}
	}()
	l = measure("channels")
	for core := range l {
		check(cpuload.NumCores == 1 || l.share(core, l[core].Spin) >= percent/2, "spin is below 0.5%")
	}
	checkMonotonic()

	for {
		if failed {
			println("FAIL")
		} else {
			println("PASS")
		}
		time.Sleep(5 * time.Second)
	}
}
