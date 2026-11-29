<?php
function backwards(string $bytes) {
    $result = '';
    <warning descr="Reverse the bytes directly: O(n²) prefix copying becomes O(n) time.">for ($i = 0; $i < strlen($bytes); $i++) {
        $result = $bytes[$i] . $result;
    }</warning>
    return $result;
}
