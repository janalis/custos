<?php
function intervals($mode)
{
    $weekly = 'P1W';
    $broken = <error descr="Fix the DateInterval specification: it is malformed.">'1W'</error>;

    return [
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'3M'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'P2D1Y'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'PT1D'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">"PT"</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'PT5'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'PT1.5S'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'P2D1W'</error>),
        new DateInterval('P1W2D'),
        new DateInterval('P1Y2M3W4DT5H'),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'PT10:30:00'</error>),
        new DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'p1d'</error>),
        new \DateInterval(<error descr="Fix the DateInterval specification: it is malformed.">'1D'</error>),
        new DateInterval($weekly),
        new DateInterval($broken),
        new DateInterval("P{$mode}D"),
        new DateInterval('P'),
        new DateInterval('P1Y2M3DT4H5M6S'),
        new DateInterval('PT36H'),
        new DateInterval('P1D', 'x'),
        new DateInterval('P0002-00-10T12:00:00'),
        new DateTimeImmutable('3M'),
        new DateInterval($mode ? 'P1D' : 'P2D'),
    ];
}

function later()
{
    $spec = <error descr="Fix the DateInterval specification: it is malformed.">'10D'</error>;
    return new DateInterval($spec);
}
