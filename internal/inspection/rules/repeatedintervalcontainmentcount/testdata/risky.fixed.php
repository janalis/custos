<?php
function containment_counts(array $values,array $queries){
$__custosContainmentCount = \count($values);
$__custosContainmentQueryCount = \count($queries);
if ($__custosContainmentCount < 2 || $__custosContainmentQueryCount < $__custosContainmentCount || $__custosContainmentCount === \PHP_INT_MAX) {unset($__custosContainmentCount,$__custosContainmentQueryCount,$__custosContainmentBits,$__custosContainmentBound,$__custosContainmentKey,$__custosContainmentRow,$__custosContainmentRows,$__custosContainmentEnds,$__custosContainmentCompressed,$__custosContainmentRanks,$__custosContainmentCompare,$__custosContainmentQueries,$__custosContainmentQueryKey,$__custosContainmentQuery,$__custosContainmentOrdinal,$__custosContainmentLower,$__custosContainmentUpper,$__custosContainmentTree,$__custosContainmentAt,$__custosContainmentIndex,$__custosContainmentStep,$__custosContainmentSum,$__custosContainmentResult,$__custosContainmentEnd,$__custosContainmentItems,$__custosContainmentNeedle,$__custosContainmentLeft,$__custosContainmentRight,$__custosContainmentMiddle,$__custosContainmentA,$__custosContainmentB);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}
$__custosContainmentBits = 0;
$__custosContainmentBound = $__custosContainmentQueryCount;
while ($__custosContainmentBound > 0) {$__custosContainmentBits++;$__custosContainmentBound = \intdiv($__custosContainmentBound, 2);}
if ($__custosContainmentCount < $__custosContainmentBits) {unset($__custosContainmentCount,$__custosContainmentQueryCount,$__custosContainmentBits,$__custosContainmentBound,$__custosContainmentKey,$__custosContainmentRow,$__custosContainmentRows,$__custosContainmentEnds,$__custosContainmentCompressed,$__custosContainmentRanks,$__custosContainmentCompare,$__custosContainmentQueries,$__custosContainmentQueryKey,$__custosContainmentQuery,$__custosContainmentOrdinal,$__custosContainmentLower,$__custosContainmentUpper,$__custosContainmentTree,$__custosContainmentAt,$__custosContainmentIndex,$__custosContainmentStep,$__custosContainmentSum,$__custosContainmentResult,$__custosContainmentEnd,$__custosContainmentItems,$__custosContainmentNeedle,$__custosContainmentLeft,$__custosContainmentRight,$__custosContainmentMiddle,$__custosContainmentA,$__custosContainmentB);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}
$__custosContainmentRows = array();
$__custosContainmentEnds = array();
foreach ($values as $__custosContainmentKey => $__custosContainmentRow) {
if (!\is_array($__custosContainmentRow) || \count($__custosContainmentRow) !== 2 || !\array_key_exists(0, $__custosContainmentRow) || !\array_key_exists(1, $__custosContainmentRow) || !\is_int($__custosContainmentRow[0]) || !\is_int($__custosContainmentRow[1]) || $__custosContainmentRow[0] > $__custosContainmentRow[1] || \ReflectionReference::fromArrayElement($values, $__custosContainmentKey) !== null || \ReflectionReference::fromArrayElement($__custosContainmentRow, 0) !== null || \ReflectionReference::fromArrayElement($__custosContainmentRow, 1) !== null) {unset($__custosContainmentCount,$__custosContainmentQueryCount,$__custosContainmentBits,$__custosContainmentBound,$__custosContainmentKey,$__custosContainmentRow,$__custosContainmentRows,$__custosContainmentEnds,$__custosContainmentCompressed,$__custosContainmentRanks,$__custosContainmentCompare,$__custosContainmentQueries,$__custosContainmentQueryKey,$__custosContainmentQuery,$__custosContainmentOrdinal,$__custosContainmentLower,$__custosContainmentUpper,$__custosContainmentTree,$__custosContainmentAt,$__custosContainmentIndex,$__custosContainmentStep,$__custosContainmentSum,$__custosContainmentResult,$__custosContainmentEnd,$__custosContainmentItems,$__custosContainmentNeedle,$__custosContainmentLeft,$__custosContainmentRight,$__custosContainmentMiddle,$__custosContainmentA,$__custosContainmentB);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}
$__custosContainmentRows[] = array($__custosContainmentRow[0], $__custosContainmentRow[1]);
$__custosContainmentEnds[] = $__custosContainmentRow[1];
}
$__custosContainmentQueries = array();
$__custosContainmentOrdinal = 0;
foreach ($queries as $__custosContainmentQueryKey => $__custosContainmentQuery) {
if (!\is_array($__custosContainmentQuery) || \count($__custosContainmentQuery) !== 2 || !\array_key_exists(0, $__custosContainmentQuery) || !\array_key_exists(1, $__custosContainmentQuery) || !\is_int($__custosContainmentQuery[0]) || !\is_int($__custosContainmentQuery[1]) || $__custosContainmentQuery[0] > $__custosContainmentQuery[1] || \ReflectionReference::fromArrayElement($queries, $__custosContainmentQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosContainmentQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosContainmentQuery, 1) !== null) {unset($__custosContainmentCount,$__custosContainmentQueryCount,$__custosContainmentBits,$__custosContainmentBound,$__custosContainmentKey,$__custosContainmentRow,$__custosContainmentRows,$__custosContainmentEnds,$__custosContainmentCompressed,$__custosContainmentRanks,$__custosContainmentCompare,$__custosContainmentQueries,$__custosContainmentQueryKey,$__custosContainmentQuery,$__custosContainmentOrdinal,$__custosContainmentLower,$__custosContainmentUpper,$__custosContainmentTree,$__custosContainmentAt,$__custosContainmentIndex,$__custosContainmentStep,$__custosContainmentSum,$__custosContainmentResult,$__custosContainmentEnd,$__custosContainmentItems,$__custosContainmentNeedle,$__custosContainmentLeft,$__custosContainmentRight,$__custosContainmentMiddle,$__custosContainmentA,$__custosContainmentB);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}
$__custosContainmentQueries[] = array($__custosContainmentQuery[0], $__custosContainmentQuery[1], $__custosContainmentOrdinal);
$__custosContainmentOrdinal++;
}
\sort($__custosContainmentEnds);
$__custosContainmentCompressed = array();
$__custosContainmentRanks = 0;
foreach ($__custosContainmentEnds as $__custosContainmentEnd) {
if ($__custosContainmentRanks === 0 || $__custosContainmentEnd !== $__custosContainmentCompressed[$__custosContainmentRanks - 1]) {$__custosContainmentCompressed[] = $__custosContainmentEnd;$__custosContainmentRanks++;}
}
unset($__custosContainmentEnds);
$__custosContainmentCompare = static function (array $__custosContainmentA, array $__custosContainmentB) {return $__custosContainmentB[0] <=> $__custosContainmentA[0];};
\usort($__custosContainmentRows, $__custosContainmentCompare);
\usort($__custosContainmentQueries, $__custosContainmentCompare);
$__custosContainmentLower = static function (array $__custosContainmentItems, int $__custosContainmentNeedle) {
$__custosContainmentLeft = 0;
$__custosContainmentRight = \count($__custosContainmentItems);
while ($__custosContainmentLeft < $__custosContainmentRight) {
$__custosContainmentMiddle = $__custosContainmentLeft + \intdiv($__custosContainmentRight - $__custosContainmentLeft, 2);
if ($__custosContainmentItems[$__custosContainmentMiddle] < $__custosContainmentNeedle) {$__custosContainmentLeft = $__custosContainmentMiddle + 1;} else {$__custosContainmentRight = $__custosContainmentMiddle;}
}
return $__custosContainmentLeft;
};
$__custosContainmentUpper = static function (array $__custosContainmentItems, int $__custosContainmentNeedle) {
$__custosContainmentLeft = 0;
$__custosContainmentRight = \count($__custosContainmentItems);
while ($__custosContainmentLeft < $__custosContainmentRight) {
$__custosContainmentMiddle = $__custosContainmentLeft + \intdiv($__custosContainmentRight - $__custosContainmentLeft, 2);
if ($__custosContainmentItems[$__custosContainmentMiddle] <= $__custosContainmentNeedle) {$__custosContainmentLeft = $__custosContainmentMiddle + 1;} else {$__custosContainmentRight = $__custosContainmentMiddle;}
}
return $__custosContainmentLeft;
};
$__custosContainmentTree = \array_fill(0, $__custosContainmentRanks + 1, 0);
$__custosContainmentResult = \array_fill(0, $__custosContainmentQueryCount, 0);
$__custosContainmentAt = 0;
foreach ($__custosContainmentQueries as $__custosContainmentQuery) {
while ($__custosContainmentAt < $__custosContainmentCount && $__custosContainmentRows[$__custosContainmentAt][0] >= $__custosContainmentQuery[0]) {
$__custosContainmentIndex = $__custosContainmentLower($__custosContainmentCompressed, $__custosContainmentRows[$__custosContainmentAt][1]) + 1;
while ($__custosContainmentIndex <= $__custosContainmentRanks) {
$__custosContainmentTree[$__custosContainmentIndex]++;
$__custosContainmentStep = $__custosContainmentIndex & (-$__custosContainmentIndex);
if ($__custosContainmentStep > $__custosContainmentRanks - $__custosContainmentIndex) {break;}
$__custosContainmentIndex += $__custosContainmentStep;
}
$__custosContainmentAt++;
}
$__custosContainmentSum = 0;
$__custosContainmentIndex = $__custosContainmentUpper($__custosContainmentCompressed, $__custosContainmentQuery[1]);
while ($__custosContainmentIndex > 0) {$__custosContainmentSum += $__custosContainmentTree[$__custosContainmentIndex];$__custosContainmentIndex -= $__custosContainmentIndex & (-$__custosContainmentIndex);}
$__custosContainmentResult[$__custosContainmentQuery[2]] = $__custosContainmentSum;
}
return $__custosContainmentResult;
}
