---
id: JsonForceObjectChangesNestedLists
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# JsonForceObjectChangesNestedLists

## Summary

JSON_FORCE_OBJECT changes nested lists into objects as well as the outer structure. Convert only the specific map that needs object representation. This inspection is disabled by default because the intended policy or use can vary.

## Detection

- D1. Resolved json_encode uses JSON_FORCE_OBJECT and literal input contains a nonempty nested zero-based list. Highlight flag; opt-in because forced nested objects can be intended.
- D1d. Evaluate the effective array after PHP key normalization and duplicate-key overwrites, recursively where nested values supply evidence. Only surviving entries establish row collisions, nested arrays, non-stringable objects, formatted numeric strings or nested list shapes. Earlier entries overwritten by a later occurrence of the same normalized key are not evidence; unknown keys or unsupported effective-array evaluation discard proof.
- D1e. A nested array is a list only when its effective keys are the integers 0, 1, 2, … in that insertion order, which is the shape json_encode writes as a JSON array without the flag. Explicit integer or integer-like string keys count when each one is either the next unused index or an index already inserted (an overwrite keeps the original position). Keys out of order, gaps, negative keys and string keys make the array a map that the flag does not change.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E2. A variable is evidence, for the encoded value or for a nested entry, only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter. The same holds for a write to one of its elements, and for a `foreach` or a destructuring that binds an element by reference.
- E3. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: false.
- Message: Preserve nested list representation during JSON encoding.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

Effective array-key behavior follows the [PHP array contract](https://www.php.net/manual/en/language.types.array.php).

## Examples

```php
<?php
json_encode(["tags"=>["a","b"]],<warning descr="Preserve nested list representation during JSON encoding.">JSON_FORCE_OBJECT</warning>);
```

Valid cases:

```php
<?php
$s=json_encode(["empty"=>(object)[]]);
// Already an object without the flag: the keys are not in list order.
$t=json_encode(["byId"=>[1=>"x",0=>"y"]],JSON_FORCE_OBJECT);
// The nested list no longer exists when the value is encoded.
$u=["tags"=>["a","b"]];
foreach($u as &$entry){$entry=count($entry);}
unset($entry);
$v=json_encode($u,JSON_FORCE_OBJECT);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
