<?php
function minima(array $values, array $queries) {
$__custosRangeExtremumCount = \count($values);
if ($__custosRangeExtremumCount < 2 || \count($queries) < $__custosRangeExtremumCount || $__custosRangeExtremumCount > \intdiv(\PHP_INT_MAX, 2)) {unset($__custosRangeExtremumCount,$__custosRangeExtremumValue,$__custosRangeExtremumKey,$__custosRangeExtremumTree,$__custosRangeExtremumLeaf,$__custosRangeExtremumNode,$__custosRangeExtremumChild,$__custosRangeExtremumDepth,$__custosRangeExtremumQueryKey,$__custosRangeExtremumQuery,$__custosRangeExtremumOffset,$__custosRangeExtremumLength,$__custosRangeExtremumLeft,$__custosRangeExtremumRight,$__custosRangeExtremumBest,$__custosRangeExtremumIndex,$__custosRangeExtremumResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
foreach ($values as $__custosRangeExtremumKey => $__custosRangeExtremumValue) {
if (!\is_int($__custosRangeExtremumValue) || \ReflectionReference::fromArrayElement($values, $__custosRangeExtremumKey) !== null) {unset($__custosRangeExtremumCount,$__custosRangeExtremumValue,$__custosRangeExtremumKey,$__custosRangeExtremumTree,$__custosRangeExtremumLeaf,$__custosRangeExtremumNode,$__custosRangeExtremumChild,$__custosRangeExtremumDepth,$__custosRangeExtremumQueryKey,$__custosRangeExtremumQuery,$__custosRangeExtremumOffset,$__custosRangeExtremumLength,$__custosRangeExtremumLeft,$__custosRangeExtremumRight,$__custosRangeExtremumBest,$__custosRangeExtremumIndex,$__custosRangeExtremumResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
}
$__custosRangeExtremumTree = \array_fill(0, $__custosRangeExtremumCount * 2, 0);
$__custosRangeExtremumLeaf = $__custosRangeExtremumCount;
foreach ($values as $__custosRangeExtremumValue) {$__custosRangeExtremumTree[$__custosRangeExtremumLeaf] = $__custosRangeExtremumValue; $__custosRangeExtremumLeaf++;}
for ($__custosRangeExtremumNode = $__custosRangeExtremumCount - 1; $__custosRangeExtremumNode > 0; $__custosRangeExtremumNode--) {
$__custosRangeExtremumChild = $__custosRangeExtremumNode * 2;
$__custosRangeExtremumTree[$__custosRangeExtremumNode] = $__custosRangeExtremumTree[$__custosRangeExtremumChild] < $__custosRangeExtremumTree[$__custosRangeExtremumChild + 1] ? $__custosRangeExtremumTree[$__custosRangeExtremumChild] : $__custosRangeExtremumTree[$__custosRangeExtremumChild + 1];
}
$__custosRangeExtremumDepth = 0;
for ($__custosRangeExtremumNode = $__custosRangeExtremumCount * 2 - 1; $__custosRangeExtremumNode > 0; $__custosRangeExtremumNode = \intdiv($__custosRangeExtremumNode, 2)) {$__custosRangeExtremumDepth++;}
$__custosRangeExtremumResult = array();
foreach ($queries as $__custosRangeExtremumQueryKey => $__custosRangeExtremumQuery) {
if (!\is_array($__custosRangeExtremumQuery) || \count($__custosRangeExtremumQuery) !== 2 || !\array_key_exists(0, $__custosRangeExtremumQuery) || !\array_key_exists(1, $__custosRangeExtremumQuery) || !\is_int($__custosRangeExtremumQuery[0]) || !\is_int($__custosRangeExtremumQuery[1]) || $__custosRangeExtremumQuery[0] < 0 || $__custosRangeExtremumQuery[1] <= 0 || \ReflectionReference::fromArrayElement($queries, $__custosRangeExtremumQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosRangeExtremumQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosRangeExtremumQuery, 1) !== null) {unset($__custosRangeExtremumCount,$__custosRangeExtremumValue,$__custosRangeExtremumKey,$__custosRangeExtremumTree,$__custosRangeExtremumLeaf,$__custosRangeExtremumNode,$__custosRangeExtremumChild,$__custosRangeExtremumDepth,$__custosRangeExtremumQueryKey,$__custosRangeExtremumQuery,$__custosRangeExtremumOffset,$__custosRangeExtremumLength,$__custosRangeExtremumLeft,$__custosRangeExtremumRight,$__custosRangeExtremumBest,$__custosRangeExtremumIndex,$__custosRangeExtremumResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
$__custosRangeExtremumOffset = $__custosRangeExtremumQuery[0];
if ($__custosRangeExtremumOffset >= $__custosRangeExtremumCount) {unset($__custosRangeExtremumCount,$__custosRangeExtremumValue,$__custosRangeExtremumKey,$__custosRangeExtremumTree,$__custosRangeExtremumLeaf,$__custosRangeExtremumNode,$__custosRangeExtremumChild,$__custosRangeExtremumDepth,$__custosRangeExtremumQueryKey,$__custosRangeExtremumQuery,$__custosRangeExtremumOffset,$__custosRangeExtremumLength,$__custosRangeExtremumLeft,$__custosRangeExtremumRight,$__custosRangeExtremumBest,$__custosRangeExtremumIndex,$__custosRangeExtremumResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
$__custosRangeExtremumLength = $__custosRangeExtremumQuery[1];
if ($__custosRangeExtremumLength > $__custosRangeExtremumCount - $__custosRangeExtremumOffset) {$__custosRangeExtremumLength = $__custosRangeExtremumCount - $__custosRangeExtremumOffset;}
$__custosRangeExtremumLeft = $__custosRangeExtremumCount + $__custosRangeExtremumOffset;
$__custosRangeExtremumRight = $__custosRangeExtremumLeft + $__custosRangeExtremumLength;
$__custosRangeExtremumBest = $__custosRangeExtremumTree[$__custosRangeExtremumLeft];
if ($__custosRangeExtremumLength <= $__custosRangeExtremumDepth) {
for ($__custosRangeExtremumIndex = $__custosRangeExtremumLeft + 1; $__custosRangeExtremumIndex < $__custosRangeExtremumRight; $__custosRangeExtremumIndex++) {
if ($__custosRangeExtremumTree[$__custosRangeExtremumIndex] < $__custosRangeExtremumBest) {$__custosRangeExtremumBest = $__custosRangeExtremumTree[$__custosRangeExtremumIndex];}
}
} else {
while ($__custosRangeExtremumLeft < $__custosRangeExtremumRight) {
if ($__custosRangeExtremumLeft % 2 !== 0) {if ($__custosRangeExtremumTree[$__custosRangeExtremumLeft] < $__custosRangeExtremumBest) {$__custosRangeExtremumBest = $__custosRangeExtremumTree[$__custosRangeExtremumLeft];} $__custosRangeExtremumLeft++;}
if ($__custosRangeExtremumRight % 2 !== 0) {$__custosRangeExtremumRight--;if ($__custosRangeExtremumTree[$__custosRangeExtremumRight] < $__custosRangeExtremumBest) {$__custosRangeExtremumBest = $__custosRangeExtremumTree[$__custosRangeExtremumRight];}}
$__custosRangeExtremumLeft = \intdiv($__custosRangeExtremumLeft, 2);
$__custosRangeExtremumRight = \intdiv($__custosRangeExtremumRight, 2);
}
}
$__custosRangeExtremumResult[] = $__custosRangeExtremumBest;
}
return $__custosRangeExtremumResult;
}
