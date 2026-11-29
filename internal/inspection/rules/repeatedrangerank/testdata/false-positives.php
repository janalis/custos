<?php
function inclusive_rank(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as$value){if($value<=$query[2]){$count++;}}$out[]=$count;}return $out;}
function referenced_rank(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as&$value){if($value<$query[2]){$count++;}}$out[]=$count;}return $out;}
