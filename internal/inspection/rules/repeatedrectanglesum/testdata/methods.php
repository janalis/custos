<?php
class Finder {public function rectangle_sums(array $matrix,array $queries){$out=[];<warning descr="Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space.">foreach($queries as $query){$sum=0;for($row=$query[0];$row<=$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}$out[]=$sum;}</warning>return $out;}
}
$fn=static function(array $matrix,array $queries){$out=[];<warning descr="Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space.">foreach($queries as $query){$sum=0;for($row=$query[0];$row<=$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}$out[]=$sum;}</warning>return $out;}
;
