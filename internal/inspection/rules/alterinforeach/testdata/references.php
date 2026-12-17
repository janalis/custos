<?php
function breaks(array $xs, $mode) {
    switch ($mode) {
        case 1:
            foreach ($xs as &<warning descr="Unset '$a' right after the loop: it is still a reference to the last element.">$a</warning>) { $a++; }
            break;
    }
    echo $mode;

    // The outer loops leave $b and $c alone: the unset after them releases
    // the reference.
    while ($mode) {
        while ($xs) {
            foreach ($xs as &$b) { $b++; }
            break 2;
        }
    }
    unset($b);

    while ($mode) {
        foreach ($xs as &$c) { $c++; }
        continue;
    }
    unset($c);

    foreach ($xs as &<warning descr="Unset '$d' right after the loop: it is still a reference to the last element.">$d</warning>) { $d++; };
    echo $mode;
}

function unrelatedBindings(array $xs, &$other, $plain) {
    global $shared;
    static $kept;
    $alias = &$xs[0];
    $inner = function (&$item) use (&$alias, $plain) { static $item2; return $item; };
    $arrow = fn (&$item) => $item;
    foreach ($xs as &$w) { $w++; }
    unset($w);
    foreach ($xs as $item) {}
    unset(<weak_warning descr="Remove this unset(): '$item' is not a reference here.">$item</weak_warning>);
    foreach ($xs as $plain) {}
    unset(<weak_warning descr="Remove this unset(): '$plain' is not a reference here.">$plain</weak_warning>);
}

function laterBinding(array $xs) {
    foreach ($xs as $n) {}
    unset(<weak_warning descr="Remove this unset(): '$n' is not a reference here.">$n</weak_warning>);
    foreach ($xs as &$n) { $n++; }
    unset($n);

    switch (count($xs)) {
        default:
            foreach ($xs as $m) {}
            unset(<weak_warning descr="Remove this unset(): '$m' is not a reference here.">$m</weak_warning>);
    }
    $m = &$xs[0];
    return $xs;
}

function earlierLoop(array $a, array $b) {
    foreach ($a as &<warning descr="Unset '$v' right after the loop: it is still a reference to the last element.">$v</warning>) { $v++; }
    foreach ($b as $v) {}
    unset($v);
    $v = 'tmp';
    return $a;
}

class Holder {
    public function run(array $xs) {
        $probe = new class {
            public function touch(&$entry) {}
        };
        function helper(&$entry) {}
        foreach ($xs as $entry) {}
        unset(<weak_warning descr="Remove this unset(): '$entry' is not a reference here.">$entry</weak_warning>);
    }
}
