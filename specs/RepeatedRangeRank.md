---
id: RepeatedRangeRank
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeRank

## Summary

Answer repeated slice rank queries with an offline value sweep. Repeated slice scanning can become O((n+q) log(n+q)) time with O(n+q) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has ordinary values-array and queries-array parameters. Its three statements initialize an empty result array, traverse queries by value without a key binding, and return the result.

Each query initializes a distinct counter to decimal zero, then traverses the resolved global array_slice of values, query index zero, and query index one. The slice loop has no key binding or reference iteration. Its only statement increments the counter when the current value is strictly less than query index two. Append the counter after the slice loop. Indexes use ordinary square brackets and decimal integer offsets. Alternatively, materialize the slice in a distinct local and then traverse that local. The counter initialization and slice assignment may appear in either order, immediately before the slice loop. The local has no other use. All algorithm variable roles are distinct ordinary cells (six for direct slicing, seven when materialized).

Exclude references, defaults, variadics, reference returns, superglobals, the reserved this variable, alternative branches, changed conditions, and extra work. Closure captures cannot refer to algorithm roles or use references. The slice call has exactly three ordinary positional arguments without unpacking or reference syntax.

## Exceptions (no report)

- E1. Exclude other bodies, custom slicing functions, nonstrict comparisons, altered argument roles, keyed output, and changed slice arguments.
- E2. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.`

Here n counts input values and q counts queries. This bound concerns repeated work and does not promise every short-slice workload is faster.

## Fix

None. Answering all queries offline gives O((n+q) log(n+q)) time with linear extra memory: sort the values with their positions and the queries by threshold, mark positions in a Fenwick tree as values fall below the current threshold, and count each slice as the difference of two prefix sums, restoring the original query order at the end. It holds for integer values and integer query triples with nonnegative offsets and lengths, and needs at least as many queries as values to pay off. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Diagnostics have no restriction.

## Examples

```php
<?php

function range_ranks(array $values, array $queries)
{
    $out = [];
    <warning descr="Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value < $query[2]) {
                ++$count;
            }
        }
        $out[] = $count;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
