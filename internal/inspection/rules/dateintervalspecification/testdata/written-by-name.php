<?php
function included()
{
    $spec = '3M';
    include 'config.php'; // may set $spec
    return new DateInterval($spec);
}

function evaluated($code)
{
    $spec = '3M';
    eval($code);
    return new DateInterval($spec);
}

function named($name)
{
    $spec = '3M';
    $$name = 'P3M';
    return new DateInterval($spec);
}

function slot($name, $list)
{
    $spec = '3M';
    [$first, $$name] = $list;
    return new DateInterval($spec);
}

function looped($name, $list)
{
    $spec = '3M';
    foreach ($list as $$name) {
        return new DateInterval($spec);
    }
}

function aliased($name)
{
    $spec = '3M';
    $alias = &$$name;
    $alias = 'P3M';
    return new DateInterval($spec);
}

function passed($name, $subject)
{
    $spec = '3M';
    preg_match('/P.+/', $subject, $$name);
    return new DateInterval($spec);
}

function only_read($name)
{
    $spec = <error descr="Fix the DateInterval specification: it is malformed.">'3M'</error>;
    echo $$name;
    $inner = function () { include 'x.php'; }; // a scope of its own
    return new DateInterval($spec);
}
