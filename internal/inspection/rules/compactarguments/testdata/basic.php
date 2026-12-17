<?php
function summary($net, $tax)
{
    $gross = $net + $tax;
    return compact(
        'net',
        "tax",
        'gross',
        'discount',
        <error descr="Define '$discount' before calling compact(): it may be undefined there.">'discount'</error>,
        <error descr="Define '$$gross' before calling compact(): it may be undefined there.">'$gross'</error>,
        "{$gross}",
        $net
    );
}

function lateAssignment($unit)
{
    $payload = compact('unit', <error descr="Define '$count' before calling compact(): it may be undefined there.">'count'</error>);
    $count = 3;
    return $payload;
}

class Report
{
    public function build()
    {
        $title = 'Q3';
        $render = function () use ($title) {
            return compact('title', <error descr="Define '$footer' before calling compact(): it may be undefined there.">'footer'</error>);
        };
        return compact('title', 'render');
    }
}

function arrow($a)
{
    $b = 1;
    return fn() => \compact('a', 'b', <error descr="Define '$c' before calling compact(): it may be undefined there.">'c'</error>);
}
