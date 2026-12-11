<?php
function suffixesMirrored(string $text, array $needles) {
    $__custosResult = [];
    foreach ($needles as $__custosKey => $__custosValue) {
        if (!\is_string($__custosValue) || \ReflectionReference::fromArrayElement($needles, $__custosKey) !== null) {
            unset($__custosValue);
            $result = [];
            foreach ($needles as $needle) {
                $result[] = strlen($text) - strlen($needle) === strrpos($text, $needle);
            }
            return $result;
        }
        $__custosResult[] = \str_ends_with($text, $__custosValue);
    }

    return $__custosResult;
}
function suffixesLoose(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strlen($text) - strlen($needle) == strrpos($text, $needle);
    }
    return $result;
}
