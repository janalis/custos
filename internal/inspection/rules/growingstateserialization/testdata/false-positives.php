<?php function collect($items){foreach($items as $item){$state=[];$state['errors'][]=$item;echo serialize($state);}}
