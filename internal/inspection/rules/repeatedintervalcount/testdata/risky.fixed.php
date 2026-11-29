<?php
function interval_counts(array $values, array $queries) {
$__custosIntervalCount = \count($values);
if ($__custosIntervalCount < 2 || \count($queries) < $__custosIntervalCount) {unset($__custosIntervalCount,$__custosIntervalKey,$__custosIntervalValue,$__custosIntervalSorted,$__custosIntervalLower,$__custosIntervalUpper,$__custosIntervalQueryKey,$__custosIntervalQuery,$__custosIntervalResult);
    $result = [];
    foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }
    return $result;
}
foreach ($values as $__custosIntervalKey => $__custosIntervalValue) {
if (!\is_int($__custosIntervalValue) || \ReflectionReference::fromArrayElement($values, $__custosIntervalKey) !== null) {unset($__custosIntervalCount,$__custosIntervalKey,$__custosIntervalValue,$__custosIntervalSorted,$__custosIntervalLower,$__custosIntervalUpper,$__custosIntervalQueryKey,$__custosIntervalQuery,$__custosIntervalResult);
    $result = [];
    foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }
    return $result;
}
}
$__custosIntervalSorted = \array_values($values);
\sort($__custosIntervalSorted);
$__custosIntervalLower = static function (array $__custosIntervalItems, int $__custosIntervalNeedle) {
$__custosIntervalLeft = 0;
$__custosIntervalRight = \count($__custosIntervalItems);
while ($__custosIntervalLeft < $__custosIntervalRight) {
$__custosIntervalMiddle = $__custosIntervalLeft + \intdiv($__custosIntervalRight - $__custosIntervalLeft, 2);
if ($__custosIntervalItems[$__custosIntervalMiddle] < $__custosIntervalNeedle) {$__custosIntervalLeft = $__custosIntervalMiddle + 1;} else {$__custosIntervalRight = $__custosIntervalMiddle;}
}
return $__custosIntervalLeft;
};
$__custosIntervalUpper = static function (array $__custosIntervalItems, int $__custosIntervalNeedle) {
$__custosIntervalLeft = 0;
$__custosIntervalRight = \count($__custosIntervalItems);
while ($__custosIntervalLeft < $__custosIntervalRight) {
$__custosIntervalMiddle = $__custosIntervalLeft + \intdiv($__custosIntervalRight - $__custosIntervalLeft, 2);
if ($__custosIntervalItems[$__custosIntervalMiddle] <= $__custosIntervalNeedle) {$__custosIntervalLeft = $__custosIntervalMiddle + 1;} else {$__custosIntervalRight = $__custosIntervalMiddle;}
}
return $__custosIntervalLeft;
};
$__custosIntervalResult = array();
foreach ($queries as $__custosIntervalQueryKey => $__custosIntervalQuery) {
if (!\is_array($__custosIntervalQuery) || \count($__custosIntervalQuery) !== 2 || !\array_key_exists(0, $__custosIntervalQuery) || !\array_key_exists(1, $__custosIntervalQuery) || !\is_int($__custosIntervalQuery[0]) || !\is_int($__custosIntervalQuery[1]) || \ReflectionReference::fromArrayElement($queries, $__custosIntervalQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosIntervalQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosIntervalQuery, 1) !== null) {unset($__custosIntervalCount,$__custosIntervalKey,$__custosIntervalValue,$__custosIntervalSorted,$__custosIntervalLower,$__custosIntervalUpper,$__custosIntervalQueryKey,$__custosIntervalQuery,$__custosIntervalResult);
    $result = [];
    foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }
    return $result;
}
if ($__custosIntervalQuery[0] > $__custosIntervalQuery[1]) {$__custosIntervalResult[] = 0;continue;}
$__custosIntervalResult[] = $__custosIntervalUpper($__custosIntervalSorted, $__custosIntervalQuery[1]) - $__custosIntervalLower($__custosIntervalSorted, $__custosIntervalQuery[0]);
}
return $__custosIntervalResult;
}
