<?php
function nearest_values(array $values,array $queries){
$__custosNearestCount = \count($values);
if ($__custosNearestCount < 2 || \count($queries) < $__custosNearestCount) {unset($__custosNearestCount,$__custosNearestBound,$__custosNearestRows,$__custosNearestOrdinal,$__custosNearestKey,$__custosNearestValue,$__custosNearestQuery,$__custosNearestA,$__custosNearestB,$__custosNearestSorted,$__custosNearestSize,$__custosNearestRow,$__custosNearestResult,$__custosNearestLow,$__custosNearestHigh,$__custosNearestMid,$__custosNearestBest,$__custosNearestLeft,$__custosNearestRight,$__custosNearestLeftDistance,$__custosNearestRightDistance);$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($query-$value);if($candidate<$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}
$__custosNearestBound = \intdiv(\PHP_INT_MAX, 4);
$__custosNearestRows = array();
$__custosNearestOrdinal = 0;
foreach ($values as $__custosNearestKey => $__custosNearestValue) {
if (!\is_int($__custosNearestValue) || $__custosNearestValue < -$__custosNearestBound || $__custosNearestValue > $__custosNearestBound || \ReflectionReference::fromArrayElement($values, $__custosNearestKey) !== null) {unset($__custosNearestCount,$__custosNearestBound,$__custosNearestRows,$__custosNearestOrdinal,$__custosNearestKey,$__custosNearestValue,$__custosNearestQuery,$__custosNearestA,$__custosNearestB,$__custosNearestSorted,$__custosNearestSize,$__custosNearestRow,$__custosNearestResult,$__custosNearestLow,$__custosNearestHigh,$__custosNearestMid,$__custosNearestBest,$__custosNearestLeft,$__custosNearestRight,$__custosNearestLeftDistance,$__custosNearestRightDistance);$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($query-$value);if($candidate<$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}
$__custosNearestRows[] = array($__custosNearestValue, $__custosNearestOrdinal);
$__custosNearestOrdinal++;
}
foreach ($queries as $__custosNearestKey => $__custosNearestQuery) {
if (!\is_int($__custosNearestQuery) || $__custosNearestQuery < -$__custosNearestBound || $__custosNearestQuery > $__custosNearestBound || \ReflectionReference::fromArrayElement($queries, $__custosNearestKey) !== null) {unset($__custosNearestCount,$__custosNearestBound,$__custosNearestRows,$__custosNearestOrdinal,$__custosNearestKey,$__custosNearestValue,$__custosNearestQuery,$__custosNearestA,$__custosNearestB,$__custosNearestSorted,$__custosNearestSize,$__custosNearestRow,$__custosNearestResult,$__custosNearestLow,$__custosNearestHigh,$__custosNearestMid,$__custosNearestBest,$__custosNearestLeft,$__custosNearestRight,$__custosNearestLeftDistance,$__custosNearestRightDistance);$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($query-$value);if($candidate<$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}
}
\usort($__custosNearestRows, static function (array $__custosNearestA, array $__custosNearestB) {return ($__custosNearestA[0] <=> $__custosNearestB[0]) ?: ($__custosNearestA[1] <=> $__custosNearestB[1]);});
$__custosNearestSorted = array();
$__custosNearestSize = 0;
foreach ($__custosNearestRows as $__custosNearestRow) {if ($__custosNearestSize === 0 || $__custosNearestRow[0] !== $__custosNearestSorted[$__custosNearestSize - 1][0]) {$__custosNearestSorted[] = $__custosNearestRow;$__custosNearestSize++;}}
unset($__custosNearestRows);
$__custosNearestResult = array();
foreach ($queries as $__custosNearestQuery) {
$__custosNearestLow = 0;$__custosNearestHigh = $__custosNearestSize;
while ($__custosNearestLow < $__custosNearestHigh) {$__custosNearestMid = $__custosNearestLow + \intdiv($__custosNearestHigh - $__custosNearestLow, 2);if ($__custosNearestSorted[$__custosNearestMid][0] < $__custosNearestQuery) {$__custosNearestLow = $__custosNearestMid + 1;} else {$__custosNearestHigh = $__custosNearestMid;}}
if ($__custosNearestLow === 0) {$__custosNearestBest = $__custosNearestSorted[0];} elseif ($__custosNearestLow === $__custosNearestSize) {$__custosNearestBest = $__custosNearestSorted[$__custosNearestSize - 1];} else {
$__custosNearestLeft = $__custosNearestSorted[$__custosNearestLow - 1];$__custosNearestRight = $__custosNearestSorted[$__custosNearestLow];
$__custosNearestLeftDistance = $__custosNearestQuery - $__custosNearestLeft[0];$__custosNearestRightDistance = $__custosNearestRight[0] - $__custosNearestQuery;
if ($__custosNearestLeftDistance < $__custosNearestRightDistance || ($__custosNearestLeftDistance === $__custosNearestRightDistance && $__custosNearestLeft[1] < $__custosNearestRight[1])) {$__custosNearestBest = $__custosNearestLeft;} else {$__custosNearestBest = $__custosNearestRight;}
}
$__custosNearestResult[] = $__custosNearestBest[0];
}
return $__custosNearestResult;
}
