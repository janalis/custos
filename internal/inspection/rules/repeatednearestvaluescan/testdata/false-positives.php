<?php
function replace_ties(array $values,array $queries){$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($value-$query);if($candidate<=$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}
