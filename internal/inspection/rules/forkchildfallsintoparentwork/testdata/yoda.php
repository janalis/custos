<?php

// The zero may be written first.
function yodaChild()
{
    $pid = pcntl_fork();
    if (<warning descr="Terminate or separate the fork child branch.">0 === $pid</warning>) {
        echo "child";
    }
    echo "continuation";
}

function yodaCall()
{
    if (<warning descr="Terminate or separate the fork child branch.">0 === pcntl_fork()</warning>) {
        echo "child";
    }
    echo "continuation";
}

// Mirrored, but the child exits.
function yodaExits()
{
    $pid = pcntl_fork();
    if (0 === $pid) {
        echo "child";
        exit(0);
    }
    echo "continuation";
}

// Mirrored against the failure value: that branch runs in the parent.
function yodaFailure()
{
    $pid = pcntl_fork();
    if (-1 === $pid) {
        echo "failed";
    }
    echo "continuation";
}
