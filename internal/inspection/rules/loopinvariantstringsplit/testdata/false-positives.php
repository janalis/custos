<?php function parsedRows(array $items){$text='a,b';foreach($items as$item){$text.='x';$parts=explode(',',$text);echo count($parts);}}
