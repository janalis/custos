<?php
class Finder {public function range_selections(array $values,array $queries){$out=[];<warning descr="Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);sort($window);$out[]=$window[$query[2]];}</warning>return $out;}
}
$fn=static function(array $values,array $queries){$out=[];<warning descr="Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);sort($window);$out[]=$window[$query[2]];}</warning>return $out;}
;
