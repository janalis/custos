<?php
function ordered(array $xs, array $ys) { foreach($xs as $x) { <warning descr="Sort the unchanged array once: O(n*m*log(m)) repeated sorting can become O(n+m*log(m)); preserve the empty-loop behavior.">sort($ys)</warning>; } $unused=0; return $ys; }
