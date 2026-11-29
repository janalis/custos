<?php
function prefixFlags(array $texts, array $prefixes) {
$__custosStringTrie58_0Ok = \count($texts) >= 2 && \count($prefixes) >= 2;
if ($__custosStringTrie58_0Ok) {
    foreach ($texts as $__custosStringTrie58_0Key => $__custosStringTrie58_0Value) {
        if (!\is_string($__custosStringTrie58_0Value) || \ReflectionReference::fromArrayElement($texts, $__custosStringTrie58_0Key) !== null) {$__custosStringTrie58_0Ok = false; break;}
    }
    unset($__custosStringTrie58_0Key, $__custosStringTrie58_0Value);
}
if ($__custosStringTrie58_0Ok) {
    foreach ($prefixes as $__custosStringTrie58_0Key => $__custosStringTrie58_0Value) {
        if (!\is_string($__custosStringTrie58_0Value) || \ReflectionReference::fromArrayElement($prefixes, $__custosStringTrie58_0Key) !== null) {$__custosStringTrie58_0Ok = false; break;}
    }
    unset($__custosStringTrie58_0Key, $__custosStringTrie58_0Value);
}
if ($__custosStringTrie58_0Ok) {
    $__custosStringTrie58_0Edges = array(array());
    $__custosStringTrie58_0Terminal = array(false);
    foreach ($prefixes as $__custosStringTrie58_0Value) {
        $__custosStringTrie58_0Node = 0;
        $__custosStringTrie58_0Length = \strlen($__custosStringTrie58_0Value);
        for ($__custosStringTrie58_0Position = 0; $__custosStringTrie58_0Position < $__custosStringTrie58_0Length; $__custosStringTrie58_0Position++) {
            $__custosStringTrie58_0Byte = \ord($__custosStringTrie58_0Value[$__custosStringTrie58_0Position]);
            if (!isset($__custosStringTrie58_0Edges[$__custosStringTrie58_0Node][$__custosStringTrie58_0Byte])) {
                $__custosStringTrie58_0Next = \count($__custosStringTrie58_0Edges);
                $__custosStringTrie58_0Edges[$__custosStringTrie58_0Node][$__custosStringTrie58_0Byte] = $__custosStringTrie58_0Next;
                $__custosStringTrie58_0Edges[] = array();
                $__custosStringTrie58_0Terminal[] = false;
            }
            $__custosStringTrie58_0Node = $__custosStringTrie58_0Edges[$__custosStringTrie58_0Node][$__custosStringTrie58_0Byte];
        }
        $__custosStringTrie58_0Terminal[$__custosStringTrie58_0Node] = true;
    }
    $out = array();
    foreach ($texts as $__custosStringTrie58_0Value) {
        $__custosStringTrie58_0Node = 0;
        $__custosStringTrie58_0Match = $__custosStringTrie58_0Terminal[0];
        $__custosStringTrie58_0Length = \strlen($__custosStringTrie58_0Value);
        for ($__custosStringTrie58_0Position = 0; !$__custosStringTrie58_0Match && $__custosStringTrie58_0Position < $__custosStringTrie58_0Length; $__custosStringTrie58_0Position++) {
            $__custosStringTrie58_0Byte = \ord($__custosStringTrie58_0Value[$__custosStringTrie58_0Position]);
            if (!isset($__custosStringTrie58_0Edges[$__custosStringTrie58_0Node][$__custosStringTrie58_0Byte])) {break;}
            $__custosStringTrie58_0Node = $__custosStringTrie58_0Edges[$__custosStringTrie58_0Node][$__custosStringTrie58_0Byte];
            $__custosStringTrie58_0Match = $__custosStringTrie58_0Terminal[$__custosStringTrie58_0Node];
        }
        $out[] = $__custosStringTrie58_0Match;
    }
    unset($__custosStringTrie58_0Ok, $__custosStringTrie58_0Key, $__custosStringTrie58_0Value, $__custosStringTrie58_0Edges, $__custosStringTrie58_0Terminal, $__custosStringTrie58_0Node, $__custosStringTrie58_0Length, $__custosStringTrie58_0Position, $__custosStringTrie58_0Byte, $__custosStringTrie58_0Next, $__custosStringTrie58_0Match);
    return $out;
}
unset($__custosStringTrie58_0Ok, $__custosStringTrie58_0Key, $__custosStringTrie58_0Value, $__custosStringTrie58_0Edges, $__custosStringTrie58_0Terminal, $__custosStringTrie58_0Node, $__custosStringTrie58_0Length, $__custosStringTrie58_0Position, $__custosStringTrie58_0Byte, $__custosStringTrie58_0Next, $__custosStringTrie58_0Match);

    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }
    return $out;

}
