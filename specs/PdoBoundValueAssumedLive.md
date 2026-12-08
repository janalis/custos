---
id: PdoBoundValueAssumedLive
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# PdoBoundValueAssumedLive

## Summary

Identify execute without parameters when a locally bound scalar variable was reassigned after bindValue and no rebind occurred. Only track resolved PDOStatement and same variable used as binding input; changing it may be intentional so disabled by default.

## Detection

- D1. Report execute without parameters when a locally bound scalar variable was reassigned after bindValue and no rebind occurred. Only track resolved PDOStatement and same variable used as binding input; changing it may be intentional so disabled by default.
- D1a. A later `bindValue` or `bindParam` on the same statement counts as a rebind when it can target the same placeholder. Two statically known names are the same placeholder when they are equal after dropping one leading `:` from each (`':n'` and `'n'` address one placeholder); two statically known positions must be equal; a name never matches a position. When either placeholder argument is not statically known, the later binding is assumed to rebind.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E1a. No report when a later binding on the statement may address the bound placeholder (D1a), including a name spelled with or without its colon and a dynamic name or position.
- E2. Both `@custos-ignore PdoBoundValueAssumedLive` and `@noinspection PdoBoundValueAssumedLive` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: false.
- Message: `Rebind the changed value before execution.`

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
$pdo = new PDO($dsn); $s = $pdo->prepare('SELECT :n'); $n = 7; $s->bindValue(':n', $n); $n = 11; <warning descr="Rebind the changed value before execution.">$s->execute()</warning>;
```

Valid case:

```php
<?php
$pdo = new PDO($dsn); $s = $pdo->prepare('SELECT :n'); $n = 7; $s->bindParam(':n', $n); $n = 11; $s->execute();
```

Valid case, the placeholder is bound again under its colon-less spelling:

```php
<?php
function run(PDOStatement $s) { $n = 7; $s->bindValue(':n', $n); $n = 11; $s->bindValue('n', $n); $s->execute(); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
