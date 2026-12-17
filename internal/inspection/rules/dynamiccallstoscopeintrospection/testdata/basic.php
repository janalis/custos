<?php
function collect($handler = 'func_get_args')
{
    $grab = <warning descr="Call 'func_get_args' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">$handler</warning>();

    $rows = array_map(<warning descr="Call 'extract' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'extract'</warning>, $input);
    call_user_func_array(<warning descr="Call 'compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'\compact'</warning>, ['a', 'b']);
    array_walk($list, <warning descr="Call 'parse_str' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">"parse_str"</warning>);

    $reader = 'mb_parse_str';
    <warning descr="Call 'mb_parse_str' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">$reader</warning>($query, $out);
}
