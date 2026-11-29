<?php
function histogram_area(array $heights){$size=count($heights);$best=0;<warning descr="Resolve histogram spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for($i=0;$i<$size;$i++){$minimum=PHP_INT_MAX;for($j=$i;$j<$size;$j++){$minimum=min($minimum,$heights[$j]);$area=$minimum*($j-$i+1);$best=max($best,$area);}}</warning>return $best;}
