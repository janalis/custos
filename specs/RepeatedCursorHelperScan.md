---
id: RepeatedCursorHelperScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedCursorHelperScan

## Summary

Bound repeated cursor helper scans.

## Detection

Detect repeated calls to a uniquely resolved project helper that processes an unbounded suffix of an input at a supplied cursor. Track source, cursor and optional next-cursor or budget roles through bounded helper composition. A cursor update alone does not establish bounded input work. Exclude helpers whose implementation is unavailable, ambiguous or dynamically dispatched without a stable target.

Use the captured project revision, including unsaved editor sources. Require resolved native operations or unique function, static method, private method or final method bodies. Do not infer a cost from a helper name alone. Conditional provenance survives only when the relevant branches agree. Mutation, references, dynamic effects and missing or ambiguous project bodies invalidate unsupported conclusions.

## Exceptions (no report)

- E1. Do not report constant-size work, unrelated source or cursor roots, unproved helper contracts or bounded windows.
- E2. Failure to establish a bound is distinct from proving a particular regex worst-case cost.

## Report

- Range: the expensive source operation or resolved helper call.
- Severity: warning.
- Message: `Bound repeated cursor helper scans.`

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

function readPart($text, $offset, &$next)
{
    $next = $offset;
    $part = substr($text, $offset);
    preg_match('/x/', $part, $match);
    $next += strlen($match[0]);
}
function readAll($text)
{
    $offset = 0;
    while ($offset < strlen($text)) {
        <warning descr="Bound repeated cursor helper scans.">readPart($text, $offset, $next)</warning>;
        $offset = $next;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
