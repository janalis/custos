---
id: PdoFetchIntoRetainsSharedRows
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# PdoFetchIntoRetainsSharedRows

## Summary

Identify array append of an unchanged fetch return in a loop when statement FETCH_INTO mode targets same known object on every fetch. Cloned snapshots and immediate single-row consumption exclude.

## Detection

- D1. Report array append of an unchanged fetch return in a loop when statement FETCH_INTO mode targets same known object on every fetch. Cloned snapshots and immediate single-row consumption exclude.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D1a. The statement is a `PDOStatement` by its resolved type, or a local variable whose latest write is an unconditional plain assignment of a builtin `PDO::query()` result. The second form keeps the rule working on targets below PHP 8.0, where `PDO::query()` carries no native return type.
- D1b. The governing `setFetchMode()` call is the last one on the statement that runs unconditionally before the loop (or whose success guards the loop). It must select `PDO::FETCH_INTO` with an object target.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E3. No report when another `setFetchMode()` call on the same statement follows the governing call and either sits on a conditional path before the loop or runs inside the fetch loop or a loop enclosing it: the mode or its target may differ between fetches. Calls after the outermost loop are irrelevant.
- E4. No report when the append is followed, in its own statement list or an enclosing one inside the fetch loop, by an unconditional `return`, `throw`, `exit` or a `break` that leaves the fetch loop: at most one row is retained, so nothing is shared. A `break` that only leaves an inner loop or a `switch` does not count, and neither does a conditional exit.
- E2. Both `@custos-ignore PdoFetchIntoRetainsSharedRows` and `@noinspection PdoFetchIntoRetainsSharedRows` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: false.
- Message: `Clone fetched objects before retaining snapshots.`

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
$pdo = new PDO($dsn); $s = $pdo->query('SELECT name FROM people'); $object = new stdClass(); $s->setFetchMode(PDO::FETCH_INTO, $object); while ($row = $s->fetch()) { <warning descr="Clone fetched objects before retaining snapshots.">$rows[] = $row</warning>; }
```

Valid case:

```php
<?php
$pdo = new PDO($dsn); $s = $pdo->query('SELECT name FROM people'); $object = new stdClass(); $s->setFetchMode(PDO::FETCH_INTO, $object); while ($row = $s->fetch()) { $rows[] = clone $row; }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
