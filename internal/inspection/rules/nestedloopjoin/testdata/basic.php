<?php
function pairs(array $xs, array $ys) { $out=[]; <warning descr="Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.">foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['ref']) { $out[]=[$x,$y]; } } }</warning> $unused=0; return $out; }
