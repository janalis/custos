<?php
function window_minima(array $values, int $width) {
if ($width <= 0) {unset($__custosWindowExtremumValue,$__custosWindowExtremumKey,$__custosWindowExtremumCount,$__custosWindowExtremumValues,$__custosWindowExtremumQueue,$__custosWindowExtremumHead,$__custosWindowExtremumTail,$__custosWindowExtremumResult,$__custosWindowExtremumIndex);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = min(array_slice($values, $i, $width));
    }
    return $result;
}
$__custosWindowExtremumCount = \count($values);
if ($width > $__custosWindowExtremumCount) {return array();}
foreach ($values as $__custosWindowExtremumKey => $__custosWindowExtremumValue) {
if (!\is_int($__custosWindowExtremumValue) || \ReflectionReference::fromArrayElement($values, $__custosWindowExtremumKey) !== null) {unset($__custosWindowExtremumValue,$__custosWindowExtremumKey,$__custosWindowExtremumCount,$__custosWindowExtremumValues,$__custosWindowExtremumQueue,$__custosWindowExtremumHead,$__custosWindowExtremumTail,$__custosWindowExtremumResult,$__custosWindowExtremumIndex);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = min(array_slice($values, $i, $width));
    }
    return $result;
}
}
$__custosWindowExtremumValues = \array_values($values);
$__custosWindowExtremumQueue = array();
$__custosWindowExtremumHead = 0;
$__custosWindowExtremumTail = 0;
$__custosWindowExtremumResult = array();
for ($__custosWindowExtremumIndex = 0; $__custosWindowExtremumIndex < $__custosWindowExtremumCount; $__custosWindowExtremumIndex++) {
while ($__custosWindowExtremumHead < $__custosWindowExtremumTail && $__custosWindowExtremumQueue[$__custosWindowExtremumHead] <= $__custosWindowExtremumIndex - $width) {
unset($__custosWindowExtremumQueue[$__custosWindowExtremumHead]);
$__custosWindowExtremumHead++;
}
while ($__custosWindowExtremumHead < $__custosWindowExtremumTail && $__custosWindowExtremumValues[$__custosWindowExtremumQueue[$__custosWindowExtremumTail - 1]] >= $__custosWindowExtremumValues[$__custosWindowExtremumIndex]) {
$__custosWindowExtremumTail--;
unset($__custosWindowExtremumQueue[$__custosWindowExtremumTail]);
}
$__custosWindowExtremumQueue[$__custosWindowExtremumTail] = $__custosWindowExtremumIndex;
$__custosWindowExtremumTail++;
if ($__custosWindowExtremumIndex >= $width - 1) {$__custosWindowExtremumResult[] = $__custosWindowExtremumValues[$__custosWindowExtremumQueue[$__custosWindowExtremumHead]];}
}
return $__custosWindowExtremumResult;
}
