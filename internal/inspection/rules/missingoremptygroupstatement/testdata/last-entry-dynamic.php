<?php
function pick(array $items, string $name)
{
    foreach ($items as $last) {}

    return $$name;
}

function before(array $items, string $name)
{
    $copy = $$name;
    <weak_warning descr="Fill or remove this construct: its body block is empty.">foreach</weak_warning> ($items as $last) {}

    return $copy;
}
