<?php
function take(array &$rows)
{
    return array_pop($rows);
}
function check(array $rows, $repository, $i)
{
    $a = is_array(next($rows)) || next($rows) instanceof Countable;
    $b = is_array(array_shift($rows)) || array_shift($rows) instanceof Countable;
    $c = is_array($rows[$i++]) || $rows[$i++] instanceof Countable;
    $d = is_array($row = $repository->row()) || ($row = $repository->row()) instanceof Countable;
    $e = is_array(take($rows)) || take($rows) instanceof Countable;
    $f = <weak_warning descr="Use 'is_countable($repository->rows())' instead of the is_array()/instanceof Countable pair.">is_array($repository->rows())</weak_warning> || $repository->rows() instanceof Countable;
}
