<?php
function cleanup(array $rows, array $cache, $obj) {
    foreach ($rows as $row) {}
    unset($cache['rows'], <weak_warning descr="Remove this unset(): '$row' is not a reference here.">$row</weak_warning>);

    foreach ($rows as $id => $line) {}
    unset($obj->line, $cache[$id], <weak_warning descr="Remove this unset(): '$line' is not a reference here.">$line</weak_warning>);

    foreach ($rows as $entry) {}
    unset($tmp, $obj->entry);

    foreach ($rows as $cell) {}
    unset($cache['cell']);
}
