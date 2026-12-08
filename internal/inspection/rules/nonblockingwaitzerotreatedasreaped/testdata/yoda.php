<?php
// The failure value may be written first.
function yodaStrict($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (<warning descr="Require a positive PID from nonblocking wait.">-1 !== $r</warning>) { echo pcntl_wexitstatus($status); } }
function yodaLoose($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (<warning descr="Require a positive PID from nonblocking wait.">-1 != $r</warning>) { echo pcntl_wexitstatus($status); } }
function yodaAtLeastZero($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (<warning descr="Require a positive PID from nonblocking wait.">0 <= $r</warning>) { echo pcntl_wexitstatus($status); } }
function aboveMinusOne($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (<warning descr="Require a positive PID from nonblocking wait.">$r > -1</warning>) { echo pcntl_wexitstatus($status); } }
function minusOneBelow($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (<warning descr="Require a positive PID from nonblocking wait.">-1 < $r</warning>) { echo pcntl_wexitstatus($status); } }
function yodaDirect($pid) { if (<warning descr="Require a positive PID from nonblocking wait.">-1 !== pcntl_waitpid($pid, $status, WNOHANG)</warning>) { echo pcntl_wexitstatus($status); } }

// Mirrored, but zero is handled first.
function yodaHandled($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (0 === $r) { return; } if (-1 !== $r) { echo pcntl_wexitstatus($status); } }
// Mirrored against zero, which already excludes the pending result.
function yodaZero($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (0 !== $r) { echo $status; } }
// At least one, written first: excludes the pending result.
function yodaAtLeastOne($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (1 <= $r) { echo $status; } }
// Strictly above zero, either way: excludes the pending result.
function aboveZero($pid) { $r = pcntl_waitpid($pid, $status, WNOHANG); if (0 < $r) { echo $status; } if ($r > 0) { echo $status; } }
// Mirrored, but the wait blocks.
function yodaBlocking($pid) { $r = pcntl_waitpid($pid, $status); if (-1 !== $r) { echo pcntl_wexitstatus($status); } }
