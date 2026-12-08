<?php function groupedMirrored(array $keys,array $rows) {
if (!\is_array($keys) || !\is_array($rows)) {unset($__custosGroupingBuckets,$__custosGroupingKey,$__custosGroupingRow,$__custosGroupingField,$__custosGroupingIndex,$__custosGroupingResult); $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($key===$row['kind']) { $groups[$key][]=$row; } } } return $groups; }
foreach ($keys as $__custosGroupingKey) {if (!\is_int($__custosGroupingKey) && !\is_string($__custosGroupingKey)) {unset($__custosGroupingBuckets,$__custosGroupingKey,$__custosGroupingRow,$__custosGroupingField,$__custosGroupingIndex,$__custosGroupingResult); $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($key===$row['kind']) { $groups[$key][]=$row; } } } return $groups; }}
$__custosGroupingBuckets = array();
foreach ($rows as $__custosGroupingRow) {
if (!\is_array($__custosGroupingRow) || !\array_key_exists('kind', $__custosGroupingRow) || (!\is_int($__custosGroupingRow['kind']) && !\is_string($__custosGroupingRow['kind']))) {unset($__custosGroupingBuckets,$__custosGroupingKey,$__custosGroupingRow,$__custosGroupingField,$__custosGroupingIndex,$__custosGroupingResult); $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($key===$row['kind']) { $groups[$key][]=$row; } } } return $groups; }
foreach ($__custosGroupingRow as $__custosGroupingField) {if (!\is_scalar($__custosGroupingField) && $__custosGroupingField !== null) {unset($__custosGroupingBuckets,$__custosGroupingKey,$__custosGroupingRow,$__custosGroupingField,$__custosGroupingIndex,$__custosGroupingResult); $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($key===$row['kind']) { $groups[$key][]=$row; } } } return $groups; }}
$__custosGroupingIndex = (\is_int($__custosGroupingRow['kind']) ? 'i:' : 's:') . $__custosGroupingRow['kind'];
$__custosGroupingBuckets[$__custosGroupingIndex][] = $__custosGroupingRow;
}
$__custosGroupingResult = array();
foreach ($keys as $__custosGroupingKey) {
$__custosGroupingIndex = (\is_int($__custosGroupingKey) ? 'i:' : 's:') . $__custosGroupingKey;
if (isset($__custosGroupingBuckets[$__custosGroupingIndex])) {foreach ($__custosGroupingBuckets[$__custosGroupingIndex] as $__custosGroupingRow) {$__custosGroupingResult[$__custosGroupingKey][] = $__custosGroupingRow;}}
}
return $__custosGroupingResult;
}
 function groupedLoose(array $keys,array $rows) { $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($key==$row['kind']) { $groups[$key][]=$row; } } } return $groups; }
 function groupedUnrelated(array $keys,array $rows) { $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if('a'===$row['kind']) { $groups[$key][]=$row; } } } return $groups; }
