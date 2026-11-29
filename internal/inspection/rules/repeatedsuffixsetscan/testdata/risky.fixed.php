<?php function suffix_set(array $strings,array $suffixes){
$__custosStringTrie57_0Ok = \count($strings) >= 2 && \count($suffixes) >= 2;
if ($__custosStringTrie57_0Ok) {
    foreach ($strings as $__custosStringTrie57_0Key => $__custosStringTrie57_0Value) {
        if (!\is_string($__custosStringTrie57_0Value) || \ReflectionReference::fromArrayElement($strings, $__custosStringTrie57_0Key) !== null) {$__custosStringTrie57_0Ok = false; break;}
    }
    unset($__custosStringTrie57_0Key, $__custosStringTrie57_0Value);
}
if ($__custosStringTrie57_0Ok) {
    foreach ($suffixes as $__custosStringTrie57_0Key => $__custosStringTrie57_0Value) {
        if (!\is_string($__custosStringTrie57_0Value) || \ReflectionReference::fromArrayElement($suffixes, $__custosStringTrie57_0Key) !== null) {$__custosStringTrie57_0Ok = false; break;}
    }
    unset($__custosStringTrie57_0Key, $__custosStringTrie57_0Value);
}
if ($__custosStringTrie57_0Ok) {
    $__custosStringTrie57_0Edges = array(array());
    $__custosStringTrie57_0Terminal = array(false);
    foreach ($suffixes as $__custosStringTrie57_0Value) {
        $__custosStringTrie57_0Node = 0;
        $__custosStringTrie57_0Length = \strlen($__custosStringTrie57_0Value);
        for ($__custosStringTrie57_0Position = 0; $__custosStringTrie57_0Position < $__custosStringTrie57_0Length; $__custosStringTrie57_0Position++) {
            $__custosStringTrie57_0Byte = \ord($__custosStringTrie57_0Value[$__custosStringTrie57_0Length - 1 - $__custosStringTrie57_0Position]);
            if (!isset($__custosStringTrie57_0Edges[$__custosStringTrie57_0Node][$__custosStringTrie57_0Byte])) {
                $__custosStringTrie57_0Next = \count($__custosStringTrie57_0Edges);
                $__custosStringTrie57_0Edges[$__custosStringTrie57_0Node][$__custosStringTrie57_0Byte] = $__custosStringTrie57_0Next;
                $__custosStringTrie57_0Edges[] = array();
                $__custosStringTrie57_0Terminal[] = false;
            }
            $__custosStringTrie57_0Node = $__custosStringTrie57_0Edges[$__custosStringTrie57_0Node][$__custosStringTrie57_0Byte];
        }
        $__custosStringTrie57_0Terminal[$__custosStringTrie57_0Node] = true;
    }
    $out = array();
    foreach ($strings as $__custosStringTrie57_0Value) {
        $__custosStringTrie57_0Node = 0;
        $__custosStringTrie57_0Match = $__custosStringTrie57_0Terminal[0];
        $__custosStringTrie57_0Length = \strlen($__custosStringTrie57_0Value);
        for ($__custosStringTrie57_0Position = 0; !$__custosStringTrie57_0Match && $__custosStringTrie57_0Position < $__custosStringTrie57_0Length; $__custosStringTrie57_0Position++) {
            $__custosStringTrie57_0Byte = \ord($__custosStringTrie57_0Value[$__custosStringTrie57_0Length - 1 - $__custosStringTrie57_0Position]);
            if (!isset($__custosStringTrie57_0Edges[$__custosStringTrie57_0Node][$__custosStringTrie57_0Byte])) {break;}
            $__custosStringTrie57_0Node = $__custosStringTrie57_0Edges[$__custosStringTrie57_0Node][$__custosStringTrie57_0Byte];
            $__custosStringTrie57_0Match = $__custosStringTrie57_0Terminal[$__custosStringTrie57_0Node];
        }
        $out[] = $__custosStringTrie57_0Match;
    }
    unset($__custosStringTrie57_0Ok, $__custosStringTrie57_0Key, $__custosStringTrie57_0Value, $__custosStringTrie57_0Edges, $__custosStringTrie57_0Terminal, $__custosStringTrie57_0Node, $__custosStringTrie57_0Length, $__custosStringTrie57_0Position, $__custosStringTrie57_0Byte, $__custosStringTrie57_0Next, $__custosStringTrie57_0Match);
    return $out;
}
unset($__custosStringTrie57_0Ok, $__custosStringTrie57_0Key, $__custosStringTrie57_0Value, $__custosStringTrie57_0Edges, $__custosStringTrie57_0Terminal, $__custosStringTrie57_0Node, $__custosStringTrie57_0Length, $__custosStringTrie57_0Position, $__custosStringTrie57_0Byte, $__custosStringTrie57_0Next, $__custosStringTrie57_0Match);
$out=[];foreach($strings as $string){$found=false;foreach($suffixes as $suffix){if(str_ends_with($string,$suffix)){$found=true;break;}}$out[]=$found;}return $out;
}
