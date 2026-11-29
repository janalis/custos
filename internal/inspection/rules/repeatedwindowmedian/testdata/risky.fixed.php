<?php
function middle_windows(array $values, int $width) {
if ($width <= 0) {unset($__custosWindowMedianCount,$__custosWindowMedianThreshold,$__custosWindowMedianProbe,$__custosWindowMedianKey,$__custosWindowMedianValue,$__custosWindowMedianValues,$__custosWindowMedianSorted,$__custosWindowMedianDistinct,$__custosWindowMedianLeft,$__custosWindowMedianRight,$__custosWindowMedianMiddle,$__custosWindowMedianRanks,$__custosWindowMedianSize,$__custosWindowMedianTree,$__custosWindowMedianBit,$__custosWindowMedianRequested,$__custosWindowMedianResult,$__custosWindowMedianPosition,$__custosWindowMedianIndex,$__custosWindowMedianStep,$__custosWindowMedianSeek,$__custosWindowMedianNeed,$__custosWindowMedianNext);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }
    return $result;
}
$__custosWindowMedianCount = \count($values);
if ($width > $__custosWindowMedianCount) {return array();}
$__custosWindowMedianThreshold = 0;
for ($__custosWindowMedianProbe = $__custosWindowMedianCount; $__custosWindowMedianProbe > 0; $__custosWindowMedianProbe = \intdiv($__custosWindowMedianProbe, 2)) {$__custosWindowMedianThreshold++;}
if ($__custosWindowMedianCount === \PHP_INT_MAX || $width < $__custosWindowMedianThreshold) {unset($__custosWindowMedianCount,$__custosWindowMedianThreshold,$__custosWindowMedianProbe,$__custosWindowMedianKey,$__custosWindowMedianValue,$__custosWindowMedianValues,$__custosWindowMedianSorted,$__custosWindowMedianDistinct,$__custosWindowMedianLeft,$__custosWindowMedianRight,$__custosWindowMedianMiddle,$__custosWindowMedianRanks,$__custosWindowMedianSize,$__custosWindowMedianTree,$__custosWindowMedianBit,$__custosWindowMedianRequested,$__custosWindowMedianResult,$__custosWindowMedianPosition,$__custosWindowMedianIndex,$__custosWindowMedianStep,$__custosWindowMedianSeek,$__custosWindowMedianNeed,$__custosWindowMedianNext);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }
    return $result;
}
foreach ($values as $__custosWindowMedianKey => $__custosWindowMedianValue) {
if (!\is_int($__custosWindowMedianValue) || \ReflectionReference::fromArrayElement($values, $__custosWindowMedianKey) !== null) {unset($__custosWindowMedianCount,$__custosWindowMedianThreshold,$__custosWindowMedianProbe,$__custosWindowMedianKey,$__custosWindowMedianValue,$__custosWindowMedianValues,$__custosWindowMedianSorted,$__custosWindowMedianDistinct,$__custosWindowMedianLeft,$__custosWindowMedianRight,$__custosWindowMedianMiddle,$__custosWindowMedianRanks,$__custosWindowMedianSize,$__custosWindowMedianTree,$__custosWindowMedianBit,$__custosWindowMedianRequested,$__custosWindowMedianResult,$__custosWindowMedianPosition,$__custosWindowMedianIndex,$__custosWindowMedianStep,$__custosWindowMedianSeek,$__custosWindowMedianNeed,$__custosWindowMedianNext);
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }
    return $result;
}
}
$__custosWindowMedianValues = \array_values($values);
$__custosWindowMedianSorted = $__custosWindowMedianValues;
\sort($__custosWindowMedianSorted);
$__custosWindowMedianDistinct = array();
foreach ($__custosWindowMedianSorted as $__custosWindowMedianValue) {
if ($__custosWindowMedianDistinct === array() || $__custosWindowMedianValue !== $__custosWindowMedianDistinct[\count($__custosWindowMedianDistinct) - 1]) {$__custosWindowMedianDistinct[] = $__custosWindowMedianValue;}
}
unset($__custosWindowMedianSorted);
$__custosWindowMedianSize = \count($__custosWindowMedianDistinct);
$__custosWindowMedianRanks = array();
foreach ($__custosWindowMedianValues as $__custosWindowMedianValue) {
$__custosWindowMedianLeft = 0;
$__custosWindowMedianRight = $__custosWindowMedianSize;
while ($__custosWindowMedianLeft < $__custosWindowMedianRight) {
$__custosWindowMedianMiddle = $__custosWindowMedianLeft + \intdiv($__custosWindowMedianRight - $__custosWindowMedianLeft, 2);
if ($__custosWindowMedianDistinct[$__custosWindowMedianMiddle] < $__custosWindowMedianValue) {$__custosWindowMedianLeft = $__custosWindowMedianMiddle + 1;} else {$__custosWindowMedianRight = $__custosWindowMedianMiddle;}
}
$__custosWindowMedianRanks[] = $__custosWindowMedianLeft + 1;
}
unset($__custosWindowMedianValues);
$__custosWindowMedianTree = \array_fill(0, $__custosWindowMedianSize + 1, 0);
$__custosWindowMedianBit = 1;
while ($__custosWindowMedianBit <= \intdiv($__custosWindowMedianSize, 2)) {$__custosWindowMedianBit *= 2;}
$__custosWindowMedianRequested = \intdiv($width, 2) + 1;
$__custosWindowMedianResult = array();
for ($__custosWindowMedianPosition = 0; $__custosWindowMedianPosition < $__custosWindowMedianCount; $__custosWindowMedianPosition++) {
$__custosWindowMedianIndex = $__custosWindowMedianRanks[$__custosWindowMedianPosition];
while ($__custosWindowMedianIndex <= $__custosWindowMedianSize) {
$__custosWindowMedianTree[$__custosWindowMedianIndex]++;
$__custosWindowMedianStep = $__custosWindowMedianIndex & (-$__custosWindowMedianIndex);
if ($__custosWindowMedianStep > $__custosWindowMedianSize - $__custosWindowMedianIndex) {break;}
$__custosWindowMedianIndex += $__custosWindowMedianStep;
}
if ($__custosWindowMedianPosition >= $width) {
$__custosWindowMedianIndex = $__custosWindowMedianRanks[$__custosWindowMedianPosition - $width];
while ($__custosWindowMedianIndex <= $__custosWindowMedianSize) {
$__custosWindowMedianTree[$__custosWindowMedianIndex]--;
$__custosWindowMedianStep = $__custosWindowMedianIndex & (-$__custosWindowMedianIndex);
if ($__custosWindowMedianStep > $__custosWindowMedianSize - $__custosWindowMedianIndex) {break;}
$__custosWindowMedianIndex += $__custosWindowMedianStep;
}
}
if ($__custosWindowMedianPosition >= $width - 1) {
$__custosWindowMedianSeek = 0;
$__custosWindowMedianNeed = $__custosWindowMedianRequested;
for ($__custosWindowMedianStep = $__custosWindowMedianBit; $__custosWindowMedianStep > 0; $__custosWindowMedianStep = \intdiv($__custosWindowMedianStep, 2)) {
if ($__custosWindowMedianStep <= $__custosWindowMedianSize - $__custosWindowMedianSeek) {
$__custosWindowMedianNext = $__custosWindowMedianSeek + $__custosWindowMedianStep;
if ($__custosWindowMedianTree[$__custosWindowMedianNext] < $__custosWindowMedianNeed) {$__custosWindowMedianNeed -= $__custosWindowMedianTree[$__custosWindowMedianNext];$__custosWindowMedianSeek = $__custosWindowMedianNext;}
}
}
$__custosWindowMedianResult[] = $__custosWindowMedianDistinct[$__custosWindowMedianSeek];
}
}
return $__custosWindowMedianResult;
}
