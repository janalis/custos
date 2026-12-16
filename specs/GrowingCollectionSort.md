---
id: GrowingCollectionSort
group: Complexity
kind: semantic
needs: [names, flow]
php: { min: "", max: "" }
---

# GrowingCollectionSort

## Summary

Report native sorting repeated over a collection that retains loop-carried
append growth. Under a unit-cost comparison model the accumulated work follows
the sum of `m_i log(max(2, m_i))`, where `m_i` is the retained collection size at each
sort. This is not a universal whole-function quadratic bound.

## Detection

Require a proven native collection, append growth carried between loop
iterations, and repeated processing of the same retained collection path.
Ordinary by-value copies and constant array-key paths may connect growth to a
sort. Uniquely resolved forwarding helpers may preserve the connection.

Recognize global native `sort`, `rsort`, `asort`, `arsort`, `ksort`, and `krsort`
with ordinary positional arguments and default or explicitly regular/numeric
comparison modes. These operations preserve collection cardinality and have no
user-provided comparator. Comparator-based sorts are outside scope. Element
comparison cost remains an explicit modeling assumption.

## Exceptions (no report)

- E1. Do not report fresh-per-iteration state, whole-state reset, fixed-key replacement, known unreachable growth, one-time sorting outside the loop, removed growth paths, or sorting an outer fixed-size container whose nested child alone grows.
- E2. Unknown reference effects, helper dispatch, exclusions, unsupported options, and exhausted analysis must not manufacture a proven finding.
- E3. The first version emits no conditional informational findings.

## Report

Avoid repeatedly sorting a growing collection; defer ordering when possible.

## Fix

None: intermediate order may be observable.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function orderedPrefixes(array $items)
{
    $values = [];
    foreach ($items as $item) {
        $values[] = $item;
        <warning descr="Avoid repeatedly sorting a growing collection; defer ordering when possible.">sort($values)</warning>;
    }
}
```

```php
function independentSorts(array $items)
{
    foreach ($items as $item) {
        $values = [$item];
        sort($values);
    }
}
```

The first example reports the sort; the second creates fresh state each time.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

The modeled region cost is the sum of collection-size sort costs. Unknown
iteration bounds, element comparison costs, and unrelated operations remain
unknown. No upstream inspection is used.
