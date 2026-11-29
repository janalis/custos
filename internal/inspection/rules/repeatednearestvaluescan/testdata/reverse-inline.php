<?php
function nearest_values(array $values,array $queries){$out=[];<warning descr="Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){if(abs($query-$value)<$distance){$distance=abs($query-$value);$best=$value;}}$out[]=$best;}</warning>return $out;}
