---
id: GrowingStateSerialization
group: Complexity
kind: semantic
needs: [names, flow]
php: { min: "", max: "" }
---

# GrowingStateSerialization

## Summary

Report repeated serialization or hashing when loop-carried state has a proven
retained growth path. Work follows the sum of state sizes at the processing
sites. If each iteration adds a bounded amount and processes the retained
accumulation, that sum can be quadratic in the iteration count. Unknown payload
sizes, dispatch, and iteration counts remain unknown.

## Detection

Track ordinary array append and string append on loop-carried local roots and
constant array-key paths. Preserve by-value aliases and nested literal
containers. Processed inputs include resolved native `serialize`, `json_encode`,
`hash`, `md5`, and `sha1`, and uniquely resolved project wrappers whose bodies
forward a retained parameter path to those operations. Helper summaries may
propagate a proven by-reference append to an ordinary local argument.

Require the growth, repetition, and retained-path evidence together. Constant
key replacement does not prove growth. Fresh state inside each iteration,
removed growth paths, reference aliases, dynamic names or keys, unsupported
writes, uncertain aliasing, and incomplete analysis must not create a
growth fact. Nested loop work is attributed to its owning loop. Exclusions on
copies and helper parameters apply before composing processing summaries.

## Exceptions (no report)

- E1. This reports a modeled retained-state cost, not an unconditional whole-function quadratic bound.
- E2. Object serialization hooks and unsupported external helpers remain unknown.
- E3. When a uniquely resolved declaration body connects the growth and processing but overridable dispatch or dynamic exclusions prevent a definitive retention proof, report only an informational conditional finding: "If this helper implementation retains the growing path, avoid repeatedly serializing it." Its evidence keeps those unresolved conditions explicit.
- E4. Explicit removal of the growth path suppresses both definite and conditional findings.

## Report

- Range: the repeated processing call.
- Severity: warning for proven retention, info for conditional retention.
- Message: `Avoid repeatedly serializing growing state; process only the retained data needed.`

## Fix

None.

## Options

None.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function collect(array $items)
{
    $state = [];
    foreach ($items as $item) {
        $state['errors'][] = $item;
        echo <warning descr="Avoid repeatedly serializing growing state; process only the retained data needed.">serialize($state)</warning>;
    }
}
```

The serialization retains the growing `errors` path and repeats in the same
loop. A diagnostic belongs to the processing call.

```php
function collect(array $items)
{
    $state = [];
    foreach ($items as $item) {
        $state['errors'][] = $item;
        $keyState = $state;
        unset($keyState['errors']);
        echo serialize($keyState);
    }
}
```

No diagnostic: the processed copy excludes the proven growth path.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
