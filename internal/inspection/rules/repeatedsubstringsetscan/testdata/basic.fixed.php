<?php
function substringFlags(array $texts, array $prefixes) {
$__custosSubstring61_0Ok = \count($texts) >= 2 && \count($prefixes) >= 2;
if ($__custosSubstring61_0Ok) {
    foreach ($texts as $__custosSubstring61_0Key => $__custosSubstring61_0Value) {
        if (!\is_string($__custosSubstring61_0Value) || \ReflectionReference::fromArrayElement($texts, $__custosSubstring61_0Key) !== null) {$__custosSubstring61_0Ok = false; break;}
    }
    unset($__custosSubstring61_0Key, $__custosSubstring61_0Value);
}
if ($__custosSubstring61_0Ok) {
    foreach ($prefixes as $__custosSubstring61_0Key => $__custosSubstring61_0Value) {
        if (!\is_string($__custosSubstring61_0Value) || \ReflectionReference::fromArrayElement($prefixes, $__custosSubstring61_0Key) !== null) {$__custosSubstring61_0Ok = false; break;}
    }
    unset($__custosSubstring61_0Key, $__custosSubstring61_0Value);
}
if ($__custosSubstring61_0Ok) {
    $__custosSubstring61_0Edges = array(array());
    $__custosSubstring61_0Terminal = array(false);
    foreach ($prefixes as $__custosSubstring61_0Value) {
        $__custosSubstring61_0Node = 0;
        $__custosSubstring61_0Length = \strlen($__custosSubstring61_0Value);
        for ($__custosSubstring61_0Position = 0; $__custosSubstring61_0Position < $__custosSubstring61_0Length; $__custosSubstring61_0Position++) {
            $__custosSubstring61_0Byte = \ord($__custosSubstring61_0Value[$__custosSubstring61_0Position]);
            if (!isset($__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte])) {
                $__custosSubstring61_0Next = \count($__custosSubstring61_0Edges);
                $__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte] = $__custosSubstring61_0Next;
                $__custosSubstring61_0Edges[] = array();
                $__custosSubstring61_0Terminal[] = false;
            }
            $__custosSubstring61_0Node = $__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte];
        }
        $__custosSubstring61_0Terminal[$__custosSubstring61_0Node] = true;
    }
    $__custosSubstring61_0Failure = array(0);
    $__custosSubstring61_0Queue = array();
    for ($__custosSubstring61_0Byte = 0; $__custosSubstring61_0Byte < 256; $__custosSubstring61_0Byte++) {
        if (isset($__custosSubstring61_0Edges[0][$__custosSubstring61_0Byte])) {
            $__custosSubstring61_0Next = $__custosSubstring61_0Edges[0][$__custosSubstring61_0Byte];
            $__custosSubstring61_0Failure[$__custosSubstring61_0Next] = 0;
            $__custosSubstring61_0Terminal[$__custosSubstring61_0Next] = $__custosSubstring61_0Terminal[$__custosSubstring61_0Next] || $__custosSubstring61_0Terminal[0];
            $__custosSubstring61_0Queue[] = $__custosSubstring61_0Next;
        } else {
            $__custosSubstring61_0Edges[0][$__custosSubstring61_0Byte] = 0;
        }
    }
    for ($__custosSubstring61_0Head = 0; $__custosSubstring61_0Head < \count($__custosSubstring61_0Queue); $__custosSubstring61_0Head++) {
        $__custosSubstring61_0Node = $__custosSubstring61_0Queue[$__custosSubstring61_0Head];
        $__custosSubstring61_0State = $__custosSubstring61_0Failure[$__custosSubstring61_0Node];
        for ($__custosSubstring61_0Byte = 0; $__custosSubstring61_0Byte < 256; $__custosSubstring61_0Byte++) {
            if (isset($__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte])) {
                $__custosSubstring61_0Next = $__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte];
                $__custosSubstring61_0Failure[$__custosSubstring61_0Next] = $__custosSubstring61_0Edges[$__custosSubstring61_0State][$__custosSubstring61_0Byte];
                $__custosSubstring61_0Terminal[$__custosSubstring61_0Next] = $__custosSubstring61_0Terminal[$__custosSubstring61_0Next] || $__custosSubstring61_0Terminal[$__custosSubstring61_0Failure[$__custosSubstring61_0Next]];
                $__custosSubstring61_0Queue[] = $__custosSubstring61_0Next;
            } else {
                $__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte] = $__custosSubstring61_0Edges[$__custosSubstring61_0State][$__custosSubstring61_0Byte];
            }
        }
    }
    $out = array();
    foreach ($texts as $__custosSubstring61_0Value) {
        $__custosSubstring61_0Node = 0;
        $__custosSubstring61_0Match = $__custosSubstring61_0Terminal[0];
        $__custosSubstring61_0Length = \strlen($__custosSubstring61_0Value);
        for ($__custosSubstring61_0Position = 0; !$__custosSubstring61_0Match && $__custosSubstring61_0Position < $__custosSubstring61_0Length; $__custosSubstring61_0Position++) {
            $__custosSubstring61_0Byte = \ord($__custosSubstring61_0Value[$__custosSubstring61_0Position]);
            $__custosSubstring61_0Node = $__custosSubstring61_0Edges[$__custosSubstring61_0Node][$__custosSubstring61_0Byte];
            $__custosSubstring61_0Match = $__custosSubstring61_0Terminal[$__custosSubstring61_0Node];
        }
        $out[] = $__custosSubstring61_0Match;
    }
    unset($__custosSubstring61_0Ok, $__custosSubstring61_0Key, $__custosSubstring61_0Value, $__custosSubstring61_0Edges, $__custosSubstring61_0Terminal, $__custosSubstring61_0Node, $__custosSubstring61_0Length, $__custosSubstring61_0Position, $__custosSubstring61_0Byte, $__custosSubstring61_0Next, $__custosSubstring61_0Match, $__custosSubstring61_0Failure, $__custosSubstring61_0Queue, $__custosSubstring61_0Head, $__custosSubstring61_0State);
    return $out;
}
unset($__custosSubstring61_0Ok, $__custosSubstring61_0Key, $__custosSubstring61_0Value, $__custosSubstring61_0Edges, $__custosSubstring61_0Terminal, $__custosSubstring61_0Node, $__custosSubstring61_0Length, $__custosSubstring61_0Position, $__custosSubstring61_0Byte, $__custosSubstring61_0Next, $__custosSubstring61_0Match, $__custosSubstring61_0Failure, $__custosSubstring61_0Queue, $__custosSubstring61_0Head, $__custosSubstring61_0State);

    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_contains($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }
    return $out;

}
