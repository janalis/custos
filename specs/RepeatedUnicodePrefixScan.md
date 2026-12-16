---
id: RepeatedUnicodePrefixScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedUnicodePrefixScan

## Summary

Avoid rescanning growing Unicode prefixes.

## Detection

Detect repeated Unicode or grapheme length scans of input prefixes ending at a changing offset. Recognize proven direct operations and uniquely resolved project wrappers. Exclude constant-size prefixes, byte-length-only operations and helpers without an established Unicode-scan summary.

Use the captured project revision, including unsaved editor sources. Require resolved native operations or unique function, static method, private method or final method bodies. Do not infer a cost from a helper name alone. Conditional provenance survives only when the relevant branches agree. Mutation, references, dynamic effects and missing or ambiguous project bodies invalidate unsupported conclusions.

## Exceptions (no report)

- E1. Do not report constant-size work, unrelated source or cursor roots, unproved helper contracts or bounded windows.
- E2. Failure to establish a bound is distinct from proving a particular regex worst-case cost.

## Report

- Range: the expensive source operation or resolved helper call.
- Severity: warning.
- Message: `Avoid rescanning growing Unicode prefixes.`

The rule is disabled by default and selected by complexity analysis. Findings use ordinary suppression, baseline and exit-status behavior.

## Fix

None. Establish a bounded input view or redesign the repeated processing after checking semantics.

## Options

None.

## PHP versions

PHP 5.3 and later, with syntax and native API availability determined by the configured target version.

## Examples

```php
<?php

function countPrefixes($text)
{
    for ($i = 0; $i < strlen($text); ++$i) {
        <warning descr="Avoid rescanning growing Unicode prefixes.">grapheme_strlen(substr($text, 0, $i))</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
