<?php
// An allow-list test may name the allowed value first.
function yodaAllowed()
{
    $f = $_GET['f'];
    if ('report.txt' === $f) {
        readfile($f);
    }
}

function plainAllowed()
{
    $f = $_GET['f'];
    if ($f === 'report.txt') {
        readfile($f);
    }
}

// Rejected values leave the request data in place, in either order.
function yodaRejected()
{
    $f = $_GET['f'];
    if ('report.txt' !== $f) {
        <error descr="Validate filesystem containment before using this path.">readfile($f)</error>;
    }
}
