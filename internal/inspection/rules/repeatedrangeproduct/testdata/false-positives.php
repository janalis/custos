<?php function ranges(array $values,array $queries){$out=[];foreach($queries as $query){$out[]=array_sum(array_slice($values,$query[0],$query[1]));}return $out;}
