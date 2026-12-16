---
id: SortUsedForByteAnagramCheck
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForByteAnagramCheck

## Summary

Compare byte histograms instead of splitting and sorting both strings. O(n log n+m log m) sorting can become O(n+m) time with a fixed byte-alphabet auxiliary bound.

## Detection

A function, method or closure with two ordinary string parameters assigns global str_split of each string to distinct locals, globally sorts both locals with explicit global SORT_STRING flags, then returns strict equality between the two arrays, in either operand order. Require exact bodies and positional arguments. Exclude references, defaults, variadics, superglobals, reference captures, captured algorithm-role locals, comments, ticks and line-number magic constants.

## Exceptions (no report)

- E1. Exclude default/numeric/locale flags, reversed or different split inputs, extra work, loose equality, alternative sort directions and unresolved/shadowed builtins or constants.

## Report

- Range: the first sort call.
- Severity: warning.
- Message: `Compare byte histograms: splitting and sorting anagrams can become O(n+m) time with fixed-alphabet auxiliary space.`

n and m are byte lengths. Preserve bytes rather than Unicode-character or locale equivalence.

## Fix

From PHP 8.0 offer a risky whole-callable rewrite comparing global count_chars(string, 1) histograms with strict equality. This retains byte multiplicities, empty inputs, binary bytes, numeric-looking characters and arbitrary byte order. Preserve callable signatures and fresh local/capture restrictions. Do not construct split arrays or sort; fixed-alphabet histogram storage replaces string-sized arrays. Changed allocation/evaluation timing requires risky-fix opt-in.

## Options

None.

## PHP versions

The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function byteAnagrams(string $left, string $right)
{
    $a = str_split($left);
    $b = str_split($right);
    <warning descr="Compare byte histograms: splitting and sorting anagrams can become O(n+m) time with fixed-alphabet auxiliary space.">sort($a, SORT_STRING);</warning>
    sort($b, SORT_STRING);

    return $a === $b;
}
```

```php
<?php

function byteAnagrams(string $left, string $right)
{
    return \count_chars($left, 1) === \count_chars($right, 1);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
