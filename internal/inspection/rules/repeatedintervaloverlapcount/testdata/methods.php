<?php
class Counter {public function counts(array $values,array $queries){$result=[];<warning descr="Sort endpoints once for overlap counts: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}</warning>return $result;}
}
$fn=static function(array $values,array $queries){$result=[];<warning descr="Sort endpoints once for overlap counts: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}</warning>return $result;}
;
