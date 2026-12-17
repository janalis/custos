<?php
function mixedCase($items, $row)
{
    array_map(<warning descr="Call 'Compact' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'Compact'</warning>, $items);
    Array_Filter($items, <warning descr="Call 'EXTRACT' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'EXTRACT'</warning>);
    CALL_USER_FUNC(<warning descr="Call 'Func_Get_Args' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">'\Func_Get_Args'</warning>);
    $grab = 'Get_Defined_Vars';
    <warning descr="Call 'Get_Defined_Vars' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.">$grab</warning>();
    array_map('Trim', $items);
}
