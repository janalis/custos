<?php function anagrams(string $left,string $right){
    return \count_chars($left, 1) === \count_chars($right, 1);
}
