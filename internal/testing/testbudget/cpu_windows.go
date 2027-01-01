package testbudget

import (
	"syscall"
	"time"
)

// Step is how far below the true time a measurement with CPU may be.
const Step = 16 * time.Millisecond

// CPU returns the CPU time (kernel + user) the process has used so far (see
// cpu_unix.go). Windows counts it in
// steps (see Step).
func CPU() time.Duration {
	var created, exited, kernel, user syscall.Filetime
	process, _ := syscall.GetCurrentProcess()                               // cannot fail
	_ = syscall.GetProcessTimes(process, &created, &exited, &kernel, &user) // nor for it
	return ticks(kernel) + ticks(user)
}

// ticks converts a duration counted in 100 ns; Filetime.Nanoseconds reads
// a date.
func ticks(t syscall.Filetime) time.Duration {
	return time.Duration(int64(t.HighDateTime)<<32|int64(t.LowDateTime)) * 100
}
