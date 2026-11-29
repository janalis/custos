<?php function f(array $items){$values=[];foreach($items as$v){$values[]=$v;array_filter($values,'is_int');}}
