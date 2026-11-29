<?php $collect=function(array $xs){$trace=[];$out=[];foreach($xs as $x){if($x<0){continue;}$out[] = $x;$trace[]=$x;}return [$out,$trace];};
