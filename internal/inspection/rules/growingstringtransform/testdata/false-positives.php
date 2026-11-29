<?php function reversedPrefixes(array $items){$text='';foreach($items as$item){if(is_string($item)&&$item!==''){$text.=$item;$text=strrev($text);}}}
