<?php
function poll($queue, $ready, $late) {
    if ($ready) <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    elseif ($late) <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    else <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    {
        notify();
    }

    while ($queue->next()) <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    do <error descr="Remove this ';': it is the entire body of the statement.">;</error> while ($queue->busy());
    for ($i = 3; $i > 0; $i--) <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    foreach ($queue as $job) <error descr="Remove this ';': it is the entire body of the statement.">;</error>
    if ($late) { ; }
    declare(ticks=1);
    notify();;
}
