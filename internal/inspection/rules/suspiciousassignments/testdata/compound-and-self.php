<?php
function still_reported($c, $d) {
    if ($c) { $acc .= 'x'; $acc = 'y'; }
    <error descr="Check for a missing 'else': $acc is overwritten right after the 'if'.">$acc = 'z'</error>;
    $same = 1;
    <error descr="Remove the earlier assignment: $same is overwritten right after being assigned.">$same</error> = $d;
    return [$acc, $same];
}
