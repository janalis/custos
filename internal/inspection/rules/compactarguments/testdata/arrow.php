<?php
function totals(array $rows, $tax) {
    $total = array_sum($rows);
    $make = fn($extra) => compact('total', 'tax', 'extra', <error descr="Define '$later' before calling compact(): it may be undefined there.">'later'</error>);
    $nested = fn() => fn() => compact('rows', <error descr="Define '$nope' before calling compact(): it may be undefined there.">'nope'</error>);
    $later = 1;
    return [$make, $nested];
}

$top = fn($a) => compact('a', 'b');
