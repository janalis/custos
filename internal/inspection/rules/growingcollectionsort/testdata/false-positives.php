<?php function independentSorts($items){foreach($items as$item){$values=[$item];sort($values);}}
function fixedKeys($items){$values=[];foreach($items as$item){$values['fixed']=$item;sort($values);}}
