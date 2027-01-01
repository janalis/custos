//go:build !unix

package testbudget

import "time"

// clockFactor scales budgets where CPU is wall-clock time, which grows with
// whatever else runs, such as the tests of other packages. The regressions
// the limits guard against cost far more, and fail where CPU time is known.
const clockFactor = 4

// started anchors CPU where the process CPU time is not available.
var started = time.Now()

// CPU is the wall-clock time since the package was loaded where the
// process CPU time is not available.
func CPU() time.Duration { return time.Since(started) }
