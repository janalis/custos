<?php
function duplicates(array $xs) { <warning descr="Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.">foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($i!==$j && $x===$y) {return true;} } }</warning> $unused=0; return false; }
