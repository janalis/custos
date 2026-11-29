<?php function suffix_count(array $strings,array $suffixes){
$__custosStringTrie59_0Ok = \count($strings) >= 2 && \count($suffixes) >= 2;
if ($__custosStringTrie59_0Ok) {
    foreach ($strings as $__custosStringTrie59_0Key => $__custosStringTrie59_0Value) {
        if (!\is_string($__custosStringTrie59_0Value) || \ReflectionReference::fromArrayElement($strings, $__custosStringTrie59_0Key) !== null) {$__custosStringTrie59_0Ok = false; break;}
    }
    unset($__custosStringTrie59_0Key, $__custosStringTrie59_0Value);
}
if ($__custosStringTrie59_0Ok) {
    foreach ($suffixes as $__custosStringTrie59_0Key => $__custosStringTrie59_0Value) {
        if (!\is_string($__custosStringTrie59_0Value) || \ReflectionReference::fromArrayElement($suffixes, $__custosStringTrie59_0Key) !== null) {$__custosStringTrie59_0Ok = false; break;}
    }
    unset($__custosStringTrie59_0Key, $__custosStringTrie59_0Value);
}
if ($__custosStringTrie59_0Ok) {
    $__custosStringTrie59_0Edges = array(array());
    $__custosStringTrie59_0Terminal = array(0);
    foreach ($suffixes as $__custosStringTrie59_0Value) {
        $__custosStringTrie59_0Node = 0;
        $__custosStringTrie59_0Length = \strlen($__custosStringTrie59_0Value);
        for ($__custosStringTrie59_0Position = $__custosStringTrie59_0Length - 1; $__custosStringTrie59_0Position >= 0; $__custosStringTrie59_0Position--) {
            $__custosStringTrie59_0Byte = \ord($__custosStringTrie59_0Value[$__custosStringTrie59_0Position]);
            if (!isset($__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte])) {
                $__custosStringTrie59_0Next = \count($__custosStringTrie59_0Edges);
                $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte] = $__custosStringTrie59_0Next;
                $__custosStringTrie59_0Edges[] = array();
                $__custosStringTrie59_0Terminal[] = 0;
            }
            $__custosStringTrie59_0Node = $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte];
        }
        $__custosStringTrie59_0Terminal[$__custosStringTrie59_0Node]++;
    }
    $out = array();
    foreach ($strings as $__custosStringTrie59_0Value) {
        $__custosStringTrie59_0Node = 0;
        $__custosStringTrie59_0Match = $__custosStringTrie59_0Terminal[0];
        $__custosStringTrie59_0Length = \strlen($__custosStringTrie59_0Value);
        for ($__custosStringTrie59_0Position = $__custosStringTrie59_0Length - 1; $__custosStringTrie59_0Position >= 0; $__custosStringTrie59_0Position--) {
            $__custosStringTrie59_0Byte = \ord($__custosStringTrie59_0Value[$__custosStringTrie59_0Position]);
            if (!isset($__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte])) {break;}
            $__custosStringTrie59_0Node = $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte];
            $__custosStringTrie59_0Match += $__custosStringTrie59_0Terminal[$__custosStringTrie59_0Node];
        }
        $out[] = $__custosStringTrie59_0Match;
    }
    unset($__custosStringTrie59_0Ok, $__custosStringTrie59_0Key, $__custosStringTrie59_0Value, $__custosStringTrie59_0Edges, $__custosStringTrie59_0Terminal, $__custosStringTrie59_0Node, $__custosStringTrie59_0Length, $__custosStringTrie59_0Position, $__custosStringTrie59_0Byte, $__custosStringTrie59_0Next, $__custosStringTrie59_0Match);
    return $out;
}
unset($__custosStringTrie59_0Ok, $__custosStringTrie59_0Key, $__custosStringTrie59_0Value, $__custosStringTrie59_0Edges, $__custosStringTrie59_0Terminal, $__custosStringTrie59_0Node, $__custosStringTrie59_0Length, $__custosStringTrie59_0Position, $__custosStringTrie59_0Byte, $__custosStringTrie59_0Next, $__custosStringTrie59_0Match);
$out=[];foreach($strings as $string){$found=0;foreach($suffixes as $suffix){if(str_ends_with($string,$suffix)){$found++;}}$out[]=$found;}return $out;
}
