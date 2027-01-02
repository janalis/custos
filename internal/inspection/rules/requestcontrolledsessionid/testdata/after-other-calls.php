<?php
function resume(): void
{
    session_name('app');
    <warning descr="Generate session identifiers independently of request data.">session_id($_GET['sid'])</warning>;
}

function checked(): void
{
    if (preg_match('/^[a-z0-9]{32}$/', $_GET['sid'])) {
        session_id($_GET['sid']);
    }
}
