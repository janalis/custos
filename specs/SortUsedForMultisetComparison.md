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

- E1. Exclude mixed sort directions, different comparison operators, custom sorting functions, named or unpacked arguments, extra statements and unrecognized comparisons.

## Report

- Range: the first sort call.
- Severity: warning.
- Message: `Compare integer frequencies: sorting both arrays can become expected O(n+m) time with O(n) auxiliary space; preserve duplicate multiplicities.`

The dimensions n and m count array entries. Integer hash access uses expected unit-cost indexing.

## Fix

None. Comparing lengths first, then counting each value of the first array in a hash map and consuming one count per value of the second, answers the same question in expected linear time with linear extra memory. It holds when both arrays contain only integers, since sorting compares other types with loose rules that a frequency map does not reproduce. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Reporting has no version restriction.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
