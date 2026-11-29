<?php function f(array $items){$s='x';foreach($items as$v){$s.='x';str_replace('x','y',$s);}}
function dynamicReplacement(array $items){$text='stable';foreach($items as$item){str_replace('a',$item,$text);}}
function emptySearch(array $items){$text='stable';foreach($items as$item){str_replace('','x',$text);}}
function unreachableReplacement(array $items){$text='stable';foreach($items as$item){if(false){str_replace('a','b',$text);}}}
function unreachableElseReplacement(array $items){$text='stable';foreach($items as$item){if(false){}elseif(true){}else{str_replace('a','b',$text);}}}
