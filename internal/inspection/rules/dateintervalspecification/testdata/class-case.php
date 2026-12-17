<?php
namespace Scheduler {
    use DATEINTERVAL as Every;

    function plan()
    {
        return [
            new \dateinterval(<error descr="Fix the DateInterval specification: it is malformed.">'3M'</error>),
            new Every(<error descr="Fix the DateInterval specification: it is malformed.">'PT'</error>),
            new \DateINTERVAL('P1M'),
            new dateinterval('bogus'),
        ];
    }
}
