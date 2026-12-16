---
id: GrowingCollectionDeduplication
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionDeduplication

## Summary

Report repeated native string deduplication of a collection retaining
loop-carried append growth. The modeled region counts visited collection
entries and processed string bytes across calls. Implementation-dependent deduplication overhead and
unrelated work remain unknown.

## Detection

Require a proven native array of native strings, retained append growth across
an actual loop backedge, and a resolved global `array_unique` consuming the same
collection. Accept one ordinary positional array argument or an explicit
resolved `SORT_STRING` mode. Preserve ordinary by-value aliases, constant
array-key paths, and uniquely resolved forwarding helpers only when their
retained-growth and native-element proofs hold.

The deduplicated result must not be written back to the growing source or a
path that removes its retained accumulation. Repeated deduplication whose
result replaces the accumulator can bound that accumulator's size and does
not qualify for this rule.

## Exceptions (no report)

- E1. Exclude writeback, fresh or reset state, fixed-key replacement without growth, one-time processing, a fixed-size outer container with a growing child, unknown or mixed elements, unknown reference effects, ambiguous dispatch, unsupported comparison modes, named or unpacked arguments, and incomplete analysis.
- E2. Emit no conditional informational findings.

## Report

Report the deduplication call:

> Avoid repeatedly deduplicating a growing collection; maintain membership incrementally when valid.

The cost model counts visited entries and processed string bytes across calls.
Additional deduplication overhead depends on the PHP implementation and remains
unknown. No universal whole-function quadratic bound is asserted.

## Fix

None. PHP string comparisons, key retention, and observable intermediate
results require an application-specific replacement.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

PHP 5.3 and later. Only default string comparison and `SORT_STRING` are in scope.

## Examples

```php
function distinctPrefixes(array $items)
{
    $values = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            echo count(<warning descr="Avoid repeatedly deduplicating a growing collection; maintain membership incrementally when valid.">array_unique($values)</warning>);
        }
    }
}
```

```php
function compactDuringCollection(array $items)
{
    $values = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            $values = array_unique($values);
        }
    }
}
```

The second example replaces the accumulator, so retained growth is unproven.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
