<?php
function query($query)
{
    $spec = '3M';
    parse_str($query); // may set $spec
    return new DateInterval($spec);
}

function query_into($query)
{
    $spec = <error descr="Fix the DateInterval specification: it is malformed.">'3M'</error>;
    parse_str($query, $result);
    return new DateInterval($spec);
}
