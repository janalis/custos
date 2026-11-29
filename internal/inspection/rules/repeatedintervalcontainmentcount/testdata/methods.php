<?php
class Counter {public function counts(array $values,array $queries){$result=[];<warning descr="Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}</warning>return $result;}
}
$fn=static function(array $values,array $queries){$result=[];<warning descr="Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}</warning>return $result;}
;
