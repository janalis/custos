<?php
class Billing
{
    public function total($items)
    {
        $sum = <error descr="Define '$sum' before checking it: it is not defined in this scope.">$sum</error> ?? 0;
        $hit = isset(<error descr="Define '$cache' before checking it: it is not defined in this scope.">$cache</error>, $items);
        $nil = empty(<error descr="Define '$nil' before checking it: it is not defined in this scope.">$nil</error>);
        $both = isset(<error descr="Define '$q' before checking it: it is not defined in this scope.">$q</error>) && empty($q);
        return [$sum, $hit, $nil, $both];
    }

    public function including()
    {
        include 'defaults.php';
        return isset($config); // the included file may define it (D11)
    }
}

function chained()
{
    return <error descr="Define '$a' before checking it: it is not defined in this scope.">$a</error> ?? <error descr="Define '$b' before checking it: it is not defined in this scope.">$b</error> ?? 1;
}

function looped(array $rows)
{
    foreach ($rows as $row) {
        if (isset(<error descr="Define '$seen' before checking it: it is not defined in this scope.">$seen</error>)) {
            return $row;
        }
    }
    return null;
}

function includeAfter(string $dir)
{
    $flag = <error descr="Define '$fallback' before checking it: it is not defined in this scope.">$fallback</error> ?? 0;
    include $dir . '/late.php';
    $out = [];
    parse_str('a=1', $out);
    return $flag;
}
