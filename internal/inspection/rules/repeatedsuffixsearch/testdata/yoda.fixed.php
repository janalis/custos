<?php
function suffixesMirrored(string $text, array $needles) {
foreach ($needles as $__custosSuffixKey => $__custosSuffixValue) {
if (!\is_string($__custosSuffixValue) || \ReflectionReference::fromArrayElement($needles, $__custosSuffixKey) !== null) {unset($__custosSuffixKey,$__custosSuffixValue,$__custosSuffixResult);
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strlen($text) - strlen($needle) === strrpos($text, $needle);
    }
    return $result;
}
}
unset($__custosSuffixKey, $__custosSuffixValue);
$__custosSuffixResult = array();
foreach ($needles as $__custosSuffixValue) {$__custosSuffixResult[] = \str_ends_with($text, $__custosSuffixValue);}
return $__custosSuffixResult;
}
function suffixesLoose(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strlen($text) - strlen($needle) == strrpos($text, $needle);
    }
    return $result;
}
