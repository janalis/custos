<?php
function named(array $rows, array $names)
{
    array_filter(callback: <warning descr="Call 'compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'compact'</warning>, array: $rows);
    array_reduce($rows, initial: 'compact', callback: <warning descr="Call 'compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'compact'</warning>);
    call_user_func(<warning descr="Call 'compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'compact'</warning>, ...$names);
    array_filter(...$names, callback: <warning descr="Call 'compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'compact'</warning>);
    array_reduce($rows, initial: 'compact', callback: 'trim');
    array_filter(...$rows, ...$names);
}
