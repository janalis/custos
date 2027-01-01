// Package testbudget scales time limits in tests by the speed of the
// machine at test time, and measures compute-bound work in CPU time (CPU),
// so complexity-regression tests (whose broken behavior costs orders of
// magnitude more than the limit) do not fail spuriously on a loaded
// machine.
package testbudget

import (
	"math/rand/v2"
	"runtime"
	"sync"
	"testing"
	"time"
)

// reference is how long calibrate's workload takes on an idle development
// machine; budgets passed to Of are expressed for that speed.
const reference = 4 * time.Millisecond

// chaseReference is the same for calibrateMemory's workload.
const chaseReference = 6 * time.Millisecond

// Of returns d scaled by how much slower than the reference the machine is
// right now (never less than d itself), by raceFactor in a race-detector
// build, and by coverFactor in a coverage build. It calibrates on every call (about 30 ms), so call
// it right after the timed work: the load then is the load the work ran
// under, not that of a quieter moment earlier in the run.
// A wait that normally ends well within its limit uses After or Deadline,
// which calibrate only once the plain limit has passed.
//
// The machine's speed is the slower of two workloads: arithmetic, and
// reading memory out of cache. A machine can be fast at one and slow at
// the other, and the measured work, walking syntax trees, needs both.
func Of(d time.Duration) time.Duration {
	f := max(scale(calibrate(), reference), scale(calibrateMemory(), chaseReference))
	return time.Duration(float64(d) * f * raceFactor * coverFactor(testing.CoverMode()))
}

// Ratio is how many times longer large took than small, both measured with
// CPU. Small is taken to have cost the Step its measurement may lack.
func Ratio(large, small time.Duration) float64 {
	return float64(large) / float64(max(small+Step, 1))
}

// After is time.After(Of(d)) for a wait that normally ends well within
// d: it calibrates only once d has passed (most waits never pay for it),
// then waits out the rest of the scaled budget, measured under the load
// of that moment.
func After(d time.Duration) <-chan time.Time {
	ch := make(chan time.Time, 1)
	time.AfterFunc(d, func() {
		time.AfterFunc(Of(d)-d, func() { ch <- time.Now() })
	})
	return ch
}

// Deadline limits a polling loop to Of(d) from its creation, calibrating
// only once d has passed (see After). It is not safe for concurrent use.
type Deadline struct {
	start     time.Time
	d, scaled time.Duration
}

// NewDeadline starts a Deadline of d.
func NewDeadline(d time.Duration) *Deadline { return &Deadline{start: time.Now(), d: d} }

// Passed reports whether the limit is over.
func (l *Deadline) Passed() bool {
	elapsed := time.Since(l.start)
	if elapsed < l.d {
		return false
	}
	if l.scaled == 0 {
		l.scaled = Of(l.d)
	}
	return elapsed >= l.scaled
}

// coverFactor scales budgets when tests record coverage (mode is not
// empty): the counters of every instrumented package (make coverage
// instruments them all) about double the time of branchy code, which the
// uninstrumented calibration loop does not see.
func coverFactor(mode string) float64 {
	if mode != "" {
		return 3
	}
	return 1
}

// scale is the slowdown factor of measured against ref, at least 1.
func scale(measured, ref time.Duration) float64 {
	if f := float64(measured) / float64(ref); f > 1 {
		return f
	}
	return 1
}

// calibrate times a fixed CPU-bound workload (best of three runs).
func calibrate() time.Duration {
	best := time.Duration(1<<63 - 1)
	for r := 0; r < 3; r++ {
		start := time.Now()
		x := uint64(88172645463325252)
		for i := 0; i < 2_000_000; i++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
		}
		runtime.KeepAlive(x) // keep the loop from being optimized away
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best
}

// chain is one random cycle through 8 MB, more than most caches nearest
// the core hold: following it reads memory in an order no prefetcher
// predicts.
var chain = sync.OnceValue(func() []uint32 {
	next := make([]uint32, 1<<21)
	for i := range next {
		next[i] = uint32(i)
	}
	r := rand.New(rand.NewPCG(1, 2))
	for i := len(next) - 1; i > 0; i-- { // Sattolo's shuffle: a single cycle
		j := r.IntN(i)
		next[i], next[j] = next[j], next[i]
	}
	return next
})

// calibrateMemory times following chain for a fixed number of steps
// (best of three runs).
func calibrateMemory() time.Duration {
	next := chain()
	best := time.Duration(1<<63 - 1)
	for r := 0; r < 3; r++ {
		start := time.Now()
		p := uint32(0)
		for range 1 << 18 {
			p = next[p]
		}
		runtime.KeepAlive(p)
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best
}
