<?php
interface Receiver { public function get(int $n): iterable; }

function receive(Receiver $r, iterable $items, ?iterable $maybe, iterable|string $either, \Traversable $t) {
    [$first, $second] = $r->get(2);      // custos: an iterable may be an array
    [$a] = $items;
    [$b] = $maybe;
    <error descr="Destructure only arrays: this value is not one.">[$c] = $either</error>;
    <error descr="Destructure only arrays: this value is not one.">[$d] = $t</error>;
    return [$first, $second, $a, $b, $c, $d];
}
