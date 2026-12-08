<?php
// The exit code may be written first, in an equality or an ordering comparison.
function yodaIdentical($child) { pcntl_waitpid($child, $status); if (<warning descr="Decode the child wait status.">3 === $status</warning>) { echo "exit three"; } }
function yodaNotEqual($child) { pcntl_waitpid($child, $status); if (<warning descr="Decode the child wait status.">1 != $status</warning>) { echo "not one"; } }
function yodaWait() { pcntl_wait($status); if (<warning descr="Decode the child wait status.">255 == ($status)</warning>) { echo "exit 255"; } }

// Mirrored against zero, which means a normal exit either way.
function yodaZero($child) { pcntl_waitpid($child, $status); if (0 === $status) { echo "ok"; } }
// Mirrored, but the status is decoded first.
function yodaDecoded($child) { pcntl_waitpid($child, $status); $status = pcntl_wexitstatus($status); if (3 === $status) { echo "exit three"; } }
function yodaOrdering($child) { pcntl_waitpid($child, $status); if (<warning descr="Decode the child wait status.">3 < $status</warning>) { echo "above three"; } }
// Tests of a nonzero status written with 1, in either order: they mean what
// a comparison with zero means.
function nonzero($child) { pcntl_waitpid($child, $status); if ($status >= 1) { echo "failed"; } if (1 <= $status) { echo "failed"; } if ($status < 1) { echo "ok"; } if (1 > $status) { echo "ok"; } }
// Other ordering comparisons with 1 misread the raw status.
function aboveOne($child) { pcntl_waitpid($child, $status); if (<warning descr="Decode the child wait status.">1 < $status</warning>) { echo "above one"; } if (<warning descr="Decode the child wait status.">1 >= $status</warning>) { echo "zero or one"; } }
