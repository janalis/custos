<?php
function minimum_sum(array $values){$size=count($values);$total=0;<warning descr="Assign minimum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for($start=0;$start<$size;$start++){$minimum=PHP_INT_MAX;for($end=$start;$end<$size;$end++){$minimum=min($minimum,$values[$end]);$total+=$minimum;}}</warning>return $total;}
