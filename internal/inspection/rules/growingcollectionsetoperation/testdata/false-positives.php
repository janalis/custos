<?php function f(array $items){$a=[];foreach($items as$v){$a[]='x';array_diff($a,$a);}}
function emptyDifference(array $items){$values=[];$empty=[];foreach($items as$item){$values[]='x';array_diff($values,$empty);}}
