---
id: RelativeSymlinkTargetUsesWrongBase
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# RelativeSymlinkTargetUsesWrongBase

## Summary

Identify direct readlink result passed as a filesystem path when same scope proves the symlink target is relative and the link path directory differs from known current directory. A relative link target alone cannot prove the cwd mismatch; unknown cwd excludes.

## Detection

- D1. Report direct readlink result passed as a filesystem path when same scope proves the symlink target is relative and the link path directory differs from known current directory. A relative link target alone cannot prove the cwd mismatch; unknown cwd excludes.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore RelativeSymlinkTargetUsesWrongBase` and `@noinspection RelativeSymlinkTargetUsesWrongBase` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Resolve the link target against its directory.`

## Fix

None. A repair requires a semantic decision or application error-handling policy.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced API exists. Do not apply extension contracts when the resolved API is unavailable. Gate syntax and version-specific behavior to the configured target.

## Examples

Finding (enable the rule explicitly when disabled by default):

```php
<?php
chdir('/tmp'); symlink('../data.txt', '/srv/links/current'); <warning descr="Resolve the link target against its directory.">file_get_contents(readlink('/srv/links/current'))</warning>;
```

Valid case:

```php
<?php
chdir('/srv/links'); symlink('../data.txt', '/srv/links/current'); file_get_contents(readlink('/srv/links/current'));
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
