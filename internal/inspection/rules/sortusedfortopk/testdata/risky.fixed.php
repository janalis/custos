<?php
function smallest_three(array $values) {
$__custosTopKCount = \count($values);
if ($__custosTopKCount <= 3) {unset($__custosTopKCount,$__custosTopKValue,$__custosTopKKey,$__custosTopKHeap,$__custosTopKSize,$__custosTopKHole,$__custosTopKParent,$__custosTopKTemp,$__custosTopKChild);
    sort($values);
    return array_slice($values, 0, 3);
}
foreach ($values as $__custosTopKKey => $__custosTopKValue) {
if (!\is_int($__custosTopKValue) || \ReflectionReference::fromArrayElement($values, $__custosTopKKey) !== null) {unset($__custosTopKCount,$__custosTopKValue,$__custosTopKKey,$__custosTopKHeap,$__custosTopKSize,$__custosTopKHole,$__custosTopKParent,$__custosTopKTemp,$__custosTopKChild);
    sort($values);
    return array_slice($values, 0, 3);
}
}
$__custosTopKHeap = array();
$__custosTopKSize = 0;
foreach ($values as $__custosTopKValue) {
if ($__custosTopKSize < 3) {
$__custosTopKHole = $__custosTopKSize;
$__custosTopKHeap[] = $__custosTopKValue;
$__custosTopKSize++;
while ($__custosTopKHole > 0) {
$__custosTopKParent = \intdiv($__custosTopKHole - 1, 2);
if ($__custosTopKHeap[$__custosTopKHole] > $__custosTopKHeap[$__custosTopKParent]) {
$__custosTopKTemp = $__custosTopKHeap[$__custosTopKHole];
$__custosTopKHeap[$__custosTopKHole] = $__custosTopKHeap[$__custosTopKParent];
$__custosTopKHeap[$__custosTopKParent] = $__custosTopKTemp;
$__custosTopKHole = $__custosTopKParent;
} else {break;}
}
} elseif ($__custosTopKValue < $__custosTopKHeap[0]) {
$__custosTopKHeap[0] = $__custosTopKValue;
$__custosTopKHole = 0;
while ($__custosTopKHole < \intdiv($__custosTopKSize, 2)) {
$__custosTopKChild = $__custosTopKHole * 2 + 1;
if ($__custosTopKChild + 1 < $__custosTopKSize && $__custosTopKHeap[$__custosTopKChild + 1] > $__custosTopKHeap[$__custosTopKChild]) {$__custosTopKChild++;}
if ($__custosTopKHeap[$__custosTopKHole] >= $__custosTopKHeap[$__custosTopKChild]) {break;}
$__custosTopKTemp = $__custosTopKHeap[$__custosTopKHole];
$__custosTopKHeap[$__custosTopKHole] = $__custosTopKHeap[$__custosTopKChild];
$__custosTopKHeap[$__custosTopKChild] = $__custosTopKTemp;
$__custosTopKHole = $__custosTopKChild;
}
}
}
\sort($__custosTopKHeap);
return $__custosTopKHeap;
}
