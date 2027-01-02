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
    foreach ($rows as $iValue) {
        echo $iValue;
    }
}

function other_names(array $rows, $title)
{
    foreach ($rows as $iValue) {
        echo $iValue, view(compact(['title']), Registry::$$title);
    }
}
