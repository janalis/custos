---
id: ForkChildFallsIntoParentWork
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# ForkChildFallsIntoParentWork

## Summary

Terminate or separate the fork child branch. This opt-in rule applies the policy described in Detection.

## Detection

- D1. Enabled policy reserves the continuation after a strict result === 0 branch for the parent. Report that condition when its nonempty block can fall through and another statement follows. Exclude else/elseif forms and single-statement (unbraced) branches. The zero may be written on either side (`0 === $pid`).
- D1a. The block does not fall through when control provably cannot reach the statement after it: it holds a return, throw or exit, a nested block or declare body that does, an if/else chain or try statement whose every path does (a finally that does is enough), a switch with a default whose cases all do, or an endless loop without break. Trailing empty statements are ignored.
- D1b. A break, continue or goto that leaves the child block is not a termination: the child then runs loop iterations or later code the parent also runs, so the block is still reported. Jumps confined to a loop or switch opened inside the block, or to a nested closure, do not count; a jump with a literal level leaves when the level exceeds the number of loops and switches opened inside the block around it (`continue 2` in a `switch` inside a loop of the block stays inside), and one with any other level expression is assumed to leave.
- D1c. Unknown termination summaries are excluded. When the last effective statement of the block is a function, method or static call, report only when the callee resolves to a declaration that can return. No report when the callee cannot be resolved (undeclared or dynamic function, unresolved receiver or class, dynamic method name), when it resolves to an abstract or interface method, when its declared, documented or body-derived return type is `never`, or when its declaration lives in the analyzed file and its body ends abruptly on every path without any return statement of its own. Builtins that normally return, including `pcntl_exec` (which returns on failure), are reported.
- D2. Resolve builtin functions, extension classes, method receivers, constants and named arguments. Follow unchanged locals and aliases only within the same bounded lexical scope. Require a reachable path; merge branch facts only when all incoming paths establish them.
- D3. Emit one finding at the violating operation, not one per evidence statement. Rebinding, writes, by-reference escape, unresolved calls that can mutate relevant state, and code too complex to analyze remove proof.

## Exceptions (no report)

- E1. Exclude shadowed builtins, unresolved receivers, incomplete syntax and unknown prerequisite facts. An extension function name alone does not prove an application function is that builtin.
- E2. A dominating valid guard or repair described in Detection prevents the finding. Both legacy noinspection and custos-ignore forms suppress this ID.

## Report

- Range: the violating expression or call described in D1; stateful absence checks highlight the final unsafe operation or loop.
- Severity: warning.
- Enabled by default: false.
- Message: `Terminate or separate the fork child branch.`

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
$pid=pcntl_fork(); if (<warning descr="Terminate or separate the fork child branch.">$pid===0</warning>) { echo "child"; } echo "continuation";
```

Valid cases:

```php
<?php
$pid=pcntl_fork(); if ($pid===0) { echo "child"; exit; } echo "continuation";
```

```php
<?php
$pid=pcntl_fork(); if ($pid===0) { try { echo "child"; } finally { exit(0); } } echo "continuation";
```

```php
<?php
$pid=pcntl_fork(); if ($pid===0) { runQueueWorkerUntilShutdown(); } echo "continuation";
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
