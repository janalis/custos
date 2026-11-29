<?php
function different_rank(array $values,array $queries){$out=[];foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);sort($window);$out[]=$window[$query[1]];}return $out;}
