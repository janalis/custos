//go:build !unix && !windows

package testbudget

import "time"

// Step is how far below the true time a measurement with CPU may be: no
// more than a test notices here.
const Step = 0

// started anchors CPU where the process CPU time is not available.
var started = time.Now()

// CPU is the wall-clock time since the package was loaded where the
// process CPU time is not available.
func CPU() time.Duration { return time.Since(started) }
