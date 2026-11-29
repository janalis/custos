<?php
function range_medians(array $values,array $queries){$out=[];<warning descr="Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);rsort($window);$out[]=$window[intdiv(count($window),2)];}</warning>return $out;}
