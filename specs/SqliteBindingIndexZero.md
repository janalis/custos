---
id: SqliteBindingIndexZero
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# SqliteBindingIndexZero

## Summary

Start SQLite binding positions at one.

## Detection

- D1. Resolved SQLite3Stmt bindValue or bindParam receives constant integer zero as the parameter argument. String names and positive positions are excluded.
  A variable argument counts only while it provably still holds the literal zero it was assigned (see E3).
- D2. Resolve builtin functions, extension classes, constants and method receivers, including aliases and supported named arguments. Inspect reachable operations in one lexical scope with bounded local flow.
- D3. Emit one finding per violating operation. Never infer policy from names or comments. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Exclude shadowed or unresolved symbols, incomplete code, unknown required constants, ambiguous receiver identity and unsupported versions. Reassignment, escaping aliases, and unknown calls invalidate dependent flow facts.
- E2. Both @custos-ignore SqliteBindingIndexZero and @noinspection SqliteBindingIndexZero suppress this native rule.
- E3. A variable position is a proven zero only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter.

## Report

- Range: the complete violating expression or call identified by D1; source-to-use findings highlight the final unsafe use, except where D1 specifies the producer.
- Severity: error.
- Enabled by default: true.
- Message: `Start SQLite binding positions at one.`

## Fix

None. A safe repair requires choosing values, error handling, or application behavior.

## Options

None.

## PHP versions

Apply on every supported PHP version only where the extension API and syntax exist.  Do not flag API unavailability through this rule.

## Examples

```php
<?php
function f(SQLite3Stmt $s) { <error descr="Start SQLite binding positions at one.">$s->bindValue(0, 'ready')</error>; }
```

Valid case:

```php
<?php
function f(SQLite3Stmt $s) { $s->bindValue(1, 'ready'); }
```

Counter advanced before use (E3):

```php
<?php
function g(SQLite3Stmt $s, array $values) {
    $position = 0;
    foreach ($values as $value) {
        $position++;
        $s->bindValue($position, $value);
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
