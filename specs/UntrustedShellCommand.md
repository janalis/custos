---
id: UntrustedShellCommand
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedShellCommand

## Summary

Detect request-derived data reaching a shell-command sink in syntax-capable position without proven appropriate argument escaping or strict validation.

## Detection

- D1. Report request-derived data reaching a shell-command sink in syntax-capable position without proven appropriate argument escaping or strict validation.
- D1a. Shell-command sinks are the first (`command`) argument of resolved builtin `system`, `exec`, `shell_exec`, `passthru`, `popen` and `proc_open`, and the text of a backtick command expression, which PHP runs exactly like `shell_exec`. A call to a project function is a sink when its summary forwards an argument, or request data it reads itself, to one of these sinks: `proc_open` and a backtick command count there like the other four, except a `proc_open` the function gives an argument vector (E1).
- D1b. Decide per operand whether request data can become command text. Concatenation, interpolation and `??` carry any of their operands; a conditional or `match` expression carries only its result operands, never its condition or subject; a variable with a single reaching assignment carries what that assignment carries. Every other request-derived operand carries its data unless E1 or E3 applies. A variable is followed to its reaching assignment only when nothing in its scope can change it behind its plain assignments, anywhere and in any statement order: `++` or `--` on it or on one of its elements; a `catch`, `foreach` key or value binding it; a reference to it (a by-reference assignment on either side, a by-reference `foreach` over it, a by-reference array item, a by-reference capture by a nested closure, or an argument, other than the inspected argument itself, that a resolved callee binds by reference or that a callee custos cannot resolve receives); a write naming its target at run time (a variable variable, `extract()`, one-argument `parse_str()` or `mb_parse_str()`, `include`/`require`, `eval`); or a `$GLOBALS` access other than a literal entry naming another variable. A `global` or `static` declaration of it, or a by-reference capture by the closure that is the scope, removes the proof too. In top-level code, where locals are globals, a `global` declaration naming it in any function of the file, or a `$GLOBALS` access anywhere in the file, does as well. The same holds for every local whose value an assignment stores into it, whatever the assigned expression computes, directly or through further assignments. Otherwise the report is kept.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases, recursion or code too complex to analyze cannot establish definite facts.

Project method wrappers are followed only when a single visible declaration is fixed by a final receiver class, a final method, or a private method accessible at the call. Open overridable methods, ambiguous declarations, conditional class bodies and trait bodies do not establish a wrapper sink. Static calls must name a static method. These contracts compose through nested project wrappers and refresh when class or method dispatch metadata changes.

A wrapper dependency that reads only array values preserves the numeric safety of an array whose values are all numbers, booleans or null. Array keys, whole-array formatting and mixed key/value dependencies remain untrusted; numeric conversion of extracted keys can establish safety again. Return and reference-output dependencies preserve the same distinction.

## Exceptions (no report)

- E1. Resolved argument-vector execution, escaped arguments with validated option policy, constant commands and unknown flows are excluded. `proc_open` whose command is an array literal, a variable holding one or an array-typed expression is argument-vector execution. A command assembled only from constants selected by request data (for example `match` arms or conditional branches that are all literals) is a constant command.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

- E3. Known boolean or numeric scalar output and resolved builtin `md5`, `sha1`, `hash` or `hash_hmac` hexadecimal output cannot inject the target text syntax. Raw binary or unknown output modes retain source taint. Neither can `sprintf` or `vsprintf` with a literal format whose conversions are all numeric (every one but `%s` and `%c`): `sprintf('… %d', $_GET['id'])` holds the text of the format and a number. These narrow text proofs do not establish URL or filesystem-path authorization.
- E4. Under E3, numeric scalar output covers: integer, float and boolean casts; the results of `-`, `*`, `/`, `%` and `**` and of unary `+` and `-`, which yield a number or fail; a resolved builtin call whose declared result on the configured PHP version consists only of integer, float, boolean and null (such as `strlen`, `count` or `strpos`); and `+` when at least one operand is a literal or such a builtin call. `+` between two operands that may both be arrays is an array union that keeps request-derived elements and is not excluded. Bitwise operators on strings produce strings and are not excluded.
- E5. A wrapper call is not reported when every request-derived argument written at the call is excluded by E1, E3 or E4.
- E6. Request data that a `switch` compared with constant labels is the matched label inside an arm reached only through string labels that do not read as numbers (not empty and not starting, after whitespace, with a digit, a sign or a dot), and after the switch when every other way out replaced it or left the scope: `switch ($sort) { case 'name': case 'date': break; default: $sort = 'name'; }` validates `$sort`. A numeric, empty, boolean or null label, a label expression, a fall-through from another arm, a `default` arm and any other subject prove nothing. The subject is a plain variable or an element of a request superglobal read under one constant key (`switch ($_GET['action'])`, not `$_FILES`); the element is the matched label only while nothing that may run code is evaluated: a call, an object creation, an assignment, an `unset`, or the use of a local variable, property, offset of a local or class constant ends it, as does a reference to the superglobal. A `switch (true)` reads each case expression like the condition of an `if`/`elseif` chain.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: error.
- Message: `Keep untrusted input out of shell command syntax.`

## Fix

None: executable, option boundaries and allowed arguments require explicit policy.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

From PHP 8.6 a partial application (`exec($cmd, ...)`) counts as the call each use of the closure makes: the arguments it binds are checked, and an argument left to a `?` or a trailing `...` comes with each call, unknown.

## Examples

```php
<?php
<error descr="Keep untrusted input out of shell command syntax.">system('viewer ' . $_GET['path'])</error>;
$listing = <error descr="Keep untrusted input out of shell command syntax.">`ls {$_GET['dir']}`</error>;
<error descr="Keep untrusted input out of shell command syntax.">proc_open('convert ' . $_GET['file'], [], $pipes)</error>;

// Not reported: the request only selects a constant, or contributes a number.
$mode = match ($_GET['mode']) { 'full' => '--full', default => '--quick' };
system('backup ' . $mode);
system('head -c ' . strlen($_POST['body']) . ' /dev/zero');
proc_open(['convert', $_GET['file']], [], $pipes);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
