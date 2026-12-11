---
id: SortUsedForMultisetComparison
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForMultisetComparison

## Summary

Compare integer frequencies instead of sorting both arrays: O(n*log(n)+m*log(m)) sorting can become expected O(n+m) time with O(n) auxiliary space.

## Detection

A function with two distinct ordinary array parameters sorts its first parameter and then its second parameter exactly once using the same builtin sort or rsort direction, then returns strict identity between those two arrays in either operand order. Each sort uses one ordinary positional argument. There is no other work. Exclude default, variadic and reference parameters, comments, ticks and superglobals. Strict-types declarations are allowed.

## Exceptions (no report)

Exclude mixed sort directions, different comparison operators, custom sorting functions, named or unpacked arguments, extra statements and unrecognized comparisons.

## Report

- Range: the first sort call.
- Severity: warning.
- Message: `Compare integer frequencies: sorting both arrays can become expected O(n+m) time with O(n) auxiliary space; preserve duplicate multiplicities.`

The dimensions n and m count array entries. Integer hash access uses expected unit-cost indexing.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite accepting only nonreferenced integer elements in both arrays. Fully validate both arrays before returning false for unequal lengths or missing frequencies. Count each integer from the first array, then consume one occurrence for every entry of the second. Return true only when the multisets have equal multiplicities. Original array keys do not affect the result because both original sort calls reindex their arrays. Preserve caller inputs and their internal pointers. For unsupported input, release all generated temporary references before executing the original body. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function sameValues(array $left, array $right)
{
    <warning descr="Compare integer frequencies: sorting both arrays can become expected O(n+m) time with O(n) auxiliary space; preserve duplicate multiplicities.">sort($left)</warning>;
    sort($right);

    return $left === $right;
}
```

```php
<?php

function sameValues(array $left, array $right)
{
    foreach ($left as $__custosMultisetKey => $__custosMultisetValue) {
        if (
            !\is_int($__custosMultisetValue)
            || \ReflectionReference::fromArrayElement($left, $__custosMultisetKey) !== null
        ) {
            unset($__custosMultisetCounts, $__custosMultisetKey, $__custosMultisetValue);
            sort($left);
            sort($right);

            return $left === $right;
        }
    }
    foreach ($right as $__custosMultisetKey => $__custosMultisetValue) {
        if (
            !\is_int($__custosMultisetValue)
            || \ReflectionReference::fromArrayElement($right, $__custosMultisetKey) !== null
        ) {
            unset($__custosMultisetCounts, $__custosMultisetKey, $__custosMultisetValue);
            sort($left);
            sort($right);

            return $left === $right;
        }
    }
    if (\count($left) !== \count($right)) {
        return false;
    }
    $__custosMultisetCounts = array();
    foreach ($left as $__custosMultisetValue) {
        $__custosMultisetCounts[$__custosMultisetValue] = isset(
            $__custosMultisetCounts[$__custosMultisetValue]
        ) ? $__custosMultisetCounts[$__custosMultisetValue] + 1 : 1;
    }
    foreach ($right as $__custosMultisetValue) {
        if (
            !isset($__custosMultisetCounts[$__custosMultisetValue])
            || $__custosMultisetCounts[$__custosMultisetValue] === 0
        ) {
            return false;
        }
        --$__custosMultisetCounts[$__custosMultisetValue];
    }

    return true;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
