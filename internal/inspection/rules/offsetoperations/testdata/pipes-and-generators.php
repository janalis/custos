<?php
function numericValues() { yield 1; }
function arrayValues() { yield ['name' => 'a']; }
function pipeAndGeneratorOffsets() {
    $length = 'abc' |> strlen(...);
    <error descr="Remove the offset access on '$length': its types (int) do not support it.">$length[0]</error>;
    foreach (numericValues() as $number) {
        <error descr="Remove the offset access on '$number': its types (int) do not support it.">$number[0]</error>;
    }
    foreach (arrayValues() as $row) {
        echo $row['name'];
    }
}
