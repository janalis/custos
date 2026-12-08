<?php

function yoda(PDO $pdo, string $sql): void
{
    if (false == <warning descr="Compare database execution failure strictly with false.">$pdo->exec($sql)</warning>) {
        throw new RuntimeException('failed');
    }
}

// Strict, in either order: zero rows is not a failure.
function yodaStrict(PDO $pdo, string $sql): void
{
    if (false === $pdo->exec($sql)) {
        throw new RuntimeException('failed');
    }
}

// The error state tells zero rows from a failure.
function yodaErrorState(PDO $pdo, string $sql): void
{
    if (false == $pdo->exec($sql) && '00000' !== $pdo->errorCode()) {
        throw new RuntimeException('failed');
    }
}
