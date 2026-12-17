<?php
trait Loggable {}
interface Shape {}

function checks($obj, $p, $q, array $tags, ?int $limit) {
    $t1 = <error descr="Check against a class or interface: a trait is never an instanceof target, so this is always false.">$obj instanceof Loggable</error>;
    $t2 = $obj instanceof Shape;
    $s1 = <error descr="Check the operands: both are the same.">$p->id === ($p->id)</error>;
    $s2 = <error descr="Check the operands: both are the same.">count($tags) > count($tags)</error>;
    $p <error descr="Assign with '=': this comparison's result is discarded.">==</error> $q;
    $map = ['enabled' <error descr="Did you mean '=>' for an array key?">>=</error> true, $p >= 'x'];
    $out = [
        <error descr="'(bool)$p' is never null, so '??' is useless; add parentheses.">(bool)$p</error> ?? 0,
        (<error descr="'!$q' is never null, so '??' is useless; add parentheses.">!$q</error>) ?? 1,
        $p ?? $q,
    ];
    $msg = 'tags: ' <error descr="Do not concatenate an array literal.">.</error> ['a'];
    $ok = [
        $p and <error descr="Simplify the condition: this constant decides all of it.">FALSE</error>,
        $p || <error descr="Simplify the condition: this constant decides all of it.">true</error>,
        $p && <error descr="Remove this constant: it has no effect in the condition.">\true</error>,
        $p or <error descr="Remove this constant: it has no effect in the condition.">null</error>,
    ];
    if (<error descr="Null or false operands make this negated comparison misleading; use '$limit >= 10'.">!($limit < 10)</error>) {}
}

class Quota {
    public function fits(string $who): bool {
        if (strlen($who <error descr="Check the parentheses: this comparison probably belongs outside the call.">>=</error> 3)) {}
        if ($this->allow($who === 'root')) {}
        return true;
    }
    private function allow(bool $flag) { return $flag; }
}

if (<error descr="Operator precedence is unclear here; add parentheses.">$found = $left != $right</error>) {}
if ($x || <error descr="Operator precedence is unclear here; add parentheses.">$y && $z</error>) {}
if ($row = <error descr="Operator precedence is unclear here; add parentheses.">fetch() || $fallback</error>) {}
if (<error descr="Operator precedence is unclear here; add parentheses.">!  $x >= $limit</error>) {}
if (($x && $y) || $z) {}
$both = $x && $y;
if ((!$x) < $y) {}
$map['a'] = $map['b'] = $x || $y;
if ($first = $second = <error descr="Operator precedence is unclear here; add parentheses.">$x || $y</error>) {}
