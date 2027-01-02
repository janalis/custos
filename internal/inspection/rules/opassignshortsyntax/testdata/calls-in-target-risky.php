<?php
function totals(array $q, array $k, $repo, int $id): array
{
    <weak_warning descr="Use the compound form '$q[array_shift($k)] += 5'.">$q[array_shift($k)] = $q[array_shift($k)] + 5</weak_warning>; // takes two keys
    <weak_warning descr="Use the compound form '$repo->find($id)->hits += 1'.">$repo->find($id)->hits = $repo->find($id)->hits + 1</weak_warning>;
    <weak_warning descr="Use the compound form '$q[$id] += 1'.">$q[$id] = $q[$id] + 1</weak_warning>;
    return $q;
}
