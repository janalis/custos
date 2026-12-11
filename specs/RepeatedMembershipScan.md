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

Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded. A high complexity estimate alone does not establish an optimization opportunity.

New region detection skips a haystack initialized by an immediately preceding literal array without unpacking: its search dimension is fixed by source size, so indexing does not establish an asymptotic gain. The original complete-function recognizer is retained.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

PHP 8 and later may offer a risky predicate-only replacement when the haystack is proven unchanged and unaliased throughout the loop and holds a value on every path into it: written before the loop, bound by an enclosing loop, a parameter, or a closure capture. A documented type alone does not prove a value, and an undefined haystack would be read twice on the first evaluation. Initialize a private cache before the loop, build it lazily at the first membership evaluation, and release private locals on normal loop exit. Evaluate the original needle exactly once and before reading or indexing the haystack. Retain the original loop and all its statements, live iteration variables, prologue, and suffix. Group independent certified membership sites owned by this rule in the same loop into one atomic fix with distinct private caches. Leave suppressed or baselined sites and sites owned by disabled rules unchanged.

The cache contains only integer or string index keys and an eligibility flag. Referenced cells, objects, arrays, and other unsupported haystack values disable indexing; each evaluation then delegates to the original strict membership operation using the current haystack. Unsupported needle types also delegate. No haystack or object cell is retained in the cached state. A conservative proof failure leaves the diagnostic without a fix. Scope aliases, dynamic variable access, local introspection, ticks, and uncertain writes prevent the region fix.

The original complete boolean-search function also supports its guarded whole-function rewrite. Both forms require risky-fix opt-in for additional memory and input inspection. Conditional fallback loops are excluded from detection.

Files with explicit line-number constants have no membership quick-fix because generated lines would alter those values.

## Options

None.

## PHP versions

Diagnostics and the complete-function quick-fix have no PHP-version restriction. The quick-fix for membership calls within a larger loop requires PHP 8.0 or later.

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

```php
<?php

function overlaps(array $xs, array $ys)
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
        foreach ($xs as $x) {
            if (in_array($x, $ys, true)) {
                return true;
            }
        }

        return false;
    }
    $__custosComplexitySeen = array();
    foreach ($ys as $__custosComplexityValue) {
        if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {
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
            foreach ($xs as $x) {
                if (in_array($x, $ys, true)) {
                    return true;
                }
            }

            return false;
        }
        $__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:').$__custosComplexityValue;
        $__custosComplexitySeen[$__custosComplexityKey] = true;
    }
    foreach ($xs as $__custosComplexityValue) {
        if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {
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
            foreach ($xs as $x) {
                if (in_array($x, $ys, true)) {
                    return true;
                }
            }

            return false;
        }
        $__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:').$__custosComplexityValue;
        if (isset($__custosComplexitySeen[$__custosComplexityKey])) {
            return true;
        }
    }

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
