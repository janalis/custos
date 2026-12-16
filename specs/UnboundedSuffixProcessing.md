---
id: UnboundedSuffixProcessing
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# UnboundedSuffixProcessing

## Summary

Bound input before copying a cursor suffix.

## Detection

Detect an operation that copies an input suffix at a nonconstant cursor or offset and passes the derived string to a resolved native regular expression operation. A standalone helper exposes an unbounded per-call copy cost; it does not alone establish quadratic total work. An optional regex scan is a separate cost: a match limit alone does not bound the input examined. Report the expensive operation, preserving source provenance through proven aliases, string casts and constant-prefix concatenation. A declared byte window or other established input bound excludes the report.

Use the captured project revision, including unsaved editor sources. Require resolved native operations or unique function, static method, private method or final method bodies. Do not infer a cost from a helper name alone. Conditional provenance survives only when the relevant branches agree. Mutation, references, dynamic effects and missing or ambiguous project bodies invalidate unsupported conclusions.

## Exceptions (no report)

- E1. Do not report standalone suffix copies without a proven regex sink, constant-size work, unrelated source or cursor roots, unproved helper contracts or bounded windows.
- E2. Failure to establish a bound is distinct from proving a particular regex worst-case cost.

## Report

- Range: the expensive source operation or resolved helper call.
- Severity: warning.
- Message: `Bound input before copying a cursor suffix.`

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

function suffix($text, $offset)
{
    $part = <warning descr="Bound input before copying a cursor suffix.">substr($text, $offset)</warning>;

    return preg_match('/x/', $part);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
