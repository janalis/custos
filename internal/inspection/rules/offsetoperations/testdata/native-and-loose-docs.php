<?php
class NodeListChild extends DOMNodeList {}

function nodes(DOMDocument $d, ResourceBundle $b, DOMElement $e, NodeListChild $c)
{
    $l = $d->getElementsByTagName('a');
    echo $l[0], $b['calendar'], $e->attributes['id'], $c[1];
}

/**
 * @return array|int|string|float|bool
 */
function query($q)
{
    return $q;
}

function useQuery(): void
{
    $r = query('x');
    echo $r['data'];
}

function nativeScalar(int|array $v): void
{
    echo <error descr="Remove the offset access on '$v': its types (array|int) do not support it.">$v['k']</error>;
}

/**
 * @param \stdClass $o
 */
function wrongDoc($o): void
{
    echo <error descr="Remove the offset access on '$o': its types (\stdClass) do not support it.">$o['k']</error>;
}

function moreNative(Dom\TokenList $tokens, Dom\DtdNamedNodeMap $entities, PDORow $row)
{
    return [$tokens[0], $entities['copy'], $row['id']];
}
