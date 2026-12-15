---
id: RepeatedSortInLoop
group: Complexity
kind: semantic
needs: []
php: { min: "", max: "" }
---

# RepeatedSortInLoop

## Summary

Sort the unchanged array once: O(n*m*log(m)) repeated sorting can become O(n+m*log(m)); preserve the empty-loop behavior.

## Detection

A by-value foreach contains a resolved global sort, rsort, asort, arsort, ksort or krsort call with one ordinary array local argument. That variable differs from the iterable, key and value variables. Accept named functions, methods, closures and larger surrounding regions. Apart from the candidate sort itself, every loop path must preserve the operand contents; aliases, references, unknown effects and observable local environments prevent proof. Preserve other loop statements and result consumers.

## Exceptions (no report)

- E1. Exclude reference iteration, nonlocal operands, changes to the sorted collection, unresolved calls, unsupported effects, ticks and scope aliases.
- E2. A high estimate alone is insufficient.
- E3. By-reference generators can expose local arrays through yielded references, including yields before the recognized region; exclude these implicit aliases.
- E4. Files containing line-number magic constants are excluded because rewrites can change observed source lines outside the recognized region.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Sort the unchanged array once: O(n*m*log(m)) repeated sorting can become O(n+m*log(m)); preserve the empty-loop behavior.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

On PHP 8.0 or later, offer a risky local-region rewrite for value sorts. Key sorts remain diagnostic-only. Initialize a fresh private cache immediately before the loop. At the original call site, run the original call and keep its boolean return value; when the sorted array then holds only nonreferenced integer cells, store that result in the cache and reuse it at later executions without sorting again. For other values, execute the original call at every original call site. The cell check runs after the call, so a call that throws or fails leaves the cache empty, and sorting moves cells without changing their types or reference state. Parenthesize the rewritten expression unless the call is a statement of its own. Empty loops and untaken branches never evaluate the sort. Preserve the exact original resolved call, prologue, suffix, iterable, other loop work and local live-out values. Do not replay the enclosing body. Reject scopes where generated locals or temporary references can be observed.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function ordered(array $xs, array $ys)
{
    foreach ($xs as $x) {
        <warning descr="Sort the unchanged array once: O(n*m*log(m)) repeated sorting can become O(n+m*log(m)); preserve the empty-loop behavior.">sort($ys)</warning>;
    }

    return $ys;
}
```

```php
<?php

function ordered(array $xs, array $ys)
{
    $__custosCache = null;
    foreach ($xs as $x) {
        $__custosCache ?? (($__custosResult = sort($ys)) && !\array_filter(
            \array_keys($ys),
            static fn ($k) => !\is_int($ys[$k]) || \ReflectionReference::fromArrayElement($ys, $k)
        ) ? $__custosCache = $__custosResult : $__custosResult);
    }

    return $ys;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
