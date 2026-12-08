<?php
function common_prefix(array $strings) {
if ($strings === array()) {unset($__custosCommonPrefixPosition,$__custosCommonPrefixKey,$__custosCommonPrefixValue,$__custosCommonPrefixPrefix,$__custosCommonPrefixLength,$__custosCommonPrefixLimit,$__custosCommonPrefixIndex);
    $prefix = $strings[0];
    foreach ($strings as $string) {
        while (0 !== strpos($string, $prefix)) {
            $prefix = substr($prefix, 0, -1);
        }
    }
    return $prefix;
}
$__custosCommonPrefixPosition = 0;
foreach ($strings as $__custosCommonPrefixKey => $__custosCommonPrefixValue) {
if ($__custosCommonPrefixKey !== $__custosCommonPrefixPosition || !\is_string($__custosCommonPrefixValue) || \ReflectionReference::fromArrayElement($strings, $__custosCommonPrefixKey) !== null) {unset($__custosCommonPrefixPosition,$__custosCommonPrefixKey,$__custosCommonPrefixValue,$__custosCommonPrefixPrefix,$__custosCommonPrefixLength,$__custosCommonPrefixLimit,$__custosCommonPrefixIndex);
    $prefix = $strings[0];
    foreach ($strings as $string) {
        while (0 !== strpos($string, $prefix)) {
            $prefix = substr($prefix, 0, -1);
        }
    }
    return $prefix;
}
$__custosCommonPrefixPosition++;
}
$__custosCommonPrefixPrefix = $strings[0];
$__custosCommonPrefixLength = \strlen($__custosCommonPrefixPrefix);
foreach ($strings as $__custosCommonPrefixValue) {
$__custosCommonPrefixLimit = \strlen($__custosCommonPrefixValue);
if ($__custosCommonPrefixLimit > $__custosCommonPrefixLength) {$__custosCommonPrefixLimit = $__custosCommonPrefixLength;}
$__custosCommonPrefixIndex = 0;
while ($__custosCommonPrefixIndex < $__custosCommonPrefixLimit && $__custosCommonPrefixPrefix[$__custosCommonPrefixIndex] === $__custosCommonPrefixValue[$__custosCommonPrefixIndex]) {$__custosCommonPrefixIndex++;}
if ($__custosCommonPrefixIndex < $__custosCommonPrefixLength) {$__custosCommonPrefixPrefix = \substr($__custosCommonPrefixPrefix, 0, $__custosCommonPrefixIndex);$__custosCommonPrefixLength = $__custosCommonPrefixIndex;}
if ($__custosCommonPrefixLength === 0) {return $__custosCommonPrefixPrefix;}
}
return $__custosCommonPrefixPrefix;
}
