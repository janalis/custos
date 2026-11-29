<?php
function overlaps(array $xs, array $ys) { foreach($xs as $x) { if(<warning descr="Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.">in_array($x,$ys,true)</warning>) {return true;} } $unused=0; return false; }
