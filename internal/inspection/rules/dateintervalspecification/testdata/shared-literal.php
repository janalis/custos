<?php
function windows($long)
{
    $spec = <error descr="Fix the DateInterval specification: it is malformed.">'10D'</error>;
    $a = new DateInterval($spec);
    $b = new DateInterval($spec);
    $c = $long ? new DateInterval($spec) : null;

    $ok = 'P1D';
    $d = new DateInterval($ok);
    $e = new DateInterval($ok);

    $f = new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'2W'</error>);
    $g = new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'2W'</error>);
    return [$a, $b, $c, $d, $e, $f, $g];
}

function again()
{
    $spec = <error descr="Fix the DateInterval specification: it is malformed.">'10D'</error>;
    return [new DateInterval($spec), new DateInterval($spec)];
}
