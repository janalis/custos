---
id: GeneratedRegexWildcardOverlap
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GeneratedRegexWildcardOverlap

## Summary

Review generated adjacent greedy wildcards before they reach a regex engine.

## Detection

Recognize concatenated adjacent `.*` fragments or a loop that can repeatedly append a greedy `.*` fragment to the same ordinary local. Require the destination to reach a resolved native preg pattern argument, directly or through the return of a uniquely resolved project builder. A regex-shaped string or suggestive function name alone is insufficient.

For conditional fragments, retain the conditions that select the wildcard. Exclude paths on which a resolved native `str_ends_with` test prevents appending `.*` when the current destination already ends in that fragment, including guards correlated with escaping and strict-wildcard branches.

The warning identifies potential overlapping wildcard work. It does not prove that every input generates the overlap or that every engine execution has the same cost.

## Exceptions (no report)

- E1. Exclude arbitrary strings, unavailable or ambiguous builder bodies, unresolved sinks, escaped literal stars, disjoint slash-excluding classes and proven duplicate-wildcard guards.
- E2. Unsupported or excessively complex conditions remain unknown.

## Report

- Range: the wildcard append or concatenating assignment.
- Severity: warning.
- Message: `Prevent adjacent greedy wildcards in generated regex patterns; failing matches may repeat work.`

Disabled by default and selected by complexity analysis; ordinary suppression, baseline and exit behavior apply.

## Fix

None: collapsing wildcards may affect matching or capture semantics.

## Options

None.

## PHP versions

PHP 5.3 and later. Guard recognition follows the configured native function version.

## Examples

```php
<?php

function matchParts($parts, $text)
{
    $pattern = '/';
    foreach ($parts as $part) {
        <warning descr="Prevent adjacent greedy wildcards in generated regex patterns; failing matches may repeat work.">$pattern .= '.*'</warning>;
    }
    $pattern .= '/';

    return preg_match($pattern, $text);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
