<?php
function range_xors(array $values,array $queries){$out=[];<warning descr="Index range bitwise XOR: repeated slice scans can become O(n + q) time with O(n) auxiliary space.">foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$mask=0;foreach($slice as$value){$mask^=$value;}$out[]=$mask;}</warning>return $out;}
