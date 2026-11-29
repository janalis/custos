<?php
function selected(array $items,array $hay){return array_filter($items,static fn($item): bool => <warning descr="Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.">in_array($item,$hay,true)</warning>);}
