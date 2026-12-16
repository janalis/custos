---
id: GrowingCollectionAggregate
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionAggregate

## Summary

Report repeated native aggregation of an integer collection that retains
loop-carried append growth. The modeled region work follows the sum of the
collection sizes visited by the aggregate calls. No whole-function quadratic
bound or equivalent incremental calculation is assumed.

## Detection

Require a proven native array with native integer elements, retained append
growth across an actual loop backedge, and a resolved global `array_sum`,
`array_product`, `min`, or `max` consuming that same collection. The call has
exactly one ordinary positional array argument. `min` and `max` also require
proof that the collection is nonempty at the call.

Ordinary by-value aliases, constant array-key paths, and uniquely resolved
forwarding helpers may preserve the collection's identity and element proof.
Element proofs must survive every relevant append and write; an unknown,
floating-point, string, object, reference, or mixed element cannot establish an
integer collection. Fresh state, resets, and exclusions must not be mistaken
for retained growth.

## Exceptions (no report)

- E1. Do not report a one-time aggregate outside a repeating loop; fresh or reset state each iteration; fixed-key replacement without growth; a fixed-size outer container whose child alone grows; unproven element types; ambiguous helper dispatch; unknown reference effects; unsupported argument bindings; or incomplete analysis.
- E2. Do not emit conditional informational findings.

## Report

Report the processing call:

> Avoid repeatedly aggregating a growing collection; maintain an incremental result when valid.

The modeled work is the sum of visited collection cardinalities. Integer
overflow and floating-point results do not justify an automatic rewrite.

## Fix

None. Overflow, intermediate results, and order-sensitive calculations can make
an incremental replacement observably different.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function totals(array $items)
{
    $values = [];
    foreach ($items as $item) {
        if (is_int($item)) {
            $values[] = $item;
            echo <warning descr="Avoid repeatedly aggregating a growing collection; maintain an incremental result when valid.">array_sum($values)</warning>;
        }
    }
}
```

```php
function independentTotals(array $items)
{
    foreach ($items as $item) {
        if (is_int($item)) {
            $values = [$item];
            echo array_sum($values);
        }
    }
}
```

The second example creates a fresh collection for each result.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
