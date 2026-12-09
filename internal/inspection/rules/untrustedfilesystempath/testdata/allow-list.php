<?php
// An allow-list of several values, as a disjunction in either order or as
// its negated conjunction.
function either()
{
    $f = $_GET['f'];
    if ($f === 'report.txt' || 'summary.txt' === $f) {
        readfile($f);
    }
}

function rejectedOtherwise()
{
    $f = $_GET['f'];
    if ($f !== 'report.txt' && $f !== 'summary.txt') {
        return;
    }
    readfile($f);
}

function statementGuard()
{
    $f = $_GET['f'];
    ($f === 'report.txt' || $f === 'summary.txt') or die('Unknown file');
    readfile($f);
}

function matchArm()
{
    $f = $_GET['f'];
    $path = match ($f) {
        'report.txt', 'summary.txt' => $f,
        default => 'index.txt',
    };
    readfile($path);
}

// One operand lets any value through.
function looseAlternative($name)
{
    $f = $_GET['f'];
    if ($f === 'report.txt' || $name === 'admin') {
        <error descr="Validate filesystem containment before using this path.">readfile($f)</error>;
    }
}

function insideTheRejection()
{
    $f = $_GET['f'];
    if ($f !== 'report.txt' && $f !== 'summary.txt') {
        <error descr="Validate filesystem containment before using this path.">readfile($f)</error>;
    }
}

function matchAfterACall()
{
    $f = $_GET['f'];
    $path = match ($f) {
        normalize($f) => 'index.txt',
        'report.txt' => $f,
        default => 'index.txt',
    };
    <error descr="Validate filesystem containment before using this path.">readfile($path)</error>;
}

function matchDefault()
{
    $f = $_GET['f'];
    $path = match ($f) {
        'report.txt' => 'report.txt',
        default => $f,
    };
    <error descr="Validate filesystem containment before using this path.">readfile($path)</error>;
}
