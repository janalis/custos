<?php
function cached(): void
{
    $max = max(1, 60);
    <warning descr="Include Vary: Origin for cacheable origin-dependent responses.">header('Access-Control-Allow-Origin: ' . $_SERVER['HTTP_ORIGIN'])</warning>;
    header('Cache-Control: public, max-age=60');
}

function varySentEarlier(): void
{
    header('Vary: Origin');
    $max = max(1, 60);
    header('Access-Control-Allow-Origin: ' . $_SERVER['HTTP_ORIGIN']);
    header('Cache-Control: public, max-age=60');
}

function otherHeaderEarlier(): void
{
    header('X-Frame-Options: DENY');
    $max = max(1, 60);
    <warning descr="Include Vary: Origin for cacheable origin-dependent responses.">header('Access-Control-Allow-Origin: ' . $_SERVER['HTTP_ORIGIN'])</warning>;
    header('Cache-Control: public, max-age=60');
}

function varySentBeforeTheBranch(): void
{
    header('Vary: Origin');
    if (isset($_SERVER['HTTP_ORIGIN'])) {
        header('Access-Control-Allow-Origin: ' . $_SERVER['HTTP_ORIGIN']);
        header('Cache-Control: public, max-age=60');
    }
}

function varySentBeforeTheBranchOfSeveral(): void
{
    header('Vary: Origin');
    if (isset($_SERVER['HTTP_ORIGIN'])) {
        header('X-Frame-Options: DENY');
        header('Access-Control-Allow-Origin: ' . $_SERVER['HTTP_ORIGIN']);
        header('Cache-Control: public, max-age=60');
    }
}
