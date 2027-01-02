<?php
function table(array $rows)
{
    for ($i = 0; $i < count($rows); $i++) { // row.php may read $i
        echo $rows[$i];
        include 'row.php';
    }
}

function evaluated(array $rows)
{
    for ($i = 0; $i < count($rows); $i++) {
        echo $rows[$i];
        eval('echo $i;');
    }
}

function nested_names(array $rows)
{
    for ($i = 0; $i < count($rows); $i++) {
        echo $rows[$i], view(compact(['i']));
    }
}

function included_before(array $rows)
{
    include 'header.php';
    <warning descr="Iterate with foreach instead of a counter loop.">for</warning> ($i = 0; $i < count($rows); $i++) {
        echo $rows[$i];
    }
}

function other_names(array $rows, $title)
{
    <warning descr="Iterate with foreach instead of a counter loop.">for</warning> ($i = 0; $i < count($rows); $i++) {
        echo $rows[$i], view(compact(['title']), Registry::$$title);
    }
}
