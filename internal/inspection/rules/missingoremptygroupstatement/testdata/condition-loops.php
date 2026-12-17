<?php
function flush_all($items, $q)
{
    while (@ob_end_clean()) { }
    while ($row = $q->fetch()) {}
    do {} while (++$items < 10);
    while (Pool::drain()) {}
    while (new Pool() && $items--) {}
    <weak_warning descr="Fill or remove this construct: its body block is empty.">while</weak_warning> ($items) {}
    <weak_warning descr="Fill or remove this construct: its body block is empty.">while</weak_warning> (function () { return next(); }) {}
    <weak_warning descr="Fill or remove this construct: its body block is empty.">do</weak_warning> {} while ($items > 0);
    <weak_warning descr="Fill or remove this construct: its body block is empty.">for</weak_warning> (; next($items);) {}
}
