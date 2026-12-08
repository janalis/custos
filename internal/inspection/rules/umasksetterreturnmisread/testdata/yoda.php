<?php
// The mask may be written first.
function yoda() { if (<warning descr="Read the new mask with a separate umask call.">0077 !== umask(0077)</warning>) { throw new RuntimeException(); } }
function yodaParenthesized() { if (<warning descr="Read the new mask with a separate umask call.">0022 !== (umask(0022))</warning>) { return false; } return true; }

// Mirrored, but the mask is read by a separate call.
function yodaSeparate() { umask(0077); if (0077 !== umask()) { throw new RuntimeException(); } }
// Mirrored against another mask.
function yodaOther() { if (0022 !== umask(0077)) { throw new RuntimeException(); } }
