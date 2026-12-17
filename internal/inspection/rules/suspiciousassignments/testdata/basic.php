<?php
function classify($kind) {
    switch ($kind) {
        case 'x':
            $label = 'ex';
        case 'y':
            <error descr="Check for a missing 'break': this write overwrites a value set in a previous case.">$label</error> = 'why';
            break;
        case 'p':
            $pair = 1;
        case 'q':
            [<error descr="Check for a missing 'break': this write overwrites a value set in a previous case.">$pair</error>, $rest] = [2, 3];
            return $pair;
        case 'r':
        case 's':
            $acc[] = $kind;
            $msg = 'm';
            $msg = strtoupper($msg);
            break;
    }
}

<error descr="Check the right-hand side: it repeats the compound assignment's target, likely a merge mistake.">$total -= $total - 1</error>;
<error descr="Check the right-hand side: it repeats the compound assignment's target, likely a merge mistake.">$path .= $path . '/'</error>;

function normalize($name, $size, &$out) {
    $name = strtolower($name);
    <error descr="Read the parameter before overwriting it: its passed value is never used.">$size</error> = strlen($name);
    $out = [];
    return [$name, $size];
}

<error descr="Did you mean '-='? Fix the operator or the spacing.">$delta =- $step</error>;
<error descr="Did you mean '!='? Fix the operator or the spacing.">$ok =! $failed</error>;

function flow($cond, $list) {
    if ($cond) { $mode = 'a'; }
    <error descr="Check for a missing 'else': $mode is overwritten right after the 'if'.">$mode = 'b'</error>;

    $count = 0;
    <error descr="Remove the earlier assignment: $count is overwritten right after being assigned.">$count</error> = count($list);

    $map['a'][1] = 1;
    <error descr="Remove the earlier assignment: $map['a'][1] is overwritten right after being assigned.">$map['a'][1]</error> = 2;
    return [$mode, $count, $map];
}

function unpack_all(int $n, array $row, \ArrayObject $obj) {
    <error descr="Destructure only arrays: this value is not one.">[$e, $f] = $n</error>;
    <error descr="Destructure only arrays: this value is not one.">list($g) = new \DateTime()</error>;
}
