<?php
function case_insensitive(array $strings) {
    $prefix = $strings[0];
    foreach ($strings as $string) {
        while (stripos($string, $prefix) !== 0) {
            $prefix = substr($prefix, 0, -1);
        }
    }
    return $prefix;
}
function removes_two_bytes(array $strings) {
    $prefix = $strings[0];
    foreach ($strings as $string) {
        while (strpos($string, $prefix) !== 0) {
            $prefix = substr($prefix, 0, -2);
        }
    }
    return $prefix;
}
