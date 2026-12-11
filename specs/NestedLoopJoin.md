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

Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded. A high complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

Offer an explicitly risky whole-function rewrite only for a function with ordinary, nonreference parameters and exactly the recognized algorithm followed by its result return. No comments or ticks are allowed. The rewrite uses private local variables, validates ordinary arrays and integer or string values, and falls back to the original algorithm for unsupported values. Type-prefixed index keys preserve strict comparisons. Membership and sort rewrites require exactly two parameters, collection first and searched or sorted array second. Duplicate search requires one collection parameter and a final false return. Join rewrites require two collection parameters, a fresh empty output array before the loops, and a return of that array afterward. Iteration variables must not overwrite source collections or other row variables. Additional memory and eager input inspection require risky-fix opt-in. Release all generated temporary references before running the fallback so object destruction keeps its original order. Fast paths accept only scalar values; join rows with nonscalar fields use the fallback. Duplicate search retains its boolean result; membership search retains its boolean result; joins retain all duplicate matches and their original order. Sorting retains the unchanged result when the outer collection is empty.

Functions referencing superglobals have no quick-fix because their iteration cells can be externally aliased.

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

```php
<?php

function pairs(array $xs, array $ys)
{
    if (!\is_array($xs) || !\is_array($ys)) {
        unset(
            $__custosComplexitySeen,
            $__custosComplexityKey,
            $__custosComplexityValue,
            $__custosComplexityBuckets,
            $__custosComplexityRow,
            $__custosComplexityResult,
            $__custosComplexityLeft,
            $__custosComplexityRight,
            $__custosComplexityField,
            $__custosComplexityProbe
        );
        $out = [];
        foreach ($xs as $x) {
            foreach ($ys as $y) {
                if ($x['id'] === $y['ref']) {
                    $out[] = [$x, $y];
                }
            }
        }

        return $out;
    }
    $__custosComplexityBuckets = array();
    foreach ($ys as $__custosComplexityRow) {
        if (
            !\is_array($__custosComplexityRow)
            || !\array_key_exists('ref', $__custosComplexityRow)
            || (!\is_int($__custosComplexityRow['ref']) && !\is_string($__custosComplexityRow['ref']))
        ) {
            unset(
                $__custosComplexitySeen,
                $__custosComplexityKey,
                $__custosComplexityValue,
                $__custosComplexityBuckets,
                $__custosComplexityRow,
                $__custosComplexityResult,
                $__custosComplexityLeft,
                $__custosComplexityRight,
                $__custosComplexityField,
                $__custosComplexityProbe
            );
            $out = [];
            foreach ($xs as $x) {
                foreach ($ys as $y) {
                    if ($x['id'] === $y['ref']) {
                        $out[] = [$x, $y];
                    }
                }
            }

            return $out;
        }
        foreach ($__custosComplexityRow as $__custosComplexityField) {
            if (!\is_scalar($__custosComplexityField) && $__custosComplexityField !== null) {
                unset(
                    $__custosComplexitySeen,
                    $__custosComplexityKey,
                    $__custosComplexityValue,
                    $__custosComplexityBuckets,
                    $__custosComplexityRow,
                    $__custosComplexityResult,
                    $__custosComplexityLeft,
                    $__custosComplexityRight,
                    $__custosComplexityField,
                    $__custosComplexityProbe
                );
                $out = [];
                foreach ($xs as $x) {
                    foreach ($ys as $y) {
                        if ($x['id'] === $y['ref']) {
                            $out[] = [$x, $y];
                        }
                    }
                }

                return $out;
            }
        }
        $__custosComplexityKey = (\is_int($__custosComplexityRow['ref']) ? 'i:' : 's:').$__custosComplexityRow['ref'];
        $__custosComplexityBuckets[$__custosComplexityKey][] = $__custosComplexityRow;
    }
    $__custosComplexityResult = array();
    foreach ($xs as $__custosComplexityLeft) {
        if (
            !\is_array($__custosComplexityLeft)
            || !\array_key_exists('id', $__custosComplexityLeft)
            || (!\is_int($__custosComplexityLeft['id']) && !\is_string($__custosComplexityLeft['id']))
        ) {
            unset(
                $__custosComplexitySeen,
                $__custosComplexityKey,
                $__custosComplexityValue,
                $__custosComplexityBuckets,
                $__custosComplexityRow,
                $__custosComplexityResult,
                $__custosComplexityLeft,
                $__custosComplexityRight,
                $__custosComplexityField,
                $__custosComplexityProbe
            );
            $out = [];
            foreach ($xs as $x) {
                foreach ($ys as $y) {
                    if ($x['id'] === $y['ref']) {
                        $out[] = [$x, $y];
                    }
                }
            }

            return $out;
        }
        foreach ($__custosComplexityLeft as $__custosComplexityField) {
            if (!\is_scalar($__custosComplexityField) && $__custosComplexityField !== null) {
                unset(
                    $__custosComplexitySeen,
                    $__custosComplexityKey,
                    $__custosComplexityValue,
                    $__custosComplexityBuckets,
                    $__custosComplexityRow,
                    $__custosComplexityResult,
                    $__custosComplexityLeft,
                    $__custosComplexityRight,
                    $__custosComplexityField,
                    $__custosComplexityProbe
                );
                $out = [];
                foreach ($xs as $x) {
                    foreach ($ys as $y) {
                        if ($x['id'] === $y['ref']) {
                            $out[] = [$x, $y];
                        }
                    }
                }

                return $out;
            }
        }
        $__custosComplexityKey = (\is_int($__custosComplexityLeft['id']) ? 'i:' : 's:').$__custosComplexityLeft['id'];
        if (isset($__custosComplexityBuckets[$__custosComplexityKey])) {
            foreach ($__custosComplexityBuckets[$__custosComplexityKey] as $__custosComplexityRight) {
                $__custosComplexityResult[] = array($__custosComplexityLeft, $__custosComplexityRight);
            }
        }
    }

    return $__custosComplexityResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
