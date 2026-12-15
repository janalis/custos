---
id: RepeatedMembershipScan
group: Complexity
kind: semantic
needs: []
php: { min: "", max: "" }
---

# RepeatedMembershipScan

## Summary

Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.

## Detection

A strict positional global `in_array` call appears in a by-value `foreach` body. Its haystack is a distinct local known to be an array, whose visible loop uses do not modify it. The needle may be an expression, including a method call. Functions, methods, and closures are eligible, with ordinary statements before, inside, and after the loop. Surrounding statements, match branches, iteration keys, and return values are retained.

## Exceptions (no report)

- E1. Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded.
- E2. A high complexity estimate alone does not establish an optimization opportunity.
- E3. Detection skips a haystack initialized by an immediately preceding literal array without unpacking: its search dimension is fixed by source size, so indexing does not establish an asymptotic gain.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

No quick-fix. Before the loop, build an index array whose keys are the haystack values, then replace each strict in_array call with an isset lookup, for expected O(n+m) time and O(m) extra memory. Array keys only stand in for strict comparison when every haystack value and needle is an integer or a string, and the key needs a type prefix so that 1 and "1" stay distinct. Checking those types at runtime, building the index lazily and falling back to in_array otherwise would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function overlaps(array $xs, array $ys)
{
    foreach ($xs as $x) {
        if (<warning descr="Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.">in_array($x, $ys, true)</warning>) {
            return true;
        }
    }

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
