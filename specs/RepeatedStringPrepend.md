---
id: RepeatedStringPrepend
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedStringPrepend

## Summary

Replace repeated string prefix copying when a function only joins array fragments in reverse order.

## Detection

A named function with one ordinary, nonreference array parameter has exactly three statements: initialize a separate local output to an empty string, iterate the input by value without a key variable, and return the output. The foreach body only assigns the current fragment concatenated before the output back to that output. Input, output and fragment variables have distinct names. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference iteration, keyed iteration, reused output values, observable loop bodies, alternate concatenation operands and alternate return values are excluded. The rule does not rewrite arbitrary string coercions or string-building loops.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Join reversed fragments: O(n*(L+1)) repeated prefix copying can become O(n+L) time.`

Here n is the fragment count and L is the total fragment length in bytes. Equal-length nonempty fragments produce quadratic repeated copying.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that each input value is a string and no element is a reference. Reverse the array and join its fragments with an empty separator using fully qualified builtin functions. Array keys do not contribute to the joined string. Preserve all string bytes, including NUL bytes and multibyte sequences. Unsupported arrays run the original function body after generated key and value temporaries are released; string coercions and their observable behavior remain in that fallback. Additional temporary storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function joined(array $fragments)
{
    $result = '';
    <warning descr="Join reversed fragments: O(n*(L+1)) repeated prefix copying can become O(n+L) time.">foreach ($fragments as $fragment) {
        $result = $fragment.$result;
    }</warning>

    return $result;
}
```

```php
<?php

function joined(array $fragments)
{
    foreach ($fragments as $__custosStringPrependKey => $__custosStringPrependValue) {
        if (
            !\is_string($__custosStringPrependValue)
            || \ReflectionReference::fromArrayElement($fragments, $__custosStringPrependKey) !== null
        ) {
            unset($__custosStringPrependKey, $__custosStringPrependValue);
            $result = '';
            foreach ($fragments as $fragment) {
                $result = $fragment.$result;
            }

            return $result;
        }
    }
    unset($__custosStringPrependKey, $__custosStringPrependValue);

    return \implode('', \array_reverse($fragments));
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
