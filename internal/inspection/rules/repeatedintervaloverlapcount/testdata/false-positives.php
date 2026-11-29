<?php
function different_boundary(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}
function referenced_interval(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as &$value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}
$external=[];
$captured=function(array $values,array $queries)use(&$external){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;};
