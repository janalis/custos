---
id: RegexRestartBacktracking
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RegexRestartBacktracking

## Summary

Review an unanchored greedy repetition followed by an overlapping character and a rejecting suffix.

## Detection

Inspect literal patterns passed to resolved native preg functions, including supported literal pattern arrays. Recognize an unanchored greedy one-or-more uppercase or lowercase character class followed by an overlapping character class and a disjoint rejecting class or literal. Transparent capturing and noncapturing groups do not alter this proof. Support exact ASCII uppercase and lowercase ranges and Unicode uppercase/lowercase properties with Unicode mode.

The warning describes conditional restart and backtracking work on long matching runs with a failing suffix. It is not a universal runtime or regex-engine bound.

## Exceptions (no report)

- E1. Exclude anchors, atomic groups, possessive or lazy quantifiers, finite bounds, lookarounds, alternatives, backreferences, recursion and unsupported flags or syntax.
- E2. Do not infer a pattern from a dynamic value or user-defined preg replacement.

## Report

- Range: the pattern literal.
- Severity: warning.
- Message: `Review overlapping greedy repetition before a rejecting suffix; failed unanchored searches may repeat work.`

Disabled by default and selected by complexity analysis; ordinary suppression, baseline and exit behavior apply.

## Fix

None: changing matching or capture behavior requires review.

## Options

None.

## PHP versions

PHP 5.3 and later, subject to the native function's availability.

## Examples

```php
<?php

preg_replace(<warning descr="Review overlapping greedy repetition before a rejecting suffix; failed unanchored searches may repeat work.">'/([A-Z]+)([A-Z][a-z])/'</warning>, '$1_$2', $text);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
