<?php
// The zero may be written first.
function yodaStored($read, $write, $except) {
    $r = stream_select($read, $write, $except, 1);
    if (<warning descr="Handle selection failure before processing ready streams.">0 !== $r</warning>) { echo "ready"; }
}
function yodaDirect($read, $write, $except) {
    if (<warning descr="Handle selection failure before processing ready streams.">0 !== stream_select($read, $write, $except, 1)</warning>) { echo "ready"; }
}

// Mirrored, but failure is ruled out first.
function yodaGuarded($read, $write, $except) {
    $r = stream_select($read, $write, $except, 1);
    if (false === $r) { throw new RuntimeException('select failed'); }
    if (0 !== $r) { echo "ready"; }
}
function yodaGuardedByAnd($read, $write, $except) {
    $r = stream_select($read, $write, $except, 1);
    if (false !== $r && 0 !== $r) { echo "ready"; }
}
// Mirrored loose comparison: false equals zero, so it is excluded.
function yodaLoose($read, $write, $except) {
    $r = stream_select($read, $write, $except, 1);
    if (0 != $r) { echo "ready"; }
}
