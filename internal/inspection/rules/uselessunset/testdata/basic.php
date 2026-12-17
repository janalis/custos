<?php
function consume(array &$queue, $item, ...$rest)
{
    static $seen;
    global $registry;

    unset($queue['head']);
    unset($seen, $registry);
    <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($item);</weak_warning>
    unset($seen, <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">$rest</weak_warning>);
    unset(
        <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">$queue</weak_warning>,
        <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">$item</weak_warning>
    );
    if (rand(0, 1)) {
        <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($rest);</weak_warning>
    }
}

class Pool
{
    public function release($handle)
    {
        $handle = null;
        <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($handle);</weak_warning>
    }
}

$cb = function ($x) {
    <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($x);</weak_warning>
};
