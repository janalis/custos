<?php
function frequencies(string $text, array $needles) {
foreach ($needles as $__custosByteCountKey => $__custosByteCountValue) {
if (!\is_string($__custosByteCountValue) || \strlen($__custosByteCountValue) !== 1 || \ReflectionReference::fromArrayElement($needles, $__custosByteCountKey) !== null) {unset($__custosByteCountKey,$__custosByteCountValue,$__custosByteCountCounts,$__custosByteCountLength,$__custosByteCountIndex,$__custosByteCountByte,$__custosByteCountResult);
    $result = [];
    foreach ($needles as $needle) {
        $result[] = substr_count($text, $needle);
    }
    return $result;
}
}
unset($__custosByteCountKey, $__custosByteCountValue);
if ($needles === array()) {return array();}
$__custosByteCountCounts = array();
$__custosByteCountLength = \strlen($text);
for ($__custosByteCountIndex = 0; $__custosByteCountIndex < $__custosByteCountLength; ++$__custosByteCountIndex) {
$__custosByteCountByte = \ord($text[$__custosByteCountIndex]);
if (isset($__custosByteCountCounts[$__custosByteCountByte])) {++$__custosByteCountCounts[$__custosByteCountByte];} else {$__custosByteCountCounts[$__custosByteCountByte] = 1;}
}
$__custosByteCountResult = array();
foreach ($needles as $__custosByteCountValue) {
$__custosByteCountByte = \ord($__custosByteCountValue);
$__custosByteCountResult[] = isset($__custosByteCountCounts[$__custosByteCountByte]) ? $__custosByteCountCounts[$__custosByteCountByte] : 0;
}
return $__custosByteCountResult;
}
