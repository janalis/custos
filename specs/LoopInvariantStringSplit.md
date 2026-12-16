---
id: LoopInvariantStringSplit
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantStringSplit

## Summary

Report repeated native splitting of unchanged native string input inside a
loop. Reusing a result may avoid repeated input processing and array creation.
This diagnostic does not assume the call executes when the loop has no
iterations, and provides no eager-hoisting quick-fix.

## Detection

Require a direct resolved global `explode` or `str_split` call in a repeating
loop and proof that its native string input stays unchanged across that loop.
The input must not be rebound, modified through an alias, exposed by reference,
or passed to an unresolved mutation-capable operation.

For `explode`, require a nonempty literal native string separator followed by
the input, optionally followed by a literal integer limit. For `str_split`,
require the input alone or a positive literal integer chunk length. Arguments
must be ordinary positional arguments. Helpers forwarding a split operation
are outside the first version's scope.

## Exceptions (no report)

- E1. Exclude changing input, unproven string types, growing strings, reference uncertainty, unknown calls that may mutate the input, unsupported separators or limits, invalid chunk lengths, named or unpacked arguments, one-time processing, and incomplete analysis.
- E2. Do not emit conditional informational findings.

## Report

Report the split call:

> Avoid repeatedly splitting unchanged input; reuse the split result when valid.

The modeled region counts repeated input processing and materialized entries.
Optional limits and chunk sizes affect the result size. Reuse is conditional
on preserving evaluation timing and the lifetime of the produced array.

## Fix

None. Eager evaluation can change zero-iteration behavior, errors, and retained
memory; an application-specific rewrite must preserve those properties.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function parsedRows(string $text, array $items)
{
    foreach ($items as $item) {
        $parts = <warning descr="Avoid repeatedly splitting unchanged input; reuse the split result when valid.">explode(',', $text)</warning>;
        echo count($parts);
    }
}
```

```php
function changingRows(string $text, array $items)
{
    foreach ($items as $item) {
        $text .= 'x';
        echo count(explode(',', $text));
    }
}
```

The second example changes the source and cannot reuse one invariant result.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
