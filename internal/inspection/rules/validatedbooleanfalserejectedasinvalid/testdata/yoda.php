<?php
// The false constant may be written first.
function yoda()
{
    if (<warning descr="Distinguish valid false from invalid boolean input.">false === filter_var('false', FILTER_VALIDATE_BOOLEAN)</warning>) {
        throw new InvalidArgumentException();
    }
}

function yodaParenthesized()
{
    if (<warning descr="Distinguish valid false from invalid boolean input.">(false) === (filter_var('off', FILTER_VALIDATE_BOOLEAN))</warning>) {
        return false;
    }
    return true;
}

// Mirrored, but failure yields null.
function yodaNullOnFailure()
{
    if (false === filter_var('false', FILTER_VALIDATE_BOOLEAN, FILTER_NULL_ON_FAILURE)) {
        throw new InvalidArgumentException();
    }
}

// Mirrored against null.
function yodaNull()
{
    if (null === filter_var('false', FILTER_VALIDATE_BOOLEAN, FILTER_NULL_ON_FAILURE)) {
        throw new InvalidArgumentException();
    }
}
