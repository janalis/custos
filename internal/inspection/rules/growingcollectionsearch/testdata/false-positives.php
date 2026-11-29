<?php function matchingPrefixes(array $items){$values=[];foreach($items as$item){if(is_int($item)||is_string($item)){$values[]=$item;echo in_array('wanted',$values,false);}}}
