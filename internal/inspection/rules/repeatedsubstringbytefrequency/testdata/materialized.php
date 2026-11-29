<?php
function byte_counts(string $text,array $queries){$out=[];<warning descr="Index substring byte positions: repeated slicing and counting can become O(n+q log n) time with O(n) auxiliary space.">foreach($queries as $query){$slice=substr($text,$query[0],$query[1]);$out[]=substr_count($slice,$query[2]);}</warning>return $out;}
