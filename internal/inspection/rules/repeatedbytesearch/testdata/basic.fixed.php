<?php
function positions(string $text, array $needles) {
foreach ($needles as $__custosByteSearchKey => $__custosByteSearchValue) {
if (!\is_string($__custosByteSearchValue) || \strlen($__custosByteSearchValue) !== 1 || \ReflectionReference::fromArrayElement($needles, $__custosByteSearchKey) !== null) {unset($__custosByteSearchKey,$__custosByteSearchValue,$__custosByteSearchOffsets,$__custosByteSearchLength,$__custosByteSearchIndex,$__custosByteSearchByte,$__custosByteSearchResult);
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strpos($text, $needle);
    }
    return $result;
}
}
unset($__custosByteSearchKey, $__custosByteSearchValue);
if ($needles === array()) {return array();}
$__custosByteSearchOffsets = array();
$__custosByteSearchLength = \strlen($text);
for ($__custosByteSearchIndex = 0; $__custosByteSearchIndex < $__custosByteSearchLength; ++$__custosByteSearchIndex) {
$__custosByteSearchByte = \ord($text[$__custosByteSearchIndex]);
if (!isset($__custosByteSearchOffsets[$__custosByteSearchByte])) {$__custosByteSearchOffsets[$__custosByteSearchByte] = $__custosByteSearchIndex;}
}
$__custosByteSearchResult = array();
foreach ($needles as $__custosByteSearchValue) {
$__custosByteSearchByte = \ord($__custosByteSearchValue);
$__custosByteSearchResult[] = isset($__custosByteSearchOffsets[$__custosByteSearchByte]) ? $__custosByteSearchOffsets[$__custosByteSearchByte] : false;
}
return $__custosByteSearchResult;
}
