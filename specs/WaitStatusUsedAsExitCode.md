---
id: WaitStatusUsedAsExitCode
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# WaitStatusUsedAsExitCode

## Summary

Decode the child wait status.

## Detection

This is an opt-in policy. Truthiness, previous-state checks, raw wait-status comparisons and dispatch acknowledgements can be intentional; enabling this inspection requests explicit handling of the contract described below.

- D1. Track unchanged output status from preceding local pcntl_wait/pcntl_waitpid. Report a direct comparison against a constant integer 1 through 255. The constant may be written on either side, in an equality or an ordering comparison (`3 === $status`, `3 < $status`). Comparisons to zero, ordering comparisons with 1 that only test for a nonzero status (`$status >= 1`, `$status < 1` and their mirrors), bit masks, decoder functions and unknown provenance are excluded.
- D2. Resolve builtin functions, extension classes, method receivers, constants and named arguments. Follow unchanged locals and aliases only within the same bounded lexical scope. Require a reachable path; merge branch facts only when all incoming paths establish them.
- D3. Emit one finding at the violating operation, not one per evidence statement. Rebinding, writes, by-reference escape, unresolved calls that can mutate relevant state, and code too complex to analyze remove proof.
- D4. The status variable counts as unchanged only when nothing between the wait call and the comparison can give it another value. Any of these removes proof: plain or compound assignment, `++`/`--`, a position in an array or `list()` destructuring target, a `foreach` key or value target, `unset()`, a `global` or `static` declaration, a `catch` variable, an element or property write through the variable, binding it to a reference (`$alias = &$status`) and a by-reference closure capture. When the comparison sits in a loop that started after the wait call, a write anywhere in that loop counts too, because a later iteration compares the rewritten value. Reads, copies and by-value captures do not remove proof.

## Exceptions (no report)

- E1. Exclude shadowed builtins, unresolved receivers, incomplete syntax and unknown prerequisite facts. An extension function name alone does not prove an application function is that builtin.
- E2. A dominating valid guard or repair described in Detection prevents the finding. Both legacy noinspection and custos-ignore forms suppress this ID.
- E3. No report when the status variable was rewritten as described in D4, for example `pcntl_waitpid($child, $status); $status++; if ($status === 3) {}` or `[$pid, $status] = $result;` before the comparison.

## Report

- Range: the violating expression or call described in D1; stateful absence checks highlight the final unsafe operation or loop.
- Severity: warning.
- Enabled by default: false.
- Message: `Decode the child wait status.`

## Fix

No automatic fix. The required repair depends on error handling, data selection, lifecycle ordering or application policy.

All edits use exact byte ranges and preserve comments and evaluation order. Offer no fix when its stated prerequisites cannot be proven or the replacement is unsupported by the configured PHP version.

## Options

None.

## PHP versions

Requires PHP 5.3 or later and the referenced extension API. Respect method-specific introduction versions within the supported PHP versions; unsupported optional APIs cannot establish facts. Named arguments require PHP 8.0 or later.

## Examples

```php
<?php
$pid=pcntl_waitpid($child,$status); if (<warning descr="Decode the child wait status.">$status===3</warning>) { echo "exit three"; }
```

Valid case:

```php
<?php
$pid=pcntl_waitpid($child,$status); if ($pid>0 && pcntl_wifexited($status) && pcntl_wexitstatus($status)===3) { echo "exit three"; }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
