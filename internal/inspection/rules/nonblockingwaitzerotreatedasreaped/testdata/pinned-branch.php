<?php
// A test of the result against a literal, in either order and whatever its
// branch does, leaves the result tracked for the checks after it.
function ternary($pid, $c) { $r = pcntl_waitpid($pid, $s, WNOHANG); if (1 === $r) { $m = $c ? 1 : 2; } if (<warning descr="Require a positive PID from nonblocking wait.">$r !== -1</warning>) { echo $s; } }
function plainTernary($pid, $c) { $r = pcntl_waitpid($pid, $s, WNOHANG); if ($r === 1) { $m = $c ? 1 : 2; } if (<warning descr="Require a positive PID from nonblocking wait.">$r !== -1</warning>) { echo $s; } }
function nested($pid) { $r = pcntl_waitpid($pid, $s, WNOHANG); if (1 === $r) { if (1 === $r) {} } if (<warning descr="Require a positive PID from nonblocking wait.">$r !== -1</warning>) { echo $s; } }
function looped($pid, $c) { $r = pcntl_waitpid($pid, $s, WNOHANG); while ($c()) { if (1 === $r) { echo 1; } } if (<warning descr="Require a positive PID from nonblocking wait.">$r !== -1</warning>) { echo $s; } }
// Rebound in the branch: no longer the wait result.
function rebound($pid) { $r = pcntl_waitpid($pid, $s, WNOHANG); if ($r === 1) { $r = f(); } if ($r !== -1) { echo $s; } }
// Tested again inside the branch: still the literal, never zero.
function repeated($pid) { $r = pcntl_waitpid($pid, $s, WNOHANG); if ($r === 1) { if ($r === 1) { echo 1; } if ($r !== -1) { echo $s; } } }
function repeatedElseif($pid, $c) { $r = pcntl_waitpid($pid, $s, WNOHANG); if (3 === $r) { if ($c) {} elseif ($r === 3) {} if ($r !== -1) { echo $s; } } }
