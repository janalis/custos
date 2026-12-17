<?php
function sameSide(string $secret, string $given) {
    $p = <error descr="Fix one of the compared strings: both are the same expression.">STRCMP($given, $given)</error>;
    $q = <error descr="Fix one of the compared strings: both are the same expression.">\Hash_Equals($secret, $secret)</error>;
    $r = StrNatCaseCmp($secret, $given);
    return [$p, $q, $r];
}
