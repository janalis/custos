<?php function countedMirrored(array $keys,array $rows) {
if (!\is_array($keys) || !\is_array($rows)) {unset($__custosCountingBuckets,$__custosCountingKey,$__custosCountingRow,$__custosCountingField,$__custosCountingIndex,$__custosCountingResult,$__custosCountingPosition,$__custosCountingFieldKey); $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($key===$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }
foreach ($keys as $__custosCountingPosition => $__custosCountingKey) {if ((!\is_int($__custosCountingKey) && !\is_string($__custosCountingKey)) || \ReflectionReference::fromArrayElement($keys, $__custosCountingPosition) !== null) {unset($__custosCountingBuckets,$__custosCountingKey,$__custosCountingRow,$__custosCountingField,$__custosCountingIndex,$__custosCountingResult,$__custosCountingPosition,$__custosCountingFieldKey); $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($key===$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }}
$__custosCountingBuckets = array();
foreach ($rows as $__custosCountingPosition => $__custosCountingRow) {
if (\ReflectionReference::fromArrayElement($rows, $__custosCountingPosition) !== null || !\is_array($__custosCountingRow) || !\array_key_exists('kind', $__custosCountingRow) || (!\is_int($__custosCountingRow['kind']) && !\is_string($__custosCountingRow['kind']))) {unset($__custosCountingBuckets,$__custosCountingKey,$__custosCountingRow,$__custosCountingField,$__custosCountingIndex,$__custosCountingResult,$__custosCountingPosition,$__custosCountingFieldKey); $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($key===$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }
foreach ($__custosCountingRow as $__custosCountingFieldKey => $__custosCountingField) {if ((!\is_scalar($__custosCountingField) && $__custosCountingField !== null) || \ReflectionReference::fromArrayElement($__custosCountingRow, $__custosCountingFieldKey) !== null) {unset($__custosCountingBuckets,$__custosCountingKey,$__custosCountingRow,$__custosCountingField,$__custosCountingIndex,$__custosCountingResult,$__custosCountingPosition,$__custosCountingFieldKey); $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($key===$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }}
$__custosCountingIndex = (\is_int($__custosCountingRow['kind']) ? 'i:' : 's:') . $__custosCountingRow['kind'];
$__custosCountingBuckets[$__custosCountingIndex] = isset($__custosCountingBuckets[$__custosCountingIndex]) ? $__custosCountingBuckets[$__custosCountingIndex] + 1 : 1;
}
$__custosCountingResult = array();
foreach ($keys as $__custosCountingKey) {
$__custosCountingIndex = (\is_int($__custosCountingKey) ? 'i:' : 's:') . $__custosCountingKey;
$__custosCountingResult[$__custosCountingKey] = isset($__custosCountingBuckets[$__custosCountingIndex]) ? $__custosCountingBuckets[$__custosCountingIndex] : 0;
}
return $__custosCountingResult;
}
 function countedLoose(array $keys,array $rows) { $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($key==$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }
 function countedUnrelated(array $keys,array $rows) { $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if('a'===$row['kind']) { $count++; } } $counts[$key]=$count; } return $counts; }
