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

Unrecognized algorithm shapes, loops inside conditional branches, reference iteration, loose comparisons and changed collections are excluded. A high complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.`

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

```php
<?php

function duplicates(array $xs)
{
    if (!\is_array($xs)) {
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
        foreach ($xs as $i => $x) {
            foreach ($xs as $j => $y) {
                if ($i !== $j && $x === $y) {
                    return true;
                }
            }
        }

        return false;
    }
    $__custosComplexitySeen = array();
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
            foreach ($xs as $i => $x) {
                foreach ($xs as $j => $y) {
                    if ($i !== $j && $x === $y) {
                        return true;
                    }
                }
            }

            return false;
        }
        $__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:').$__custosComplexityValue;
        if (isset($__custosComplexitySeen[$__custosComplexityKey])) {
            return true;
        }
        $__custosComplexitySeen[$__custosComplexityKey] = true;
    }

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
