---
id: GrowingCollectionJoin
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionJoin

## Summary

Report repeated joining of a native string collection that retains loop-carried
append growth. Model entry visits plus bytes read and rendered at the join
sites, including separator bytes. Output sizes, iteration counts, and whole-function
costs remain separate facts.

## Detection

Require a proven native array of native strings, retained append growth across
an actual loop backedge, and a resolved global `implode` consuming that same
collection. Accept ordinary positional arguments with a stable native string
separator before the array, or the ordinary one-array form using the empty
separator. The separator must remain unchanged across the repeated region.

Ordinary by-value aliases, constant array-key paths, and uniquely resolved
forwarding helpers may preserve the collection and element proof. Joining must
retain the appended elements; a removed path or fresh copy without the growth
does not qualify.

## Exceptions (no report)

- E1. Exclude fresh or reset state each iteration, fixed-key replacement without growth, one-time processing, a fixed-size outer container with a growing child, unknown or mixed element types, reference effects, ambiguous dispatch, changed or unproven separators, legacy array-first argument order, named or unpacked arguments, and incomplete analysis.
- E2. Emit no conditional informational findings.

## Report

Report the join call:

> Avoid repeatedly joining a growing collection; defer rendering when possible.

Repeatedly visiting and rendering retained elements is modeled by accumulated
entry visits and input/output byte sizes, not by a universal quadratic bound.
Empty strings still contribute entry visits.

## Fix

None. Intermediate rendered results may be observable, and changing when
rendering happens requires application knowledge.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

PHP 5.3 and later. Legacy array-first overloads are outside scope.

## Examples

```php
function renderPrefixes(array $items)
{
    $pieces = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $pieces[] = $item;
            echo <warning descr="Avoid repeatedly joining a growing collection; defer rendering when possible.">implode(',', $pieces)</warning>;
        }
    }
}
```

```php
function renderIndependent(array $items)
{
    foreach ($items as $item) {
        if (is_string($item)) {
            $pieces = [$item];
            echo implode(',', $pieces);
        }
    }
}
```

The second example does not process accumulated state.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
