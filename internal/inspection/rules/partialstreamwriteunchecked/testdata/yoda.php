<?php
// The failure check may name false first.
function yoda($socket, $payload)
{
    if (false === <warning descr="Verify that every payload byte was written.">fwrite($socket, $payload)</warning>) {
        return false;
    }
    return true;
}

function yodaParens($socket, $payload)
{
    if (false === (<warning descr="Verify that every payload byte was written.">fwrite($socket, $payload)</warning>)) {
        return false;
    }
    return true;
}

// Compared with true, or another value: not the failure check.
function yodaTrue($socket, $payload)
{
    if (true === fwrite($socket, $payload)) {
        return false;
    }
    return true;
}
