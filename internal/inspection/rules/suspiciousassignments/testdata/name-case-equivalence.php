<?php
class Stats { public static $n = 0; public static $v = 0; }
function tally() {
    <error descr="Check the right-hand side: it repeats the compound assignment's target, likely a merge mistake.">Stats::$n += stats::$n + 1</error>;
    Stats::$v = 1;
    <error descr="Remove the earlier assignment: STATS::$v is overwritten right after being assigned.">STATS::$v</error> = 2;
}
