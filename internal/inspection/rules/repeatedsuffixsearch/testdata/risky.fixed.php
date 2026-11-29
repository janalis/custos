<?php
function suffixes(string $text, array $needles) {
foreach ($needles as $__custosSuffixKey => $__custosSuffixValue) {
if (!\is_string($__custosSuffixValue) || \ReflectionReference::fromArrayElement($needles, $__custosSuffixKey) !== null) {unset($__custosSuffixKey,$__custosSuffixValue,$__custosSuffixResult);
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
    }
    return $result;
}
}
unset($__custosSuffixKey, $__custosSuffixValue);
$__custosSuffixResult = array();
foreach ($needles as $__custosSuffixValue) {$__custosSuffixResult[] = \str_ends_with($text, $__custosSuffixValue);}
return $__custosSuffixResult;
}
