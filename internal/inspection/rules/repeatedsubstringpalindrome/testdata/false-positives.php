<?php function palindromeRanges(string $text,array $queries){$result=[];foreach($queries as $query){$window=substr($text,$query[0],$query[1]);$result[]=$window==strrev($window);}return $result;}
