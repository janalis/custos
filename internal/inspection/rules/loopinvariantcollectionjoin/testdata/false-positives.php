<?php function f(array $items){$a=['x'];foreach($items as$v){$a[]='y';implode(',',$a);}}
function integerJoin(array $items){$parts=[1,2];foreach($items as$item){implode(',', $parts);}}
function referencedJoin(array $items){$parts=['x'];$alias=&$parts;foreach($items as$item){implode(',', $parts);}}
function callbackJoin(array $items){$parts=['x'];foreach($items as$item){unknown($parts);implode(',', $parts);}}
function changingInlineJoin(string $part,array $items){foreach($items as$item){implode(',',[$part]);$part='changed';}}
