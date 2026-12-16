---
id: RepeatedIntervalExistenceScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalExistenceScan

## Summary

Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.

## Detection

Two ordinary array parameters contain values and queries. Initialize an empty output list. For each query initialize a flag to false. Scan values; when value is greater than or equal to query element zero and less than or equal to query element one, set the flag true and break. Append the flag and return the output list. Require exact whole-function bodies, distinct ordinary locals, by-value loops without key bindings, ordinary array parameters without defaults or references, and no alternative branches or extra work. Exclude superglobals.

## Exceptions (no report)

- E1. Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.`

## Fix

None. For integer values and two-element integer queries held without references, copy the values into a list and sort it once, then for each query binary-search the first value not below the lower bound and check that it does not exceed the upper bound; reversed intervals answer false. This takes O(n*log(n)+q*log(n)) time and O(n) extra memory, and pays off when there are many queries. The rewrite is left to the developer because a safe automatic version would have to validate both arrays and keep the original loops as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function intervals(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = false;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count = true;
                break;
            }
        }
        $result[] = $count;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
