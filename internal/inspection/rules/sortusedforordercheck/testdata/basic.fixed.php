<?php
function ordered(array $items) {
$__custosOrderExpected = 0;
$__custosOrderHavePrevious = false;
$__custosOrderOrdered = true;
foreach ($items as $__custosOrderKey => $__custosOrderValue) {
if ($__custosOrderKey !== $__custosOrderExpected || !\is_int($__custosOrderValue) || \ReflectionReference::fromArrayElement($items, $__custosOrderKey) !== null) {unset($__custosOrderKey,$__custosOrderValue,$__custosOrderExpected,$__custosOrderPrevious,$__custosOrderHavePrevious,$__custosOrderOrdered);
    $copy = $items;
    sort($copy);
    return $copy === $items;
}
if ($__custosOrderHavePrevious && $__custosOrderValue < $__custosOrderPrevious) {$__custosOrderOrdered = false;}
$__custosOrderPrevious = $__custosOrderValue;
$__custosOrderHavePrevious = true;
++$__custosOrderExpected;
}
return $__custosOrderOrdered;
}
