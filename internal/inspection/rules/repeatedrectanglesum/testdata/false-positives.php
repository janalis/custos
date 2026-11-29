<?php
function exclusive_rectangle(array $matrix,array $queries){$out=[];foreach($queries as $query){$sum=0;for($row=$query[0];$row<$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}$out[]=$sum;}return $out;}
function different_accumulation(array $matrix,array $queries){$out=[];foreach($queries as $query){$sum=0;for($row=$query[0];$row<=$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum-=$matrix[$row][$col];}}$out[]=$sum;}return $out;}
