<?php
function preserveNamedLengthFailure(string $bytes) {
    $result = '';
    for ($i = 0; $i < strlen(wrong: $bytes); $i++) {
        $result = $bytes[$i] . $result;
    }
    return $result;
}
function preserveEndWarning(string $bytes) {
    $result = '';
    for ($i = 0; $i <= strlen($bytes); $i++) {
        $result = $bytes[$i] . $result;
    }
    return $result;
}
function reverseAndObserve(string $bytes) {
    $result = '';
    for ($i = 0; $i < strlen($bytes); $i++) {
        $result = $bytes[$i] . $result;
        echo $result;
    }
    return $result;
}
