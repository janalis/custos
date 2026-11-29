<?php
function intervalSums(array $values, array $queries) {
$__custosIntervalSumLength = \count($values);
if ($__custosIntervalSumLength < 2 || \count($queries) < $__custosIntervalSumLength) {unset($__custosIntervalSumKey,$__custosIntervalSumValue,$__custosIntervalSumLength,$__custosIntervalSumTotal,$__custosIntervalSumSorted,$__custosIntervalSumPrefix,$__custosIntervalSumRunning,$__custosIntervalSumQuery,$__custosIntervalSumLow,$__custosIntervalSumHigh,$__custosIntervalSumLeft,$__custosIntervalSumRight,$__custosIntervalSumMid,$__custosIntervalSumLower,$__custosIntervalSumUpper,$__custosIntervalSumResult);
    $result = [];
    foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }
    return $result;
}
$__custosIntervalSumTotal = 0;
foreach ($values as $__custosIntervalSumKey => $__custosIntervalSumValue) {
if (!\is_int($__custosIntervalSumValue) || $__custosIntervalSumValue < 0 || \ReflectionReference::fromArrayElement($values, $__custosIntervalSumKey) !== null || $__custosIntervalSumValue > \PHP_INT_MAX - $__custosIntervalSumTotal) {unset($__custosIntervalSumKey,$__custosIntervalSumValue,$__custosIntervalSumLength,$__custosIntervalSumTotal,$__custosIntervalSumSorted,$__custosIntervalSumPrefix,$__custosIntervalSumRunning,$__custosIntervalSumQuery,$__custosIntervalSumLow,$__custosIntervalSumHigh,$__custosIntervalSumLeft,$__custosIntervalSumRight,$__custosIntervalSumMid,$__custosIntervalSumLower,$__custosIntervalSumUpper,$__custosIntervalSumResult);
    $result = [];
    foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }
    return $result;
}
$__custosIntervalSumTotal += $__custosIntervalSumValue;
}
unset($__custosIntervalSumKey, $__custosIntervalSumValue);
foreach ($queries as $__custosIntervalSumKey => $__custosIntervalSumQuery) {
if (\ReflectionReference::fromArrayElement($queries, $__custosIntervalSumKey) !== null || !\is_array($__custosIntervalSumQuery) || \count($__custosIntervalSumQuery) !== 2 || !\array_key_exists(0, $__custosIntervalSumQuery) || !\array_key_exists(1, $__custosIntervalSumQuery) || !\is_int($__custosIntervalSumQuery[0]) || !\is_int($__custosIntervalSumQuery[1]) || \ReflectionReference::fromArrayElement($__custosIntervalSumQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosIntervalSumQuery, 1) !== null) {unset($__custosIntervalSumKey,$__custosIntervalSumValue,$__custosIntervalSumLength,$__custosIntervalSumTotal,$__custosIntervalSumSorted,$__custosIntervalSumPrefix,$__custosIntervalSumRunning,$__custosIntervalSumQuery,$__custosIntervalSumLow,$__custosIntervalSumHigh,$__custosIntervalSumLeft,$__custosIntervalSumRight,$__custosIntervalSumMid,$__custosIntervalSumLower,$__custosIntervalSumUpper,$__custosIntervalSumResult);
    $result = [];
    foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }
    return $result;
}
}
unset($__custosIntervalSumKey, $__custosIntervalSumQuery);
$__custosIntervalSumSorted = \array_values($values);
\sort($__custosIntervalSumSorted, \SORT_REGULAR);
$__custosIntervalSumPrefix = array(0);
$__custosIntervalSumRunning = 0;
foreach ($__custosIntervalSumSorted as $__custosIntervalSumValue) {$__custosIntervalSumRunning += $__custosIntervalSumValue; $__custosIntervalSumPrefix[] = $__custosIntervalSumRunning;}
$__custosIntervalSumResult = array();
foreach ($queries as $__custosIntervalSumQuery) {
$__custosIntervalSumLow = $__custosIntervalSumQuery[0];
$__custosIntervalSumHigh = $__custosIntervalSumQuery[1];
if ($__custosIntervalSumLow > $__custosIntervalSumHigh) {$__custosIntervalSumResult[] = 0; continue;}
$__custosIntervalSumLeft = 0;
$__custosIntervalSumRight = $__custosIntervalSumLength;
while ($__custosIntervalSumLeft < $__custosIntervalSumRight) {
$__custosIntervalSumMid = $__custosIntervalSumLeft + \intdiv($__custosIntervalSumRight - $__custosIntervalSumLeft, 2);
if ($__custosIntervalSumSorted[$__custosIntervalSumMid] < $__custosIntervalSumLow) {$__custosIntervalSumLeft = $__custosIntervalSumMid + 1;} else {$__custosIntervalSumRight = $__custosIntervalSumMid;}
}
$__custosIntervalSumLower = $__custosIntervalSumLeft;
$__custosIntervalSumLeft = 0;
$__custosIntervalSumRight = $__custosIntervalSumLength;
while ($__custosIntervalSumLeft < $__custosIntervalSumRight) {
$__custosIntervalSumMid = $__custosIntervalSumLeft + \intdiv($__custosIntervalSumRight - $__custosIntervalSumLeft, 2);
if ($__custosIntervalSumSorted[$__custosIntervalSumMid] <= $__custosIntervalSumHigh) {$__custosIntervalSumLeft = $__custosIntervalSumMid + 1;} else {$__custosIntervalSumRight = $__custosIntervalSumMid;}
}
$__custosIntervalSumUpper = $__custosIntervalSumLeft;
$__custosIntervalSumResult[] = $__custosIntervalSumPrefix[$__custosIntervalSumUpper] - $__custosIntervalSumPrefix[$__custosIntervalSumLower];
}
return $__custosIntervalSumResult;
}
