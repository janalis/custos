<?php class Bag {public function suffix_set(array $strings,array $suffixes){
$__custosStringTrie75_0Ok = \count($strings) >= 2 && \count($suffixes) >= 2;
if ($__custosStringTrie75_0Ok) {
    foreach ($strings as $__custosStringTrie75_0Key => $__custosStringTrie75_0Value) {
        if (!\is_string($__custosStringTrie75_0Value) || \ReflectionReference::fromArrayElement($strings, $__custosStringTrie75_0Key) !== null) {$__custosStringTrie75_0Ok = false; break;}
    }
    unset($__custosStringTrie75_0Key, $__custosStringTrie75_0Value);
}
if ($__custosStringTrie75_0Ok) {
    foreach ($suffixes as $__custosStringTrie75_0Key => $__custosStringTrie75_0Value) {
        if (!\is_string($__custosStringTrie75_0Value) || \ReflectionReference::fromArrayElement($suffixes, $__custosStringTrie75_0Key) !== null) {$__custosStringTrie75_0Ok = false; break;}
    }
    unset($__custosStringTrie75_0Key, $__custosStringTrie75_0Value);
}
if ($__custosStringTrie75_0Ok) {
    $__custosStringTrie75_0Edges = array(array());
    $__custosStringTrie75_0Terminal = array(false);
    foreach ($suffixes as $__custosStringTrie75_0Value) {
        $__custosStringTrie75_0Node = 0;
        $__custosStringTrie75_0Length = \strlen($__custosStringTrie75_0Value);
        for ($__custosStringTrie75_0Position = 0; $__custosStringTrie75_0Position < $__custosStringTrie75_0Length; $__custosStringTrie75_0Position++) {
            $__custosStringTrie75_0Byte = \ord($__custosStringTrie75_0Value[$__custosStringTrie75_0Length - 1 - $__custosStringTrie75_0Position]);
            if (!isset($__custosStringTrie75_0Edges[$__custosStringTrie75_0Node][$__custosStringTrie75_0Byte])) {
                $__custosStringTrie75_0Next = \count($__custosStringTrie75_0Edges);
                $__custosStringTrie75_0Edges[$__custosStringTrie75_0Node][$__custosStringTrie75_0Byte] = $__custosStringTrie75_0Next;
                $__custosStringTrie75_0Edges[] = array();
                $__custosStringTrie75_0Terminal[] = false;
            }
            $__custosStringTrie75_0Node = $__custosStringTrie75_0Edges[$__custosStringTrie75_0Node][$__custosStringTrie75_0Byte];
        }
        $__custosStringTrie75_0Terminal[$__custosStringTrie75_0Node] = true;
    }
    $out = array();
    foreach ($strings as $__custosStringTrie75_0Value) {
        $__custosStringTrie75_0Node = 0;
        $__custosStringTrie75_0Match = $__custosStringTrie75_0Terminal[0];
        $__custosStringTrie75_0Length = \strlen($__custosStringTrie75_0Value);
        for ($__custosStringTrie75_0Position = 0; !$__custosStringTrie75_0Match && $__custosStringTrie75_0Position < $__custosStringTrie75_0Length; $__custosStringTrie75_0Position++) {
            $__custosStringTrie75_0Byte = \ord($__custosStringTrie75_0Value[$__custosStringTrie75_0Length - 1 - $__custosStringTrie75_0Position]);
            if (!isset($__custosStringTrie75_0Edges[$__custosStringTrie75_0Node][$__custosStringTrie75_0Byte])) {break;}
            $__custosStringTrie75_0Node = $__custosStringTrie75_0Edges[$__custosStringTrie75_0Node][$__custosStringTrie75_0Byte];
            $__custosStringTrie75_0Match = $__custosStringTrie75_0Terminal[$__custosStringTrie75_0Node];
        }
        $out[] = $__custosStringTrie75_0Match;
    }
    unset($__custosStringTrie75_0Ok, $__custosStringTrie75_0Key, $__custosStringTrie75_0Value, $__custosStringTrie75_0Edges, $__custosStringTrie75_0Terminal, $__custosStringTrie75_0Node, $__custosStringTrie75_0Length, $__custosStringTrie75_0Position, $__custosStringTrie75_0Byte, $__custosStringTrie75_0Next, $__custosStringTrie75_0Match);
    return $out;
}
unset($__custosStringTrie75_0Ok, $__custosStringTrie75_0Key, $__custosStringTrie75_0Value, $__custosStringTrie75_0Edges, $__custosStringTrie75_0Terminal, $__custosStringTrie75_0Node, $__custosStringTrie75_0Length, $__custosStringTrie75_0Position, $__custosStringTrie75_0Byte, $__custosStringTrie75_0Next, $__custosStringTrie75_0Match);
$out=[];foreach($strings as $string){$found=false;foreach($suffixes as $suffix){if(str_ends_with($string,$suffix)){$found=true;break;}}$out[]=$found;}return $out;
}}
