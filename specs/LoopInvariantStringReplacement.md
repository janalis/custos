---
id: LoopInvariantStringReplacement
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantStringReplacement

## Summary

Report direct native replacement repeated over unchanged native string input. Reusing the result may avoid repeated subject processing and output construction.

## Detection

Require a resolved global `str_replace` call with exactly three ordinary positional arguments: a nonempty literal string search, a literal string replacement, and a native string subject that remains unchanged across a repeating loop. Recognize direct native calls only.

## Exceptions (no report)

- E1. Exclude dynamic or empty search strings, dynamic replacements, changing or unproven subjects, references, mutation uncertainty, optional count arguments, helper forwarding, unsupported arguments, one-time or unreachable processing, and incomplete proof.

## Report

Report the consuming call:

> Avoid repeatedly replacing text in unchanged input; reuse the result when valid.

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
function replaced(array $items)
{
    $text = 'alpha';
    foreach ($items as $item) {
        $result = <warning descr="Avoid repeatedly replacing text in unchanged input; reuse the result when valid.">str_replace('a', 'b', $text)</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
