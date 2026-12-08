<?php function mode(array $values) {
foreach ($values as $__custosModeKey => $__custosModeValue) {if ((!\is_int($__custosModeValue) && !\is_string($__custosModeValue)) || \ReflectionReference::fromArrayElement($values, $__custosModeKey) !== null) {unset($__custosModeCounts,$__custosModeValue,$__custosModeKey,$__custosModeHash,$__custosModeMaximum,$__custosModeWinner); $maximum=0; $winner=null; foreach($values as $query) { $rank=0; foreach($values as $value) { if($query===$value) { $rank++; } } if($rank>$maximum){$maximum=$rank;$winner=$query;} } return $winner; }}
$__custosModeCounts = array();
foreach ($values as $__custosModeValue) {
$__custosModeHash = (\is_int($__custosModeValue) ? 'i:' : 's:') . $__custosModeValue;
$__custosModeCounts[$__custosModeHash] = isset($__custosModeCounts[$__custosModeHash]) ? $__custosModeCounts[$__custosModeHash] + 1 : 1;
}
$__custosModeMaximum = 0;
$__custosModeWinner = null;
foreach ($values as $__custosModeValue) {
$__custosModeHash = (\is_int($__custosModeValue) ? 'i:' : 's:') . $__custosModeValue;
if ($__custosModeCounts[$__custosModeHash] > $__custosModeMaximum) {$__custosModeMaximum = $__custosModeCounts[$__custosModeHash]; $__custosModeWinner = $__custosModeValue;}
}
return $__custosModeWinner;
}
function looseMode(array $values) { $maximum = 0; $winner = null; foreach ($values as $query) { $rank = 0; foreach ($values as $value) { if ($query == $value) { $rank++; } } if ($rank > $maximum) { $maximum = $rank; $winner = $query; } } return $winner; }
function sameMode(array $values) { $maximum = 0; $winner = null; foreach ($values as $query) { $rank = 0; foreach ($values as $value) { if ($query === $query) { $rank++; } } if ($rank > $maximum) { $maximum = $rank; $winner = $query; } } return $winner; }
