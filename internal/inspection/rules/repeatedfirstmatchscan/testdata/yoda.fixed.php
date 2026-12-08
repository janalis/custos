<?php
function firstRowsMirrored(array $keys, array $rows) {
if ($keys === array()) {return array();}
foreach ($keys as $__custosFirstMatchKey => $__custosFirstMatchValue) {
if ((!\is_int($__custosFirstMatchValue) && !\is_string($__custosFirstMatchValue)) || \ReflectionReference::fromArrayElement($keys, $__custosFirstMatchKey) !== null) {unset($__custosFirstMatchKey,$__custosFirstMatchValue,$__custosFirstMatchRow,$__custosFirstMatchFieldKey,$__custosFirstMatchFieldValue,$__custosFirstMatchTypedKey,$__custosFirstMatchFirst,$__custosFirstMatchResult);
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key === $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
}
unset($__custosFirstMatchKey, $__custosFirstMatchValue);
$__custosFirstMatchFirst = array();
foreach ($rows as $__custosFirstMatchKey => $__custosFirstMatchRow) {
if (\ReflectionReference::fromArrayElement($rows, $__custosFirstMatchKey) !== null || !\is_array($__custosFirstMatchRow) || !\array_key_exists('group', $__custosFirstMatchRow) || (!\is_int($__custosFirstMatchRow['group']) && !\is_string($__custosFirstMatchRow['group']))) {unset($__custosFirstMatchKey,$__custosFirstMatchValue,$__custosFirstMatchRow,$__custosFirstMatchFieldKey,$__custosFirstMatchFieldValue,$__custosFirstMatchTypedKey,$__custosFirstMatchFirst,$__custosFirstMatchResult);
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key === $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
foreach ($__custosFirstMatchRow as $__custosFirstMatchFieldKey => $__custosFirstMatchFieldValue) {
if ((!\is_scalar($__custosFirstMatchFieldValue) && $__custosFirstMatchFieldValue !== null) || \ReflectionReference::fromArrayElement($__custosFirstMatchRow, $__custosFirstMatchFieldKey) !== null) {unset($__custosFirstMatchKey,$__custosFirstMatchValue,$__custosFirstMatchRow,$__custosFirstMatchFieldKey,$__custosFirstMatchFieldValue,$__custosFirstMatchTypedKey,$__custosFirstMatchFirst,$__custosFirstMatchResult);
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key === $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
}
unset($__custosFirstMatchFieldKey, $__custosFirstMatchFieldValue);
$__custosFirstMatchTypedKey = (\is_int($__custosFirstMatchRow['group']) ? 'i:' : 's:') . $__custosFirstMatchRow['group'];
if (!isset($__custosFirstMatchFirst[$__custosFirstMatchTypedKey])) {$__custosFirstMatchFirst[$__custosFirstMatchTypedKey] = $__custosFirstMatchRow;}
}
unset($__custosFirstMatchKey, $__custosFirstMatchRow);
$__custosFirstMatchResult = array();
foreach ($keys as $__custosFirstMatchValue) {
$__custosFirstMatchTypedKey = (\is_int($__custosFirstMatchValue) ? 'i:' : 's:') . $__custosFirstMatchValue;
if (isset($__custosFirstMatchFirst[$__custosFirstMatchTypedKey])) {$__custosFirstMatchResult[$__custosFirstMatchValue] = $__custosFirstMatchFirst[$__custosFirstMatchTypedKey];}
}
return $__custosFirstMatchResult;
}
function firstRowsLoose(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key == $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
