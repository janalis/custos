---
id: SemaphoreFailureEntersCriticalSection
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# SemaphoreFailureEntersCriticalSection

## Summary

Identify discarded sem_acquire with nonblocking true followed by resolved shm_put_var/shm_remove_var and then sem_release of the same unchanged semaphore in the same straight-line scope. The acquire/mutate/release structure establishes explicit locking behavior; arbitrary custom functions cannot prove this contract and are excluded.

## Detection

- D1. Report discarded sem_acquire with nonblocking true followed by resolved shm_put_var/shm_remove_var and then sem_release of the same unchanged semaphore in the same straight-line scope. The acquire/mutate/release structure establishes explicit locking behavior; arbitrary custom functions cannot prove this contract and are excluded.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore SemaphoreFailureEntersCriticalSection` and `@noinspection SemaphoreFailureEntersCriticalSection` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Check semaphore acquisition before shared-state mutation.`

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
$lock = sem_get(4314); sem_acquire($lock, true); <warning descr="Check semaphore acquisition before shared-state mutation.">shm_put_var($memory, 7, 'updated')</warning>; sem_release($lock);
```

Valid case:

```php
<?php
$lock = sem_get(4314); if (sem_acquire($lock, true)) { shm_put_var($memory, 7, 'updated'); sem_release($lock); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
