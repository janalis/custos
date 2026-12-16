---
id: LoopInvariantStringDigest
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantStringDigest

## Summary

Report repeated direct native digest computation on unchanged native string input inside a loop. Reusing the digest may avoid repeated input processing.

## Detection

Require a resolved global `md5` or `sha1` call with exactly one ordinary positional argument whose native string value remains unchanged across a repeating loop. Recognize direct native calls only; forwarding helpers are outside this rule’s scope. Empty native strings are eligible.

## Exceptions (no report)

- E1. Exclude changing or unproven input, reference exposure, mutation uncertainty, optional output-format arguments, named or unpacked arguments, one-time or unreachable processing, and incomplete proof.

## Report

Report the consuming call:

> Avoid repeatedly hashing unchanged text; reuse the digest when valid.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function digests(array $items)
{
    $text = 'stable';
    foreach ($items as $item) {
        $digest = <warning descr="Avoid repeatedly hashing unchanged text; reuse the digest when valid.">sha1($text)</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
