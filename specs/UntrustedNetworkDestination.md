---
id: UntrustedNetworkDestination
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedNetworkDestination

## Summary

Detect request-derived destination reaching curl, URL stream reads or equivalent network sinks without a proven outbound destination policy.

## Detection

- D1. Report request-derived destination reaching curl, URL stream reads or equivalent network sinks without a proven outbound destination policy. The sinks are:
  - `curl_exec` on a handle whose effective URL is request-derived. The URL is the `curl_init` argument, replaced in execution order by every dominating `curl_setopt($h, CURLOPT_URL, …)` and by the `CURLOPT_URL` entry of every dominating `curl_setopt_array` call whose option array is a literal. The last such assignment decides, so a later fixed URL clears an earlier request-derived one. An option array that cannot be read as a literal changes nothing.
  - `file_get_contents`, `fopen`, `readfile`, `file` (the filename) and `copy` (the source), when the request can choose a remote stream: either the request-derived value supplies the first bytes of the name, and with them the scheme, or the name starts with a literal `http://`, `https://`, `ftp://` or `ftps://` and the origin is not fixed (D4).
  - a call to a project function whose summary shows the argument reaching `curl_init` or a `CURLOPT_URL` assignment, through `curl_setopt` or the literal option array of `curl_setopt_array`.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required. The option constant is resolved too: `\CURLOPT_URL` and an unqualified name falling back to the global constant both count; a namespaced constant with the same short name does not.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases, recursion or code too complex to analyze cannot establish definite facts.
- D4. The leading operand of a destination is found by looking through parentheses, the left side of concatenations, the first part of an interpolated string and variables with a single reaching value. The origin is fixed when that operand is literal text spelling a scheme, `://`, a non-empty authority and the `/`, `?` or `#` that ends it. The closing delimiter is required: without it a later operand could still extend or replace the host. A variable is followed to its reaching assignment only when nothing in its scope can change it behind its plain assignments, anywhere and in any statement order: `++` or `--` on it or on one of its elements; a `catch`, `foreach` key or value binding it; a reference to it (a by-reference assignment on either side, a by-reference `foreach` over it, a by-reference array item, a by-reference capture by a nested closure, or an argument, other than the inspected argument itself, that a resolved callee binds by reference or that a callee custos cannot resolve receives); a write naming its target at run time (a variable variable, `extract()`, one-argument `parse_str()` or `mb_parse_str()`, `include`/`require`, `eval`); or a `$GLOBALS` access other than a literal entry naming another variable. A `global` or `static` declaration of it, or a by-reference capture by the closure that is the scope, removes the proof too. In top-level code, where locals are globals, a `global` declaration naming it in any function of the file, or a `$GLOBALS` access anywhere in the file, does as well. The same holds for every local whose value an assignment stores into it, whatever the assigned expression computes, directly or through further assignments. Otherwise the report is kept.

Project method wrappers are followed only when a single visible declaration is fixed by a final receiver class, a final method, or a private method accessible at the call. Open overridable methods, ambiguous declarations, conditional class bodies and trait bodies do not establish a wrapper sink. Static calls must name a static method. These contracts compose through nested project wrappers and refresh when class or method dispatch metadata changes.

Numeric array values retain their network-destination provenance through wrappers: numerical content alone does not validate an outbound destination.

## Exceptions (no report)

- E1. Fixed destinations, policy validating schemes/resolved addresses/redirects, non-network local streams and unknown flows are excluded. In particular:
  - a destination with a fixed origin (D4), whatever request data follows in the path, query or fragment;
  - a destination that is a `match` expression (directly or through a variable with a single reaching value) whose every arm is a string literal, a concatenation starting with a fixed origin, a `throw`, or a nested `match` of the same shape. Arms are judged syntactically; an arm that is a variable is not proven. A `match` followed by a concatenated suffix is not covered;
  - a stream name whose leading operand is other literal text (a local path, a non-network wrapper), is not request-derived, or cannot contain `://`: an integer, float or boolean cast, or a call to `intval`, `floatval`, `basename`, `urlencode` or `rawurlencode`.
- E1b. Request data that only reaches the text or pattern a replacing builtin searches for (the `search` argument of `str_replace()` and `str_ireplace()`, the `pattern` of `preg_replace()`) does not reach the result: that text is removed, never copied into it. The replacement and the subject still carry it.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.
- E3. Request data that a `switch` compared with constant labels is the matched label inside an arm reached only through string labels that do not read as numbers (not empty and not starting, after whitespace, with a digit, a sign or a dot), and after the switch when every other way out replaced it or left the scope: `switch ($sort) { case 'name': case 'date': break; default: $sort = 'name'; }` validates `$sort`. A numeric, empty, boolean or null label, a label expression, a fall-through from another arm, a `default` arm and any other subject prove nothing. The subject is a plain variable or an element of a request superglobal read under one constant key (`switch ($_GET['action'])`, not `$_FILES`); the element is the matched label only while nothing that may run code is evaluated: a call, an object creation, an assignment, an `unset`, or the use of a local variable, property, offset of a local or class constant ends it, as does a reference to the superglobal. A `switch (true)` reads each case expression like the condition of an `if`/`elseif` chain.
- E3b. A plain variable strictly identical to a string or number literal is that literal where the test is proven to hold, in either operand order: `$f === 'report.txt'`, an allow-list of such tests of the same variable joined by `||` (`$f === 'report.txt' || 'summary.txt' === $f`), or its rejection joined by `&&` that failed (`if ($f !== 'report.txt' && $f !== 'summary.txt') { return; }`), including as a statement guard (`(...) or die();`), and inside a `match` arm whose conditions are such literals, when the match reads the variable itself and every condition before the arm's is a literal too, or `null`, `true`, `false` or a negated number (any other may have written the variable). An alternative that tests another variable, another operator or a non-literal value proves nothing, and past the branch the variable holds the request data again.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: error.
- Message: `Validate the outbound network destination and redirects.`

## Fix

None: outbound allowlists, DNS and redirect handling are deployment-specific.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

From PHP 8.6 a partial application (`exec($cmd, ...)`) counts as the call each use of the closure makes: the arguments it binds are checked, and an argument left to a `?` or a trailing `...` comes with each call, unknown.

## Examples

```php
<?php
$ch = curl_init($_GET['url']); <error descr="Validate the outbound network destination and redirects.">curl_exec($ch)</error>;

$h = curl_init();
curl_setopt_array($h, [\CURLOPT_URL => $_GET['feed']]);
<error descr="Validate the outbound network destination and redirects.">curl_exec($h)</error>;

$page = <error descr="Validate the outbound network destination and redirects.">file_get_contents('http://' . $_GET['mirror'] . '/index.json')</error>;

// Not reported: the origin is written in the source.
$fixed = curl_init('https://api.example.test/search?q=' . urlencode($_GET['q']));
curl_exec($fixed);
readfile('/srv/exports/' . $_GET['name']);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
