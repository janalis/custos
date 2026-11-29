<?php
function range_ranks(array $values,array $queries){$out=[];<warning descr="Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach($queries as $query){$count=0;$slice=array_slice($values,$query[0],$query[1]);foreach($slice as$value){if($value<$query[2]){$count++;}}$out[]=$count;}</warning>return $out;}
