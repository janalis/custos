<?php function byteCounts(string $text,array $queries){$result=[];foreach($queries as $query){$result[]=substr_count(substr($text,$query[0],$query[1]),$query[1]);}return $result;}
