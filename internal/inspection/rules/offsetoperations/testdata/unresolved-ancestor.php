<?php
namespace Lib;

use Vendor\Missing\Collection;

class Paged extends Collection {}
class Folders extends Paged {}
class Plain {}

function first(Folders $f, Plain $p)
{
    $a = $f[0]; // the missing ancestor may implement ArrayAccess
    $b = <error descr="Remove the offset access on '$p': its types (\Lib\Plain) do not support it.">$p[0]</error>;
    return [$a, $b];
}
