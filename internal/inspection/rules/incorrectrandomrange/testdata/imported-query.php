<?php
function query($query)
{
    $min = 1;
    $max = 0;
    parse_str($query); // may set both
    return random_int($min, $max);
}

function query_into($query)
{
    $min = 1;
    $max = 0;
    parse_str($query, $result);
    return <error descr="Swap the bounds: the minimum is greater than the maximum.">random_int($min, $max)</error>;
}
