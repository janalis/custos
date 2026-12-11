---
id: RepeatedMembershipFilter
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedMembershipFilter

## Summary

Index membership once instead of scanning the right collection for every left value: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space.

## Detection

Recognize strict positional global membership filtering in a by-value foreach: a direct or negated membership condition appends the current element to a distinct output array. The haystack is a distinct local known to be an array whose visible loop uses do not modify it. Methods and closures, keys, additional loop statements, prologues, and suffixes are supported. Also recognize a direct `array_filter` call with a single-parameter arrow or single-return closure predicate consisting of strict membership or its negation. Needles may include expressions such as a method call on the callback argument.

## Exceptions (no report)

Exclude loose comparisons, custom functions, named or unpacked arguments, keyed output, reference iteration, visibly modified or aliased haystacks, and unrelated algorithms.

New region detection skips a haystack initialized by an immediately preceding literal array without unpacking: its search dimension is fixed by source size, so indexing does not establish an asymptotic gain. The original complete-function recognizer is retained.

## Report

- Range: the recognized membership call or the original complete filtering loop.
- Severity: warning.
- Message: `Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.`

The dimensions n and m count left and right entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8 or later, offer a risky predicate-only index when an unchanged unaliased local haystack is proven and holds a value on every path into the loop: written before it, bound by an enclosing loop, a parameter, or a closure capture. A documented type alone does not prove a value, and an undefined haystack would be read twice on the first evaluation. Retain the original loop, statements, output, duplicates, live iteration variables, and return behavior. Initialize a private cache before the loop and index only on the first executed membership operation, after evaluating its original needle exactly once. Unsupported haystack values, referenced cells, and unsupported needles use the original strict membership operation. Cached state contains only scalar keys and flags.

For a direct arrow or single-return closure callback, evaluate the original filter input first and capture the original haystack next. Build a private scalar index and retain the original callback's signature, static modifier, expression order, and per-element execution. The original `array_filter` retains keys and callback order. Free variables other than the callback argument and haystack prevent this callback fix. A block closure must capture exactly its haystack by value; retain that capture and add private scalar-state and matcher captures. Assignments, nested closures, reference parameters, dynamic locals, or a needle mentioning the haystack also prevent it. The captured binding must be initialized independently of its type annotation; an implicit arrow capture of an undefined variable must not gain an eager warning. Earlier unsets or dynamic scope changes prevent this callback fix. A predicate with direct local introspection, extraction, inclusion, or a dynamic function call has no callback fix. The callback factory releases its frame before the native filter starts invoking user code. The enclosing callable and its statements are preserved.

The original complete filtering function retains its guarded whole-function fix. Additional memory and input inspection require risky-fix opt-in. Proof failures keep diagnostics without fixes. Grouped region fixes retain suppressed or baselined membership operations and operations owned by another rule.

Files with explicit line-number constants have no membership quick-fix because generated lines would alter those values.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function matchingValues(array $left, array $right)
{
    $result = [];
    <warning descr="Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.">foreach ($left as $value) {
        if (in_array($value, $right, true)) {
            $result[] = $value;
        }
    }</warning>

    return $result;
}
```

```php
<?php

function matchingValues(array $left, array $right)
{
    foreach ($left as $__custosMembershipFilterKey => $__custosMembershipFilterValue) {
        if (
            (!\is_int($__custosMembershipFilterValue) && !\is_string($__custosMembershipFilterValue))
            || \ReflectionReference::fromArrayElement($left, $__custosMembershipFilterKey) !== null
        ) {
            unset(
                $__custosMembershipFilterSeen,
                $__custosMembershipFilterResult,
                $__custosMembershipFilterKey,
                $__custosMembershipFilterValue,
                $__custosMembershipFilterHash
            );
            $result = [];
            foreach ($left as $value) {
                if (in_array($value, $right, true)) {
                    $result[] = $value;
                }
            }

            return $result;
        }
    }
    $__custosMembershipFilterSeen = array();
    foreach ($right as $__custosMembershipFilterKey => $__custosMembershipFilterValue) {
        if (
            (!\is_int($__custosMembershipFilterValue) && !\is_string($__custosMembershipFilterValue))
            || \ReflectionReference::fromArrayElement($right, $__custosMembershipFilterKey) !== null
        ) {
            unset(
                $__custosMembershipFilterSeen,
                $__custosMembershipFilterResult,
                $__custosMembershipFilterKey,
                $__custosMembershipFilterValue,
                $__custosMembershipFilterHash
            );
            $result = [];
            foreach ($left as $value) {
                if (in_array($value, $right, true)) {
                    $result[] = $value;
                }
            }

            return $result;
        }
        $__custosMembershipFilterHash = (\is_int(
            $__custosMembershipFilterValue
        ) ? 'i:' : 's:').$__custosMembershipFilterValue;
        $__custosMembershipFilterSeen[$__custosMembershipFilterHash] = true;
    }
    $__custosMembershipFilterResult = array();
    foreach ($left as $__custosMembershipFilterValue) {
        $__custosMembershipFilterHash = (\is_int(
            $__custosMembershipFilterValue
        ) ? 'i:' : 's:').$__custosMembershipFilterValue;
        if (isset($__custosMembershipFilterSeen[$__custosMembershipFilterHash])) {
            $__custosMembershipFilterResult[] = $__custosMembershipFilterValue;
        }
    }

    return $__custosMembershipFilterResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
