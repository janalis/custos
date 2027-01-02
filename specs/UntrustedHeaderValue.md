---
id: UntrustedHeaderValue
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedHeaderValue

## Summary

Detect request-derived data reaching a response-header value without a dominating CR/LF rejection or safe construction summary.

## Detection

Bounded pure callbacks can select conditional returns, ternary arms and
short-circuited boolean or null-coalescing operands from proven values. Skipped
operands do not run. Byte-string length and default whitespace trimming may
participate when their string inputs are proven. Immutable literal-array defaults
and read-only known-key projections preserve individual field provenance.
Literal-array keys retain PHP numeric-string distinctions; warning-producing
key conversions establish no pure contract.
Sealed array packs in pure wrapper calls follow PHP argument ordering, names and
version requirements. Unknown bindings, mutation, reference entries and observable
object or resource lifetimes establish no structural refinement.
Pure PHP 8 match expressions compare proven scalars strictly and select the first
matching arm or the default; an unmatched expression establishes no result.
Quiet offset queries distinguish a missing entry from a present null entry:
coalescing and isset treat both alike, while array_key_exists tests presence.
Pure wrappers may compose visible static methods with a closed target, excluding
late static dispatch. An initialized scalar accumulator, one pure assignment per
foreach iteration and a final accumulator return may be evaluated over a proven
finite scalar array in insertion order. References, mutation and unknown elements
establish no reduction result.
A proven present array is non-null for isset and coalescing, with its field
provenance retained. Finite plain arrays support normal counting and strict
scalar membership tests. Scalar reductions may use explicit local keys and
addition or concatenation assignment, retaining exact key types and insertion
order. Pure methods may delegate through the current instance to a visible
closed helper that does not read or write receiver state. Unknown receivers,
object lifetimes, reference bindings and loose comparisons establish no proof.

- D1. Report request-derived data reaching a response-header value without a dominating CR/LF rejection or safe construction summary.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases, recursion or code too complex to analyze cannot establish definite facts.
- D4. A CR/LF rejection is recognized for a variable when the tested expression still carries the single assignment that reaches the header value, and the conditions guarding the use prove the test found no line break: the branch of an `if`/`elseif`/`else` chain, a ternary or `match (true)` arm, or the right operand of `&&`/`||` entered only then, or code after an `if` whose branch for a line break always leaves (`exit`, `return`, `throw`, `break`, `continue`), with or without other arms. The test result may also be kept in a local and tested there. A jump label between the test and the use voids it.
- D5. The accepted line-break tests are a two-argument builtin `preg_match` with a literal, modifier-free pattern made of one character class holding exactly CR and LF (delimiter `/`, `#` or `~`, single- or double-quoted), and a two-argument builtin `strpbrk` whose literal character list contains both bytes. They may be used bare, negated with `!`, compared with `===`, `==`, `!==`, `!=` against `0`, `1` (`preg_match` only) or `false` in either operand order, written as `preg_match(...) > 0`, and combined through `||` (rejecting guard) or `&&` (accepting branch). The paired `str_contains` checks and the `preg_match(...) === 0` forms established by the shared flow analysis remain accepted.
- D6. The header value is examined structurally: a concatenation or interpolated string is safe when every part is; a ternary when both results are; a `match` when every arm result is (the subject and arm conditions only select, and a throwing arm yields nothing); a variable when its single reaching assignment is. The walk is bounded to 32 nested steps; deeper values keep the report. A variable is followed to its reaching assignment only when nothing in its scope can change it behind its plain assignments, anywhere and in any statement order: `++` or `--` on it or on one of its elements; a `catch`, `foreach` key or value binding it; a reference to it (a by-reference assignment on either side, a by-reference `foreach` over it, a by-reference array item, a by-reference capture by a nested closure, or an argument, other than the inspected argument itself, that a resolved callee binds by reference or that a callee custos cannot resolve receives); a write naming its target at run time (a variable variable, `extract()`, one-argument `parse_str()` or `mb_parse_str()`, `include`/`require`, `eval`); or a `$GLOBALS` access other than a literal entry naming another variable. A `global` or `static` declaration of it, or a by-reference capture by the closure that is the scope, removes the proof too. In top-level code, where locals are globals, a `global` declaration naming it in any function of the file, or a `$GLOBALS` access anywhere in the file, does as well. The same holds for every local whose value an assignment stores into it, whatever the assigned expression computes, directly or through further assignments. Otherwise the report is kept.

- D7. A known callback invoked by a complete finite filter can carry unsafe header uses through a wrapper. Callback arguments follow the filter's value-only, key-only or combined mode. Unknown targets, incomplete argument packs and unsupported callback bindings establish no such proof.

A complete finite reduction can carry unsafe header uses from its callbacks
through a wrapper. The accumulator follows insertion order and starts with the
explicit initial value, or null when omitted. Unknown membership, callback
targets, references and unsupported bindings establish no reduction proof.

