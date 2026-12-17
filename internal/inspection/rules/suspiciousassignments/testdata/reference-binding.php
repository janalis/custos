<?php
function build(array &$byKey, ?string $key, array $data): array
{
    if (null !== $key) {
        $output = &$byKey[$key];
    }
    $output = $data;

    if ($key === 'x') {
        $copy = $data;
    }
    <error descr="Check for a missing 'else': $copy is overwritten right after the 'if'.">$copy = []</error>;

    return [$output, $copy];
}
