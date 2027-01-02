<?php
function totals(array $q, array $k, $repo, int $id): array
{
    $q[array_shift($k)] = $q[array_shift($k)] + 5; // takes two keys
    $repo->find($id)->hits = $repo->find($id)->hits + 1;
    $q[$id] += 1;
    return $q;
}
