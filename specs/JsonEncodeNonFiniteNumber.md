---
id: JsonEncodeNonFiniteNumber
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# JsonEncodeNonFiniteNumber

## Summary

Identify json_encode with proven NAN, INF or -INF reachable in a known value tree, unless JSON_PARTIAL_OUTPUT_ON_ERROR explicitly permits replacement.

## Detection

- D1. Report json_encode with proven NAN, INF or -INF reachable in a known value tree, unless JSON_PARTIAL_OUTPUT_ON_ERROR explicitly permits replacement.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. A tracked variable is not trusted when its scope, anywhere and regardless of statement order, iterates it with a by-reference `foreach`, uses it (or one of its offsets) as a `foreach` key or value target, captures it by reference in a closure, or calls `extract()`. Such code can replace every non-finite entry before the call, so the initial literal no longer proves the encoded value.
- E3. Both `@custos-ignore JsonEncodeNonFiniteNumber` and `@noinspection JsonEncodeNonFiniteNumber` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: error.
- Enabled by default: true.
- Message: `Encode finite numbers in JSON.`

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
<error descr="Encode finite numbers in JSON.">json_encode(['amount' => INF], JSON_THROW_ON_ERROR)</error>;
```

Valid case:

```php
<?php
json_encode(['amount' => 12], JSON_THROW_ON_ERROR);

function report(): string
{
    $stats = ['min' => INF, 'max' => -INF];
    foreach ($stats as &$value) {
        $value = is_finite($value) ? $value : null;
    }
    unset($value);

    return json_encode($stats);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
