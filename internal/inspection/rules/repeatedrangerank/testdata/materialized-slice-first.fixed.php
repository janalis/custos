<?php
function range_ranks(array $values,array $queries){
$__custosRangeRankCount = \count($values);
$__custosRangeRankQueryCount = \count($queries);
if ($__custosRangeRankCount < 2 || $__custosRangeRankQueryCount < $__custosRangeRankCount || $__custosRangeRankCount === \PHP_INT_MAX) {unset($__custosRangeRankCount,$__custosRangeRankQueryCount,$__custosRangeRankRows,$__custosRangeRankPosition,$__custosRangeRankKey,$__custosRangeRankValue,$__custosRangeRankQueries,$__custosRangeRankOrdinal,$__custosRangeRankQuery,$__custosRangeRankStart,$__custosRangeRankLength,$__custosRangeRankCompare,$__custosRangeRankA,$__custosRangeRankB,$__custosRangeRankTree,$__custosRangeRankResult,$__custosRangeRankPrefix,$__custosRangeRankItems,$__custosRangeRankIndex,$__custosRangeRankSum,$__custosRangeRankAt,$__custosRangeRankStep);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$count=0;foreach($slice as$value){if($value<$query[2]){$count++;}}$out[]=$count;}return $out;}
$__custosRangeRankRows = array();
$__custosRangeRankPosition = 0;
foreach ($values as $__custosRangeRankKey => $__custosRangeRankValue) {
if (!\is_int($__custosRangeRankValue) || \ReflectionReference::fromArrayElement($values, $__custosRangeRankKey) !== null) {unset($__custosRangeRankCount,$__custosRangeRankQueryCount,$__custosRangeRankRows,$__custosRangeRankPosition,$__custosRangeRankKey,$__custosRangeRankValue,$__custosRangeRankQueries,$__custosRangeRankOrdinal,$__custosRangeRankQuery,$__custosRangeRankStart,$__custosRangeRankLength,$__custosRangeRankCompare,$__custosRangeRankA,$__custosRangeRankB,$__custosRangeRankTree,$__custosRangeRankResult,$__custosRangeRankPrefix,$__custosRangeRankItems,$__custosRangeRankIndex,$__custosRangeRankSum,$__custosRangeRankAt,$__custosRangeRankStep);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$count=0;foreach($slice as$value){if($value<$query[2]){$count++;}}$out[]=$count;}return $out;}
$__custosRangeRankRows[] = array($__custosRangeRankValue, $__custosRangeRankPosition);$__custosRangeRankPosition++;
}
$__custosRangeRankQueries = array();$__custosRangeRankOrdinal = 0;
foreach ($queries as $__custosRangeRankKey => $__custosRangeRankQuery) {
if (!\is_array($__custosRangeRankQuery) || \count($__custosRangeRankQuery) !== 3 || !\array_key_exists(0, $__custosRangeRankQuery) || !\array_key_exists(1, $__custosRangeRankQuery) || !\array_key_exists(2, $__custosRangeRankQuery) || !\is_int($__custosRangeRankQuery[0]) || !\is_int($__custosRangeRankQuery[1]) || !\is_int($__custosRangeRankQuery[2]) || $__custosRangeRankQuery[0] < 0 || $__custosRangeRankQuery[1] < 0 || \ReflectionReference::fromArrayElement($queries, $__custosRangeRankKey) !== null || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 1) !== null || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 2) !== null) {unset($__custosRangeRankCount,$__custosRangeRankQueryCount,$__custosRangeRankRows,$__custosRangeRankPosition,$__custosRangeRankKey,$__custosRangeRankValue,$__custosRangeRankQueries,$__custosRangeRankOrdinal,$__custosRangeRankQuery,$__custosRangeRankStart,$__custosRangeRankLength,$__custosRangeRankCompare,$__custosRangeRankA,$__custosRangeRankB,$__custosRangeRankTree,$__custosRangeRankResult,$__custosRangeRankPrefix,$__custosRangeRankItems,$__custosRangeRankIndex,$__custosRangeRankSum,$__custosRangeRankAt,$__custosRangeRankStep);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$count=0;foreach($slice as$value){if($value<$query[2]){$count++;}}$out[]=$count;}return $out;}
$__custosRangeRankStart = $__custosRangeRankQuery[0];if ($__custosRangeRankStart > $__custosRangeRankCount) {$__custosRangeRankStart = $__custosRangeRankCount;}
$__custosRangeRankLength = $__custosRangeRankQuery[1];if ($__custosRangeRankLength > $__custosRangeRankCount - $__custosRangeRankStart) {$__custosRangeRankLength = $__custosRangeRankCount - $__custosRangeRankStart;}
$__custosRangeRankQueries[] = array($__custosRangeRankQuery[2], $__custosRangeRankStart, $__custosRangeRankStart + $__custosRangeRankLength, $__custosRangeRankOrdinal);$__custosRangeRankOrdinal++;
}
$__custosRangeRankCompare = static function (array $__custosRangeRankA, array $__custosRangeRankB) {return $__custosRangeRankA[0] <=> $__custosRangeRankB[0];};
\usort($__custosRangeRankRows, $__custosRangeRankCompare);\usort($__custosRangeRankQueries, $__custosRangeRankCompare);
$__custosRangeRankTree = \array_fill(0, $__custosRangeRankCount + 1, 0);
$__custosRangeRankResult = \array_fill(0, $__custosRangeRankQueryCount, 0);
$__custosRangeRankPrefix = static function (array $__custosRangeRankItems, int $__custosRangeRankIndex) {
$__custosRangeRankSum = 0;
while ($__custosRangeRankIndex > 0) {$__custosRangeRankSum += $__custosRangeRankItems[$__custosRangeRankIndex];$__custosRangeRankIndex -= $__custosRangeRankIndex & (-$__custosRangeRankIndex);}
return $__custosRangeRankSum;
};
$__custosRangeRankAt = 0;
foreach ($__custosRangeRankQueries as $__custosRangeRankQuery) {
while ($__custosRangeRankAt < $__custosRangeRankCount && $__custosRangeRankRows[$__custosRangeRankAt][0] < $__custosRangeRankQuery[0]) {
$__custosRangeRankIndex = $__custosRangeRankRows[$__custosRangeRankAt][1] + 1;
while ($__custosRangeRankIndex <= $__custosRangeRankCount) {$__custosRangeRankTree[$__custosRangeRankIndex]++;$__custosRangeRankStep = $__custosRangeRankIndex & (-$__custosRangeRankIndex);if ($__custosRangeRankStep > $__custosRangeRankCount - $__custosRangeRankIndex) {break;}$__custosRangeRankIndex += $__custosRangeRankStep;}
$__custosRangeRankAt++;
}
$__custosRangeRankResult[$__custosRangeRankQuery[3]] = $__custosRangeRankPrefix($__custosRangeRankTree, $__custosRangeRankQuery[2]) - $__custosRangeRankPrefix($__custosRangeRankTree, $__custosRangeRankQuery[1]);
}
return $__custosRangeRankResult;
}
