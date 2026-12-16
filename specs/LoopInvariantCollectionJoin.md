---
id: LoopInvariantCollectionJoin
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantCollectionJoin

## Summary

Report direct native joining repeated over an unchanged collection of native strings. Reusing the joined result may avoid repeated entry and string-byte processing.

## Detection

Require a resolved global `implode` call with either one ordinary positional native string-array argument or two ordinary positional arguments consisting of a literal string separator followed by that array. Prove that the collection contents, keys, and order remain unchanged across a repeating loop. Recognize direct native calls only.

## Exceptions (no report)

- E1. Exclude unproven or mixed element types, mutations, reference exposure, unknown effects, unsupported arguments, helper forwarding, one-time or unreachable processing, and incomplete proof.

## Report

Report the consuming call:

> Avoid repeatedly joining an unchanged collection; reuse the joined result when valid.

Region work counts examined entries or string bytes and produced output where
applicable. Native fast paths may reduce work; no universal whole-function
quadratic bound is claimed.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function joined(array $items)
{
    $parts = ['alpha', 'beta'];
    foreach ($items as $item) {
        $text = <warning descr="Avoid repeatedly joining an unchanged collection; reuse the joined result when valid.">implode(',', $parts)</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
