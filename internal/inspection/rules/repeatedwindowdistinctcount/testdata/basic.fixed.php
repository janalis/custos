<?php
function distinctWindows(array $items, int $width) {
if ($width < 1) {unset($__custosWindowDistinctKey,$__custosWindowDistinctValue,$__custosWindowDistinctLength,$__custosWindowDistinctValues,$__custosWindowDistinctFrequencies,$__custosWindowDistinctDistinct,$__custosWindowDistinctIndex,$__custosWindowDistinctOld,$__custosWindowDistinctResult);
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, $width)));
    }
    return $result;
}
$__custosWindowDistinctLength = \count($items);
if ($width > $__custosWindowDistinctLength) {return array();}
foreach ($items as $__custosWindowDistinctKey => $__custosWindowDistinctValue) {
if (!\is_int($__custosWindowDistinctValue) || \ReflectionReference::fromArrayElement($items, $__custosWindowDistinctKey) !== null) {unset($__custosWindowDistinctKey,$__custosWindowDistinctValue,$__custosWindowDistinctLength,$__custosWindowDistinctValues,$__custosWindowDistinctFrequencies,$__custosWindowDistinctDistinct,$__custosWindowDistinctIndex,$__custosWindowDistinctOld,$__custosWindowDistinctResult);
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, $width)));
    }
    return $result;
}
}
unset($__custosWindowDistinctKey, $__custosWindowDistinctValue);
$__custosWindowDistinctValues = \array_values($items);
$__custosWindowDistinctFrequencies = array();
$__custosWindowDistinctDistinct = 0;
for ($__custosWindowDistinctIndex = 0; $__custosWindowDistinctIndex < $width; ++$__custosWindowDistinctIndex) {
$__custosWindowDistinctValue = $__custosWindowDistinctValues[$__custosWindowDistinctIndex];
if (isset($__custosWindowDistinctFrequencies[$__custosWindowDistinctValue])) {++$__custosWindowDistinctFrequencies[$__custosWindowDistinctValue];} else {$__custosWindowDistinctFrequencies[$__custosWindowDistinctValue] = 1; ++$__custosWindowDistinctDistinct;}
}
$__custosWindowDistinctResult = array($__custosWindowDistinctDistinct);
for ($__custosWindowDistinctIndex = $width; $__custosWindowDistinctIndex < $__custosWindowDistinctLength; ++$__custosWindowDistinctIndex) {
$__custosWindowDistinctOld = $__custosWindowDistinctValues[$__custosWindowDistinctIndex - $width];
--$__custosWindowDistinctFrequencies[$__custosWindowDistinctOld];
if ($__custosWindowDistinctFrequencies[$__custosWindowDistinctOld] === 0) {unset($__custosWindowDistinctFrequencies[$__custosWindowDistinctOld]); --$__custosWindowDistinctDistinct;}
$__custosWindowDistinctValue = $__custosWindowDistinctValues[$__custosWindowDistinctIndex];
if (isset($__custosWindowDistinctFrequencies[$__custosWindowDistinctValue])) {++$__custosWindowDistinctFrequencies[$__custosWindowDistinctValue];} else {$__custosWindowDistinctFrequencies[$__custosWindowDistinctValue] = 1; ++$__custosWindowDistinctDistinct;}
$__custosWindowDistinctResult[] = $__custosWindowDistinctDistinct;
}
return $__custosWindowDistinctResult;
}
