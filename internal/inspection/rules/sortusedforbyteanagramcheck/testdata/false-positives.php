<?php function anagrams(string $left,string $right){$a=str_split($left);$b=str_split($right);sort($a,SORT_NUMERIC);sort($b,SORT_STRING);return $a===$b;}
