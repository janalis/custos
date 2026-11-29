<?php function sameValues(array $left,array $right) {
foreach ($left as $__custosMultisetKey => $__custosMultisetValue) {if (!\is_int($__custosMultisetValue) || \ReflectionReference::fromArrayElement($left, $__custosMultisetKey) !== null) {unset($__custosMultisetCounts,$__custosMultisetKey,$__custosMultisetValue); rsort($left); rsort($right); return $left===$right; }}
foreach ($right as $__custosMultisetKey => $__custosMultisetValue) {if (!\is_int($__custosMultisetValue) || \ReflectionReference::fromArrayElement($right, $__custosMultisetKey) !== null) {unset($__custosMultisetCounts,$__custosMultisetKey,$__custosMultisetValue); rsort($left); rsort($right); return $left===$right; }}
if (\count($left) !== \count($right)) {return false;}
$__custosMultisetCounts = array();
foreach ($left as $__custosMultisetValue) {$__custosMultisetCounts[$__custosMultisetValue] = isset($__custosMultisetCounts[$__custosMultisetValue]) ? $__custosMultisetCounts[$__custosMultisetValue] + 1 : 1;}
foreach ($right as $__custosMultisetValue) {
if (!isset($__custosMultisetCounts[$__custosMultisetValue]) || $__custosMultisetCounts[$__custosMultisetValue] === 0) {return false;}
--$__custosMultisetCounts[$__custosMultisetValue];
}
return true;
}
