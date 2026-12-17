<?php
function measuredLength(string $text): int { return strlen($text); }

final class CountStore implements ArrayAccess {
    public function offsetExists(mixed $offset): bool { return true; }
    public function offsetGet(mixed $offset): int { return 7; }
    public function offsetSet(mixed $offset, mixed $value): void {}
    public function offsetUnset(mixed $offset): void {}
}

final class RowStore implements ArrayAccess {
    public function offsetExists(mixed $offset): bool { return true; }
    public function offsetGet(mixed $offset): array { return ['title' => 'sample']; }
    public function offsetSet(mixed $offset, mixed $value): void {}
    public function offsetUnset(mixed $offset): void {}
}

function inspectRetrievedValues($unknownCallback, $unknownStore) {
    $measure = measuredLength(...);
    $size = $measure('sample');
    <error descr="Remove the offset access on '$size': its types (int) do not support it.">$size[0]</error>;

    $builtin = strlen(...);
    $builtinSize = $builtin('sample');
    <error descr="Remove the offset access on '$builtinSize': its types (int) do not support it.">$builtinSize[0]</error>;

    $counts = new CountStore();
    $count = $counts['total'];
    <error descr="Remove the offset access on '$count': its types (int) do not support it.">$count[0]</error>;

    $rows = new RowStore();
    $row = $rows['first'];
    echo $row['title'];

    $unknown = $unknownCallback();
    echo $unknown[0];
    $unknownEntry = $unknownStore['first'];
    echo $unknownEntry[0];
}
