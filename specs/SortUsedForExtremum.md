---
id: SortUsedForExtremum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForExtremum

## Summary

Find an extremum directly instead of sorting an array only to read its first value. A linear minimum or maximum scan replaces O(n log n) modeled sorting work with O(n) time and O(1) auxiliary space.

## Detection

The complete function has one ordinary array parameter and exactly two statements: a global sort or rsort call with that parameter as its sole positional argument, followed by a return of that array's element at integer index zero. The parameter has no default, reference or variadic binding, the function does not return by reference, and its parameter is not a superglobal. No explicit sort flags, named arguments, argument unpacking or reference arguments are accepted.

## Exceptions (no report)

- E1. Different function bodies, retained sorted arrays, other indexes, key-preserving sorts, custom comparators and unresolved or shadowed builtin calls are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the sort or rsort call.
- Severity: warning.
- Message: `Find the extremum directly: sorting only to read its first value can become O(n) time with O(1) auxiliary space.`

Here n is the array cardinality. The sorting comparison model assumes constant-cost integer comparisons.

## Fix

From PHP 8.0, offer an explicitly risky rewrite of the function body when there are no comments or ticks. For a nonempty ordinary array containing only integers, return its minimum after sort, or its maximum after rsort, without sorting. Referenced integer elements need no special case: the function sorts its own copy of the array, nothing else runs in between, and both forms read the same values. The scalar result is independent of the input keys.

An empty array or a noninteger value runs the original statements unchanged. This preserves empty-input warnings, comparisons of mixed values and unsupported object behavior. The rewrite introduces no variable in the function scope; the integer check runs in a short closure whose own parameter is the only name it uses. The quick-fix requires risky-fix opt-in because it changes allocation and evaluation timing.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function smallest(array $values)
{
    <warning descr="Find the extremum directly: sorting only to read its first value can become O(n) time with O(1) auxiliary space.">sort($values)</warning>;

    return $values[0];
}
```

```php
<?php

function smallest(array $values)
{
    if ($values === [] || \array_filter($values, static fn ($v) => !\is_int($v))) {
        sort($values);

        return $values[0];
    }

    return \min($values);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
