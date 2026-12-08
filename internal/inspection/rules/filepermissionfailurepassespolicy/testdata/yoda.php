<?php
// The zero may be written first.
function yodaStrict($path) { if (<warning descr="Reject permission lookup failure before checking bits.">0 === (fileperms($path) & 0002)</warning>) { return true; } return false; }
function yodaLoose($path) { $p = fileperms($path); if (<warning descr="Reject permission lookup failure before checking bits.">0 == ($p & 0222)</warning>) { return true; } return false; }
function maskFirst($path) { if (<warning descr="Reject permission lookup failure before checking bits.">0 === (0002 & fileperms($path))</warning>) { return true; } return false; }
function maskFirstPlain($path) { $p = fileperms($path); if (<warning descr="Reject permission lookup failure before checking bits.">(0222 & $p) === 0</warning>) { return true; } return false; }

// Mirrored, but the lookup result is checked first.
function yodaGuarded($path) { $p = fileperms($path); if (false === $p) { return false; } if (0 === ($p & 0222)) { return true; } return false; }
// Mirrored against a nonzero value.
function yodaNonzero($path) { if (2 === (fileperms($path) & 0002)) { return true; } return false; }
// A zero mask tests nothing, in either order.
function zeroMask($path) { if (0 === (0 & fileperms($path))) { return true; } return false; }
