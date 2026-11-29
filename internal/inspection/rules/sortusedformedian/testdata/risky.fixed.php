<?php
function middle(array $values) {
$__custosMedianCount = \count($values);
if ($__custosMedianCount === 0) {unset($__custosMedianCount,$__custosMedianValue,$__custosMedianKey,$__custosMedianSelect);
    sort($values);
    return $values[intdiv(count($values), 2)];
}
foreach ($values as $__custosMedianKey => $__custosMedianValue) {
if (!\is_int($__custosMedianValue) || \ReflectionReference::fromArrayElement($values, $__custosMedianKey) !== null) {unset($__custosMedianCount,$__custosMedianValue,$__custosMedianKey,$__custosMedianSelect);
    sort($values);
    return $values[intdiv(count($values), 2)];
}
}
$__custosMedianSelect = static function ($__custosMedianSelf, array $__custosMedianItems, int $__custosMedianRank) {
while (true) {
$__custosMedianCount = \count($__custosMedianItems);
if ($__custosMedianCount <= 5) {\sort($__custosMedianItems);return $__custosMedianItems[$__custosMedianRank];}
$__custosMedianMedians = array();
$__custosMedianGroup = array();
foreach ($__custosMedianItems as $__custosMedianValue) {
$__custosMedianGroup[] = $__custosMedianValue;
if (\count($__custosMedianGroup) === 5) {\sort($__custosMedianGroup);$__custosMedianMedians[] = $__custosMedianGroup[2];$__custosMedianGroup = array();}
}
if ($__custosMedianGroup !== array()) {\sort($__custosMedianGroup);$__custosMedianMedians[] = $__custosMedianGroup[\intdiv(\count($__custosMedianGroup), 2)];}
$__custosMedianPivot = $__custosMedianSelf($__custosMedianSelf, $__custosMedianMedians, \intdiv(\count($__custosMedianMedians), 2));
unset($__custosMedianMedians, $__custosMedianGroup);
$__custosMedianLess = array();
$__custosMedianGreater = array();
$__custosMedianEqual = 0;
foreach ($__custosMedianItems as $__custosMedianValue) {
if ($__custosMedianValue < $__custosMedianPivot) {$__custosMedianLess[] = $__custosMedianValue;} elseif ($__custosMedianValue > $__custosMedianPivot) {$__custosMedianGreater[] = $__custosMedianValue;} else {$__custosMedianEqual++;}
}
$__custosMedianLessCount = \count($__custosMedianLess);
if ($__custosMedianRank < $__custosMedianLessCount) {$__custosMedianItems = $__custosMedianLess;unset($__custosMedianLess, $__custosMedianGreater);continue;}
if ($__custosMedianRank < $__custosMedianLessCount + $__custosMedianEqual) {unset($__custosMedianLess, $__custosMedianGreater);return $__custosMedianPivot;}
$__custosMedianRank -= $__custosMedianLessCount + $__custosMedianEqual;
$__custosMedianItems = $__custosMedianGreater;
unset($__custosMedianLess, $__custosMedianGreater);
}
};
return $__custosMedianSelect($__custosMedianSelect, \array_values($values), \intdiv($__custosMedianCount, 2));
}
