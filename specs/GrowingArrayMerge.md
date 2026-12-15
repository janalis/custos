---
id: GrowingArrayMerge
group: Complexity
kind: semantic
needs: []
php: { min: "", max: "" }
---

# GrowingArrayMerge

## Summary

Append the element directly: O(n²) accumulator copying becomes expected O(n) time with O(1) auxiliary space.

## Detection

A by-value foreach contains a standalone assignment merging a local accumulator with one unkeyed, nonreference, nonspread scalar literal or variable element. The immediately preceding statement initializes the accumulator to an empty array. The accumulator differs from the iterable and iteration variables and does not appear as the appended value.

## Exceptions (no report)

- E1. Unrecognized algorithm shapes, reference iteration, accumulator aliases or additional reads inside the loop that may retain growing snapshots, unknown effects and other accumulator mutations are excluded.
- E2. A high complexity estimate alone does not establish an optimization opportunity.
- E3. By-reference generators can expose local arrays through yielded references, including yields before the recognized region; exclude these implicit aliases.
- E4. Files containing line-number magic constants are excluded because rewrites can change observed source lines outside the recognized region.

## Report

- Range: the recognized call or outer loop.
- Severity: warning.
- Message: `Append the element directly: O(n²) accumulator copying becomes expected O(n) time with O(1) auxiliary space.`

Costs use the iteration count n, searched or inner collection length m, and output match count k where applicable. Hash-index operations assume expected constant-time access; scalar hashing and comparison costs depend on value length.

## Fix

Replace only the accumulating assignment with a direct element append in functions, methods or closures and larger regions. Prove the immediately preceding empty initialization dominates the loop, the accumulator is a fresh ordinary local without scope-wide aliases, and no other loop effect changes it. Preserve the appended expression, all other work, prologue, suffix and local live-out values. Ticks, observable local environments, reference escapes and unknown effects prevent the fix. Do not fix assignments containing comments.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function collect(array $xs)
{
    $out = [];
    foreach ($xs as $x) {
        $out = <warning descr="Append the element directly: O(n²) accumulator copying becomes expected O(n) time with O(1) auxiliary space.">array_merge($out, [$x])</warning>;
    }

    return $out;
}
```

```php
<?php

function collect(array $xs)
{
    $out = [];
    foreach ($xs as $x) {
        $out[] = $x;
    }

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
