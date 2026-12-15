---
id: QuadraticDuplicateSearch
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# QuadraticDuplicateSearch

## Summary

Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.

## Detection

Two by-value foreach loops traverse the same collection with distinct key and value variables. The inner body only returns true when the outer key is strictly different from the inner key and the outer value is strictly identical to the inner value, in that order. Either comparison may name its two variables in either order.

## Exceptions (no report)

- E1. Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded.
- E2. A high complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

No quick-fix. A single pass can record each value in a seen-set array keyed by the value and return true as soon as a value is already present, for expected O(n) time and O(n) extra memory. Array keys only stand in for strict comparison when every value is an integer or a string, and the key needs a type prefix so that 1 and "1" stay distinct. Validating that at runtime and keeping the nested loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function duplicates(array $xs)
{
    <warning descr="Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.">foreach ($xs as $i => $x) {
        foreach ($xs as $j => $y) {
            if ($i !== $j && $x === $y) {
                return true;
            }
        }
    }</warning>

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
