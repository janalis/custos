<?php function f(array $items){$a=['x'];foreach($items as$v){$a[]='y';array_filter($a);}}
function callbackFilter(array $items){$values=[0,'x'];foreach($items as$item){array_filter($values,'is_int');}}
function objectFilter(array $items){$values=[new stdClass];foreach($items as$item){array_filter($values);}}
function referencedFilter(array $items){$values=[0,'x'];$alias=&$values;foreach($items as$item){array_filter($values);}}
function changingInlineFilter(string $part,array $items){foreach($items as$item){array_filter([$part]);$part='changed';}}
