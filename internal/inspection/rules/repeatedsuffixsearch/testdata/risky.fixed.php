<?php
function suffixes(string $text, array $needles) {
    $__custosResult = [];
    foreach ($needles as $__custosKey => $__custosValue) {
        if (!\is_string($__custosValue) || \ReflectionReference::fromArrayElement($needles, $__custosKey) !== null) {
            unset($__custosValue);
            $result = [];
            foreach ($needles as $needle) {
                $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
            }
            return $result;
        }
        $__custosResult[] = \str_ends_with($text, $__custosValue);
    }

    return $__custosResult;
}
