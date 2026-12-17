<?php
function verify(string $token, string $expected, array $row) {
    $a = <error descr="Fix one of the compared strings: both are the same expression.">hash_equals($token, $token)</error>;
    $b = <error descr="Fix one of the compared strings: both are the same expression.">\strcasecmp($row['name'], $row[ 'name' ])</error>;
    $c = <error descr="Fix one of the compared strings: both are the same expression.">substr_compare($token, $token, 0, 4)</error>;
    $d = strncmp($token, $expected, 4);
    $e = strnatcmp($token, ($token));
    return [$a, $b, $c, $d, $e];
}