Callbacks that complete without a value, or with a bare return, produce null.
A filter may therefore discard every entry while still reaching unsafe header
uses in the callback. Proven primitive argument and return conversions can
refine predicates, respecting callback invocation rules and definition
strictness. Pure bounded accumulator expressions may refine a later predicate;
uncertain conversions and arithmetic establish no constant result.

## Exceptions (no report)

- E1. Constant values, validated finite choices, established CR/LF rejection and unknown flows are excluded.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

- E3. Known boolean or numeric scalar output and resolved builtin `md5`, `sha1`, `hash` or `hash_hmac` hexadecimal output cannot inject the target text syntax. Raw binary or unknown output modes retain source taint. Neither can `sprintf` or `vsprintf` with a literal format whose conversions are all numeric (every one but `%s` and `%c`): `sprintf('… %d', $_GET['id'])` holds the text of the format and a number. These narrow text proofs do not establish URL or filesystem-path authorization.
- E4. Results that are numbers or booleans whatever bytes the input holds: resolved builtins returning an integer or boolean (`strlen`, `mb_strlen`, `count`, `crc32`, `ord`, the `strcmp` and `strpos` families, `substr_count`, `levenshtein`, `similar_text`, `in_array`, `array_key_exists`, `str_contains`, `str_starts_with`, `str_ends_with`, every `ctype_*` and `is_*` function), unary `+`/`-`, and binary `-`, `*`, `/`, `%`, `**`. Binary `+` qualifies only when one operand is provably not an array (a literal, an `(int)`, `(float)`, `(bool)` or `(string)` cast, or one of those builtin calls): `array + array` is a union that keeps request strings.
- E4a. Results of the resolved builtins `urlencode`, `rawurlencode`, `base64_encode`, `bin2hex` and `http_build_query`: their output alphabets hold no line break whatever the input (`http_build_query` URL-encodes every key and value and joins them with `=` and its separator), so `header('Location: /search?' . http_build_query($_GET))` cannot inject a header. For `http_build_query` this holds only when its numeric prefix and separator are omitted or string literals without a line break; a request-derived separator keeps the report. The same holds for `json_encode` when its flags are omitted or known constants without `JSON_PRETTY_PRINT`: JSON escapes carriage returns and line feeds inside strings, and only pretty printing puts line breaks between members.
- E5. A guard proves nothing, and the report is kept, when the value is reassigned after it on any path, when it tests another value or a transformed copy, when its body can fall through, when the pattern has modifiers, a negated or wider class, or only one of the two bytes, or when `preg_match` receives an offset.
- E6. Request data that a `switch` compared with constant labels is the matched label inside an arm reached only through string labels that do not read as numbers (not empty and not starting, after whitespace, with a digit, a sign or a dot), and after the switch when every other way out replaced it or left the scope: `switch ($sort) { case 'name': case 'date': break; default: $sort = 'name'; }` validates `$sort`. A numeric, empty, boolean or null label, a label expression, a fall-through from another arm, a `default` arm and any other subject prove nothing. The subject is a plain variable or an element of a request superglobal read under one constant key (`switch ($_GET['action'])`, not `$_FILES`); the element is the matched label only while nothing that may run code is evaluated: a call, an object creation, an assignment, an `unset`, or the use of a local variable, property, offset of a local or class constant ends it, as does a reference to the superglobal. A `switch (true)` reads each case expression like the condition of an `if`/`elseif` chain.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: error.
- Message: `Reject line breaks and validate this header value.`

## Fix

None: header-specific validation must preserve application meaning.

Supported finite predicates may discard an entry when every normal return is
falsy, including different falsy values and implicit null. Apply declared return
conversions before comparing truth outcomes; mixed truth stays uncertain.
Preserve unsafe callback uses even when no entries remain. A known scalar result
may come from warning-free primitive arithmetic, literal defaults, unchanged
scalar captures or resolved pure wrappers. Keep separate factory invocations
independent and reject uncertain calls, conversions, references and mutable state.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

From PHP 8.6 a partial application (`exec($cmd, ...)`) counts as the call each use of the closure makes: the arguments it binds are checked, and an argument left to a `?` or a trailing `...` comes with each call, unknown.

## Examples

```php
<?php
<error descr="Reject line breaks and validate this header value.">header('X-Label: ' . $_GET['label'])</error>;

$label = $_GET['label'];
if (preg_match('/[\r\n]/', $label)) {
    exit;
}
header('X-Label: ' . $label); // not reported: line breaks were rejected

header('Content-Length: ' . strlen($_POST['body'])); // not reported: integer result

$direction = match ($_GET['sort']) { 'desc' => 'DESC', default => 'ASC' };
header('X-Sort: ' . $direction); // not reported: only literals can be selected
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
