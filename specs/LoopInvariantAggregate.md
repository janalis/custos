---
id: LoopInvariantAggregate
group: Complexity
kind: semantic
needs: [names, types]
php: { min: "", max: "" }
---

# LoopInvariantAggregate

## Summary

Cache repeated array_sum, min or max evaluations when their integer array content remains invariant during the loop.

## Detection

A resolved global array_sum, min or max call with one ordinary positional local-variable argument is evaluated repeatedly in a loop body, condition or step. Its operand remains stable across all loop paths, headers and nested effects. Evaluations in that loop's own initializer or foreach iterable are not repeated. Integer arrays are established from native array construction with nonreference, nonspread entries and native integer values. min and max additionally require a proven nonempty array. Any element write or binding replacement invalidates content stability.

Unknown calls or aliases, reference exposure, dynamic local bindings, variable introspection, goto or labels, ticks, unsupported writes and uncertain effects establish no invariant proof. This rule does not replace counted loops with foreach and does not own count, sizeof, strlen or mb_strlen loop conditions.

Reference-returning callables are excluded, including generators that can expose local bindings between iterations. Files containing an explicit `__LINE__` constant are excluded because inserted cache setup changes line numbers.

## Exceptions (no report)

- E1. User-defined or unresolved callees, named or unpacked arguments, partial calls, properties and dynamic operands, unproven native types, changing inputs are excluded.
- E2. Unknown stability does not establish a finding.

## Report

- Range: the invariant function call.
- Severity: warning.
- Message: `Cache the invariant computation at its first use in this loop.`

Caching saves repeated evaluation work. It does not imply an asymptotic improvement for constant-time operations.

## Fix

On PHP 8.0 or later, offer an explicitly risky lazy cache. Initialize a fresh local to null immediately before the loop and replace the call with a coalescing assignment to that cache. All admitted builtins return nonnull values on supported inputs. Evaluate the original call only at its first actual evaluation point, preserving argument order, conditional execution, zero-iteration behavior and retry after an exception. Reset on each loop entry and unset the cache after normal completion. Preserve loop headers, iteration variables, break, continue and return behavior. Reject uses that could bind or mutate the cache by reference, scopes observing generated locals and uncertain control flow. Retaining cached strings or arrays can extend storage lifetime, so the quick-fix requires risky opt-in.

## Options

None.

## PHP versions

The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function compute(array $items)
{
    $data = [1, 2, 3];
    foreach ($items as $item) {
        $out[] = <warning descr="Cache the invariant computation at its first use in this loop.">array_sum($data)</warning>;
    }

    return $out;
}
```

```php
<?php

function compute(array $items)
{
    $data = [1, 2, 3];
    $__custosInvariant112 = null;
    foreach ($items as $item) {
        $out[] = ($__custosInvariant112 ??= array_sum($data));
    }
    unset($__custosInvariant112);

    return $out;
}
```

After the risky quick-fix:

```php
<?php

function compute(array $items)
{
    $data = [1, 2, 3];
    $__custosInvariant111 = null;
    foreach ($items as $item) {
        $out[] = ($__custosInvariant111 ??= array_sum($data));
    }
    unset($__custosInvariant111);

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
