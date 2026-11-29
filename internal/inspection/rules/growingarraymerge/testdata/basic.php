<?php
function collect(array $xs) { $out=[]; foreach($xs as $x) { $out=<warning descr="Append the element directly: O(n²) accumulator copying becomes expected O(n) time with O(1) auxiliary space.">array_merge($out,[$x])</warning>; } return $out; }
