---
id: NestedLoopJoin
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# NestedLoopJoin

## Summary

Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.

## Detection

Two by-value foreach loops traverse distinct variable collections with distinct value variables. The inner body compares two literal string fields using strict identity. The two fields may be written in either order. When equal, it appends exactly the outer and inner rows as a two-element list to a separate local output array. There are no alternative branches.

## Exceptions (no report)

- E1. Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded.
- E2. A high complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

No quick-fix. When the joined fields hold integers or strings, a hand-written version can first group the inner rows into buckets keyed by their field, keeping integers and numeric strings apart (for example by prefixing the key with its type), then append, for each outer row, every row of its bucket in the original order. That takes expected O(n+m+k) time with O(m) extra memory and keeps every match. It is left to the developer because a safe automatic rewrite, which must validate every row and keep the original loops for other values, would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function pairs(array $xs, array $ys)
{
    $out = [];
    <warning descr="Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.">foreach ($xs as $x) {
        foreach ($ys as $y) {
            if ($x['id'] === $y['ref']) {
                $out[] = [$x, $y];
            }
        }
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
