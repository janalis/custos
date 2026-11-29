<?php
function inversions(array $values) {
$__custosInversionsCount = \count($values);
if ($__custosInversionsCount < 2 || $__custosInversionsCount === \PHP_INT_MAX) {unset($__custosInversionsCount,$__custosInversionsPosition,$__custosInversionsKey,$__custosInversionsValue,$__custosInversionsSorted,$__custosInversionsDistinct,$__custosInversionsSize,$__custosInversionsTree,$__custosInversionsProcessed,$__custosInversionsTotal,$__custosInversionsLeft,$__custosInversionsRight,$__custosInversionsMiddle,$__custosInversionsRank,$__custosInversionsPrefix,$__custosInversionsIndex,$__custosInversionsStep,$__custosInversionsLarger);
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] > $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
$__custosInversionsPosition = 0;
foreach ($values as $__custosInversionsKey => $__custosInversionsValue) {
if ($__custosInversionsKey !== $__custosInversionsPosition || !\is_int($__custosInversionsValue) || \ReflectionReference::fromArrayElement($values, $__custosInversionsKey) !== null) {unset($__custosInversionsCount,$__custosInversionsPosition,$__custosInversionsKey,$__custosInversionsValue,$__custosInversionsSorted,$__custosInversionsDistinct,$__custosInversionsSize,$__custosInversionsTree,$__custosInversionsProcessed,$__custosInversionsTotal,$__custosInversionsLeft,$__custosInversionsRight,$__custosInversionsMiddle,$__custosInversionsRank,$__custosInversionsPrefix,$__custosInversionsIndex,$__custosInversionsStep,$__custosInversionsLarger);
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] > $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
$__custosInversionsPosition++;
}
$__custosInversionsSorted = $values;
\sort($__custosInversionsSorted);
$__custosInversionsDistinct = array();
foreach ($__custosInversionsSorted as $__custosInversionsValue) {
if ($__custosInversionsDistinct === array() || $__custosInversionsValue !== $__custosInversionsDistinct[\count($__custosInversionsDistinct) - 1]) {$__custosInversionsDistinct[] = $__custosInversionsValue;}
}
unset($__custosInversionsSorted);
$__custosInversionsSize = \count($__custosInversionsDistinct);
$__custosInversionsTree = \array_fill(0, $__custosInversionsSize + 1, 0);
$__custosInversionsProcessed = 0;
$__custosInversionsTotal = 0;
foreach ($values as $__custosInversionsValue) {
$__custosInversionsLeft = 0;
$__custosInversionsRight = $__custosInversionsSize;
while ($__custosInversionsLeft < $__custosInversionsRight) {
$__custosInversionsMiddle = $__custosInversionsLeft + \intdiv($__custosInversionsRight - $__custosInversionsLeft, 2);
if ($__custosInversionsDistinct[$__custosInversionsMiddle] < $__custosInversionsValue) {$__custosInversionsLeft = $__custosInversionsMiddle + 1;} else {$__custosInversionsRight = $__custosInversionsMiddle;}
}
$__custosInversionsRank = $__custosInversionsLeft + 1;
$__custosInversionsPrefix = 0;
$__custosInversionsIndex = $__custosInversionsRank;
while ($__custosInversionsIndex > 0) {
$__custosInversionsPrefix += $__custosInversionsTree[$__custosInversionsIndex];
$__custosInversionsStep = $__custosInversionsIndex & (-$__custosInversionsIndex);
$__custosInversionsIndex -= $__custosInversionsStep;
}
$__custosInversionsLarger = $__custosInversionsProcessed - $__custosInversionsPrefix;
if ($__custosInversionsLarger > \PHP_INT_MAX - $__custosInversionsTotal) {unset($__custosInversionsCount,$__custosInversionsPosition,$__custosInversionsKey,$__custosInversionsValue,$__custosInversionsSorted,$__custosInversionsDistinct,$__custosInversionsSize,$__custosInversionsTree,$__custosInversionsProcessed,$__custosInversionsTotal,$__custosInversionsLeft,$__custosInversionsRight,$__custosInversionsMiddle,$__custosInversionsRank,$__custosInversionsPrefix,$__custosInversionsIndex,$__custosInversionsStep,$__custosInversionsLarger);
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] > $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
$__custosInversionsTotal += $__custosInversionsLarger;
$__custosInversionsIndex = $__custosInversionsRank;
while ($__custosInversionsIndex <= $__custosInversionsSize) {
$__custosInversionsTree[$__custosInversionsIndex]++;
$__custosInversionsStep = $__custosInversionsIndex & (-$__custosInversionsIndex);
if ($__custosInversionsStep > $__custosInversionsSize - $__custosInversionsIndex) {break;}
$__custosInversionsIndex += $__custosInversionsStep;
}
$__custosInversionsProcessed++;
}
return $__custosInversionsTotal;
}
