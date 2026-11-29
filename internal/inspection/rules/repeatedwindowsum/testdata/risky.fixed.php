<?php
function windows(array $values, int $width) {
if ($width <= 0) {unset($__custosWindowValue,$__custosWindowKey,$__custosWindowTotal,$__custosWindowCount,$__custosWindowValues,$__custosWindowSum,$__custosWindowResult,$__custosWindowIndex);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }
    return $result;
}
$__custosWindowCount = \count($values);
if ($width > $__custosWindowCount) {return array();}
$__custosWindowTotal = 0;
foreach ($values as $__custosWindowKey => $__custosWindowValue) {
if (!\is_int($__custosWindowValue) || $__custosWindowValue < 0 || \ReflectionReference::fromArrayElement($values, $__custosWindowKey) !== null || $__custosWindowValue > \PHP_INT_MAX - $__custosWindowTotal) {unset($__custosWindowValue,$__custosWindowKey,$__custosWindowTotal,$__custosWindowCount,$__custosWindowValues,$__custosWindowSum,$__custosWindowResult,$__custosWindowIndex);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }
    return $result;
}
$__custosWindowTotal += $__custosWindowValue;
}
$__custosWindowValues = \array_values($values);
$__custosWindowSum = 0;
for ($__custosWindowIndex = 0; $__custosWindowIndex < $width; $__custosWindowIndex++) {$__custosWindowSum += $__custosWindowValues[$__custosWindowIndex];}
$__custosWindowResult = array($__custosWindowSum);
for ($__custosWindowIndex = $width; $__custosWindowIndex < $__custosWindowCount; $__custosWindowIndex++) {
$__custosWindowSum -= $__custosWindowValues[$__custosWindowIndex - $width];
$__custosWindowSum += $__custosWindowValues[$__custosWindowIndex];
$__custosWindowResult[] = $__custosWindowSum;
}
return $__custosWindowResult;
}
