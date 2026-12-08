<?php
function bothMirrored(array $xs) {
if (!\is_array($xs)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!==$i && $y===$x) {return true;} } } return false; }
$__custosComplexitySeen = array();
foreach ($xs as $__custosComplexityValue) {
if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!==$i && $y===$x) {return true;} } } return false; }
$__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:') . $__custosComplexityValue;
if (isset($__custosComplexitySeen[$__custosComplexityKey])) { return true; }
$__custosComplexitySeen[$__custosComplexityKey] = true;
}
return false;
}
function keysMirrored(array $xs) {
if (!\is_array($xs)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!==$i && $x===$y) {return true;} } } return false; }
$__custosComplexitySeen = array();
foreach ($xs as $__custosComplexityValue) {
if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!==$i && $x===$y) {return true;} } } return false; }
$__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:') . $__custosComplexityValue;
if (isset($__custosComplexitySeen[$__custosComplexityKey])) { return true; }
$__custosComplexitySeen[$__custosComplexityKey] = true;
}
return false;
}
function valuesMirrored(array $xs) {
if (!\is_array($xs)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($i!==$j && $y===$x) {return true;} } } return false; }
$__custosComplexitySeen = array();
foreach ($xs as $__custosComplexityValue) {
if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($i!==$j && $y===$x) {return true;} } } return false; }
$__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:') . $__custosComplexityValue;
if (isset($__custosComplexitySeen[$__custosComplexityKey])) { return true; }
$__custosComplexitySeen[$__custosComplexityKey] = true;
}
return false;
}
function looseMirrored(array $xs) { foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!=$i && $y==$x) {return true;} } } return false; }
function sameKeyMirrored(array $xs) { foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($j!==$j && $y===$x) {return true;} } } return false; }
