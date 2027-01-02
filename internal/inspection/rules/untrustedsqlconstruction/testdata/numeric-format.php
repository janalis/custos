<?php
function page(PDO $pdo, string $format)
{
    $pdo->query(sprintf('SELECT * FROM posts WHERE id = %d LIMIT %u', $_GET['id'], $_GET['n']));
    $pdo->query(vsprintf("SELECT * FROM posts WHERE id = %'05d AND score > %.2F", $_GET['args']));
    $sql = sprintf('SELECT 100 %% %1$ld', $_GET['id']);
    $pdo->query($sql);
    <error descr="Bind untrusted values as SQL parameters.">$pdo->query(sprintf('SELECT * FROM posts WHERE id = %d AND slug = %s', $_GET['id'], $_GET['slug']))</error>;
    <error descr="Bind untrusted values as SQL parameters.">$pdo->query(sprintf('SELECT %c', $_GET['code']))</error>;
    <error descr="Bind untrusted values as SQL parameters.">$pdo->query(sprintf($_GET['sql'], 1))</error>;
    <error descr="Bind untrusted values as SQL parameters.">$pdo->query(sprintf($format, $_GET['id']))</error>;
    <error descr="Bind untrusted values as SQL parameters.">$pdo->query(sprintf('SELECT %', $_GET['id']))</error>;
}
