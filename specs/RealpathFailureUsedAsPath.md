---
id: RealpathFailureUsedAsPath
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# RealpathFailureUsedAsPath

## Summary

Identify concatenation of an unchecked realpath result followed by consumption by a resolved filesystem path API; require local exact provenance.

## Detection

- D1. Report concatenation of an unchecked realpath result followed by consumption by a resolved filesystem path API; require local exact provenance.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D4. A result counts as checked when a test on the same `realpath` value rejects `false` on every path to the consuming call. The test may be a strict or loose comparison with `false`, plain truthiness (`$root`, `!$root`), `empty($root)`, the builtin `is_string($root)`, or an assignment tested in place (`if (!($root = realpath($p)))`). It applies as:
  - the branch of an `if`/`elseif`/`else`, `while` body or ternary arm that runs only for a non-false result;
  - the right operand of `&&`/`and` (left proves non-false) or `||`/`or` (left being false proves non-false);
  - an earlier statement of an enclosing block that leaves it on failure: an `if` whose first branch always terminates, or `test || throw …` (PHP 8.0+), `test or exit`/`die`, `failed && exit`.
  - Composition is exact: inside a condition, a test protects the true branch only as a top-level `&&` conjunct and the false branch (or a terminating guard) only as a top-level `||` disjunct. `if ($root || $other)` and `if (!$root && $other) { return; }` prove nothing.
  - The check may sit between the concatenation and the consuming call when the joined string was stored in a variable first.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E3. `assert()` is not a check: assertions may be compiled out in production, so the finding stays. A test on a different variable, on a value reassigned since the test does not count either.
- E2. Both `@custos-ignore RealpathFailureUsedAsPath` and `@noinspection RealpathFailureUsedAsPath` suppress this native rule.
- E4. A value the shared flow analysis proves is not the failure value at the use is never reported, whatever form the proof takes: a test in an enclosing branch, loop condition or short-circuit operand, an early exit, a statement that leaves on the failing outcome (`$v !== false or exit;`, `$v or throw …;`, `$v ?: throw …;`), a failing branch that ends in a call that never returns (a callee declared `never`, a function or a final or private method every path of which throws or exits, or, in a class that extends PHPUnit's `TestCase` when PHPUnit itself is not indexed, `fail()`, `markTestSkipped()` or `markTestIncomplete()` called on `$this`, `self`, `static` or `parent`), a test stored in a boolean and tested later while neither the boolean nor the tested variable has been written, and, on PHP 8.0 and later outside any `try` with a `catch`, a builtin call that returned after receiving the value for a parameter that only accepts arrays, objects (any class, such as `GdImage`) or callables, or one PHP checks as a resource (the handle of `fread()` or `fwrite()`): such a call throws a `TypeError` for `false`. A `switch (true)` case is read like the condition of an `if`/`elseif` chain; in a `switch` on the variable itself with constant labels, the cases after a `false` or `null` label and the `default` hold a value that is neither, as does a `true` case. Positions PHP may skip prove nothing: the right side of `??=`, the arguments of a null-safe call and anything chained after `?->`. A null-safe call to a never-returning method does not end the path, and `f(...)` creates a closure without calling `f`. An arm of `match (true)` is read like a `switch (true)` case; an arm that throws, exits or calls a function that never returns takes no part in what holds after the `match`. `|` and `&` between two tests are read like `||` and `&&` for the outcome that fixes both operands (a false `|`, a true `&`), and a strict `in_array($v, [...], true)` over literals that include neither `false` nor `null` excludes both where it holds. `goto` jumps are followed, including a jump out of a `try` or `catch` block, which runs the `finally` blocks it leaves on its way. Where a `goto` label is written before the use, and after the place where its scope first names the checked variable, a variable that can hold the same value, or code that may write any variable (`extract`, `compact`, `get_defined_vars`, `parse_str` given one argument, a variable variable, `$GLOBALS`, `eval`, an included file), a jump can land between a guard and the use: only what the flow analysis establishes counts there, and a guard recognized by where it is written proves nothing. Two variables can hold the same value when one is written from the other by a plain assignment, an assignment by reference or `??=`, when a `foreach` takes one out of the other, or through a chain of those; in the value assigned, the receiver and the arguments of a call, the operands of an operator other than `??`, the variables a string embeds and an element key do not count, and a statement that only reads (`echo $prefix . $parts['host'];`) ties nothing. A parameter is named from the start of the function, and a checked expression that reads `$this` or no variable counts every label before it. In a scope the flow analysis does not follow (one that evaluates or includes code, which may write any variable) a guarded use after such a label is therefore reported. A generator is followed: while it is suspended at a `yield`, the code that consumes it may write only what an unknown call may write, and, when the generator returns by reference, the variable it yields. A label written before all of that, such as a `retry:` label ahead of the `try` that produces and checks the value, changes nothing, whatever else the function reads beside the checked value; at file level every label written before the use counts. What was established of a `static` local holds until the next call, or code that runs without a call being written (an object converted to text, a magic property or offset access, the destructor of an object a variable held when it is given another value), that may enter the function again and assign the variable. A call of PHP's own counts as such when it may run code of the project: it is given a callback other than the name of a PHP function that only computes on text and numbers and raises no warning whatever text it is given (a closed list: `strlen`, `trim`, `intval` and the like, not `hexdec`, `abs` or `chr`, which warn about text that is no number), an object it may convert, a class name it loads (`method_exists($name, 'm')`, `is_callable('A::b')`, `defined('A::B')`, `class_alias($name, 'B')`, `new ReflectionClass($name)`, `$arrayObject->setIteratorClass($name)`), a class to construct (`$statement->fetchObject('Row')`) or a filter that one of PHP's own `FILTER_…` constants does not name, which may be the one that calls back, or it runs what was registered earlier (an error, session or output-buffer handler, the callbacks of a cURL transfer or an XML parser, an iterator wrapped in another, a filter added to a stream). A warning that a PHP function raises by itself when called directly (`hex2bin` given an odd number of digits, a file that cannot be read) is not counted, although the error handler of the project receives it. This limits every guard form of this specification, not only the ones the flow analysis reads.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Reject canonicalization failure before joining paths.`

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
$root = realpath($path); <warning descr="Reject canonicalization failure before joining paths.">file_get_contents($root . '/config.json')</warning>;
```

Valid case:

```php
<?php
$root = realpath($path); if ($root === false) { throw new RuntimeException(); } file_get_contents($root . '/config.json');
```

Also valid, the failure is rejected by other test shapes:

```php
<?php
function load(string $path) {
    $root = realpath($path);
    if (!$root || !is_dir($root)) {
        return null;
    }
    return file_get_contents($root . '/config.json');
}
function probe(string $path) {
    $root = realpath($path);
    return is_string($root) ? is_file($root . '/config.json') : false;
}
```

Still a finding, the test does not cover every path:

```php
<?php
function load(string $path, bool $force) {
    $root = realpath($path);
    if ($root || $force) {
        return file_get_contents($root . '/config.json');
    }
    return null;
}
```

### Joined producers

When several assignments reach a use, each producer is checked on its own: an
unguarded eligible producer is still reported when other paths use another API
or are guarded, and an irrelevant variant cannot hide a later eligible call. A
path whose value does not come from a known call establishes nothing. When the
producers cannot be tracked, nothing is reported.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
