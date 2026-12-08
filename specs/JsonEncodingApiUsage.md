---
id: JsonEncodingApiUsage
group: Type compatibility
kind: semantic
needs: [names, index, stubs]
php: { min: "", max: "" }
---

# JsonEncodingApiUsage

## Summary

`json_decode()` without its second argument silently returns `stdClass`
objects, which readers often confuse with arrays; and both `json_decode()` and
`json_encode()` report failures only through `json_last_error()` unless the
`JSON_THROW_ON_ERROR` flag (PHP 7.3+) is passed. This rule asks for an explicit
decoding target and for exception-based error handling.

## Detection

Visit every function call whose name (last segment, compared
case-insensitively as PHP does) is `json_decode` or `json_encode`.

- **D0** The call must resolve to the global built-in function
  (`\json_decode` / `\json_encode`): a fully-qualified call, an unqualified
  call in the global namespace, or an unqualified call in a namespace where no
  function of that name is declared in the namespace (fallback to global).
  A call resolving to a user function `Some\Ns\json_decode` is ignored.
- Argument lookup below ("argument *name* at position *i*") means: the
  argument passed by name `name:` if present, otherwise the positional
  (unnamed) argument at zero-based index `i`. PHP parameter names are
  `json_decode(json, associative, depth, flags)` and
  `json_encode(value, flags, depth)`.

### Decoding target (`json_decode` only)

- **D1** Option `HARDEN_DECODING_RESULT_TYPE` is on, the call has at least one
  argument, and there is no argument `associative` at position 1 (neither
  positional second argument nor `associative:` named argument). Report
  kind T, unless the flags already choose the target (D1a).
- **D1a** (custos) With no `associative` argument the value is `null`, and
  the `JSON_OBJECT_AS_ARRAY` flag then decides. The `flags` argument, when
  present, is read syntactically: parentheses are looked through, a `|`
  chain is *present* as soon as one operand is the global constant
  `JSON_OBJECT_AS_ARRAY`, and *absent* when every operand is the literal `0`
  or one of the other built-in decoding flags (`JSON_BIGINT_AS_STRING`,
  `JSON_INVALID_UTF8_IGNORE`, `JSON_INVALID_UTF8_SUBSTITUTE`,
  `JSON_PARTIAL_OUTPUT_ON_ERROR`, `JSON_THROW_ON_ERROR`) resolving to the
  global constant. Anything else (variables, calls, other operators, other
  constants or numbers) is *unknown*. *Present* → no kind T (E7);
  *unknown* → kind T without a fix (F1c).

### Error handling (`json_decode` and `json_encode`)

- **D2** Option `HARDEN_ERRORS_HANDLING` is on, the project PHP level is
  **≥ 7.3**, and the call has at least one argument.
- **D3** The subject argument exists: `json` at position 0 for
  `json_decode`, `value` at position 0 for `json_encode`.
- **D4** Let `F` be the flags argument: `flags` at position 3 for
  `json_decode`, `flags` at position 1 for `json_encode`. Report kind E unless
  `F` exists and *carries a strict flag* (D5).
- **D5a** If value discovery on `F` (D5) gives an *unknown* result (a
  variable on the path is also incremented/decremented or compound-assigned
  in its scope, e.g. `$flags = 0; $flags |= JSON_PRETTY_PRINT;` — custos
  refinement, see Divergences), kind E is **not** reported for that call.
- **D5** `F` carries a strict flag when *value discovery* (as defined in the
  `CallableMethodValidity` spec: parentheses stripped, ternary / `??`
  branches, function-local assignments and parameter defaults, property
  defaults, class constants, global constants resolved to their `define()`
  value including stub constants; top-level variables yield nothing) on `F`
  yields **exactly one** value `V`, and:
  - `V` is a number literal (or `-` + number literal) whose source text is
    exactly `4194304` (`JSON_THROW_ON_ERROR`) or `512`
    (`JSON_PARTIAL_OUTPUT_ON_ERROR`); or
  - `V` is a bare constant reference named exactly (case-sensitive)
    `JSON_THROW_ON_ERROR` or `JSON_PARTIAL_OUTPUT_ON_ERROR`; or
  - `V` is any other expression (e.g. `A | B`, a call) that contains, at any
    depth, a constant reference with one of those two names.
  Zero values (unknown parameter, unresolvable constant, top-level variable)
  or several values (ternary with different branches) → not strict → report.

  Consequences: `JSON_THROW_ON_ERROR` written directly resolves through the
  stubs to `4194304` → strict; `$opts | JSON_THROW_ON_ERROR` → strict;
  a local `$f = JSON_PARTIAL_OUTPUT_ON_ERROR;` then `$f` → strict;
  `define('MY_FLAGS', JSON_THROW_ON_ERROR | JSON_HEX_TAG)` then `MY_FLAGS` →
  strict; a class constant with such a value → strict; `JSON_PRETTY_PRINT`
  alone → not strict.

Both kinds may be reported on the same call (T first, then E), each with its
own fix.

## Exceptions (no report)

- **E1** Calls with no arguments.
- **E2** Calls resolving to a non-global function of the same name.
- **E3** `json_decode` with an explicit second / `associative:` argument (any
  value) — no kind T.
- **E4** Kind E is never reported below PHP 7.3, or when the flags argument
  carries a strict flag (D5).
- **E5** Kind E: if `json`/`value` cannot be found (e.g. only named arguments
  with other names), nothing is reported.
- **E6** (custos) Calls with an unpacked argument (`json_decode(...$args)`,
  `json_encode($v, ...$rest)`) and first-class callable syntax
  (`json_decode(...)`): the arguments actually bound are not visible, so
  neither kind is reported.
- **E7** (custos) `json_decode` whose flags provably set
  `JSON_OBJECT_AS_ARRAY` (D1a) — no kind T.
- **E8** (custos, see Divergences) Kind E when the code tests the result
  for failure where it is produced: the call itself (or the ternary it is
  a branch of, `$x = $ok ? json_decode($s, true) : [];`), the plain assignment
  storing it in a variable, or that variable's first occurrence after the
  assignment in the same function, or in the file's top-level code for a
  call written there (not inside a nested function, closure
  or class, and not written again there; an `if ($var instanceof C) { … }`
  without `elseif` or `else` is skipped, since the failure value is no
  instance and never enters it), parentheses aside, is
  - the condition of a ternary (`?:` included), `if`, `elseif` or `while`;
  - an operand of `&&`, `||`, `and` or `or`, tested for truth like a
    condition (`$data || throw new \RuntimeException();`,
    `$ready && $data`);
  - the operand of `!` or the argument of `empty()`;
  - compared with `==`, `!=`, `===` or `!==` to `false` or `null`;
  - the left operand of `instanceof`, which the failure value never
    satisfies (`if (!$data instanceof \stdClass) { return null; }`,
    `$data instanceof Node && $data->ok ? $data : null`);
  - the argument of a type test: `is_array`, `is_string`, `is_object`,
    `is_null`, `is_bool`, `is_int`, `is_float`, `is_scalar`,
    `is_iterable` or `is_countable`;
  - for `json_decode`, outside a `try` with a `catch`, the argument of a
    parameter declared `array` alone: of one of PHP's own functions on PHP
    8.0 and later (`array_keys(json_decode($s, true))`), or of a function
    of the project or a static method named through a class name, `self`
    or `parent`, which no override may widen
    (`self::fromArray(json_decode($json, true))`): the failure value `null`
    is a `TypeError` there; so is an element or
    property read on the result (`array_column($item['rows'], 'id')`),
    `null` too when the decode failed;
  - for `json_encode`, the text (`json` argument, parentheses and `@`
    aside) of a `json_decode` whose own failure is tested where it is
    produced as above, or whose flags hold `JSON_THROW_ON_ERROR`
    (`array_keys(json_decode(json_encode($x), true))`): a failed encode
    gives the empty text, which that decode rejects;
  - the value checked by a PHPUnit assertion PHPUnit itself declares
    (found in its `Assert` or `TestCase` class) that fails on both
    failure values: `assertIsArray`, `assertIsObject`, `assertIsString`,
    `assertIsIterable`, `assertIsCountable`, `assertNotEmpty` (first
    argument), `assertInstanceOf`, `assertArrayHasKey`,
    `assertArrayNotHasKey`, `assertCount`, `assertNotCount`,
    `assertContains` or `assertNotContains` (second argument: the array,
    countable or iterable they need), passed by position; also
    `assertNotNull` and `assertFalse` for `json_decode`, `assertNotFalse`
    for `json_encode`, and `assertTrue` for both; also `assertSame`, and `assertEquals` with its
    `assertEqualsCanonicalizing` and `assertEqualsIgnoringCase` variants,
    when the other of their first two arguments, passed by position, is a
    literal the failure value does not match: for `assertSame` any array,
    string or number literal or boolean constant other than the failure
    value (`assertSame(['a' => 1], json_decode($s, true))`), for the loose
    assertions only a non-empty array, a string other than `''` and `'0'`, a
    non-zero number or `true`, since `null` and `false` loosely equal the
    other empty values. A local variable counts as such a literal when
    every value that may reach the read is one (`$expected = ['a' => 1];
    $this->assertEquals($expected, json_decode($s, true));`) and nothing
    changes it in place: no element written or read, and no other read
    passed as an argument. A variable a closure takes by value from such a
    local variable counts the same way when the closure, too, neither
    writes it, nor writes or reads its elements, nor passes another read
    of it as an argument. For `assertSame`, a parameter (or a variable a
    closure takes by value from one, or an arrow function reads from one)
    that nothing writes counts too when its declared type is a single type
    other than `mixed` and `null`, and for `json_encode` other than `bool`
    and `false`, without a `null` default: `assertSame($locales,
    json_decode($s, true))` with `array $locales`. When PHPUnit itself is not indexed (installed outside
    the analyzed tree, as symfony/phpunit-bridge does), the same
    assertions called on `$this`, `self`, `static` or `parent` count in a
    class whose ancestors lead, outside the index, to PHPUnit's `TestCase`
    and that declares no method of that name itself; for `json_decode`
    also the second argument of the PHPUnit assertions that declare it a
    string, where `null` errors the test: `assertStringContainsString`,
    `assertStringNotContainsString` (and their `IgnoringCase` forms),
    `assertStringStartsWith`, `assertStringStartsNotWith`,
    `assertStringEndsWith`, `assertStringEndsNotWith`,
    `assertMatchesRegularExpression` and
    `assertDoesNotMatchRegularExpression`;
  - for `json_decode` (whose failure value is `null`), an argument of
    `isset()` or the left operand of `??`.
  - for `json_decode`, the base of an element or property read (through
    any chain of them) that is itself an argument of `isset()` or
    `empty()` or the left operand of `??`: `$docs[0]['tags'] ?? []`,
    `isset($doc->title)`. Reads of `null` count as missing there, so the
    failure falls back like the value itself. The same holds when that
    outermost read is the value checked by one of the PHPUnit assertions
    above that fails on `null`
    (`$this->assertSame([], json_decode($s, true)['data']['ids'])`): a
    read of `null` is `null`, so a failed decode fails the assertion.
    It holds as well when that outermost read is stored by a plain
    assignment in a local variable whose first occurrence after it, as
    above, is tested in one of these ways (`$html = $data['html'];
    $this->assertStringContainsString('<div>', $html);`).
  `$json = json_encode($q); $key = false === $json ? '' : $json;`,
  `$rows = json_decode($raw, true); if (!is_array($rows)) { … }` and
  `json_decode($raw, true) ?: []` are not reported. The `@` operator is
  looked through like parentheses (`$json = @json_encode($q); if (false
  === $json)`). Kind E is not reported either when the statement making
  the call (`$rules = json_decode($s, true);`, `@json_decode($s);`) is
  directly followed, in the same statement list, by an `if` whose
  condition calls `json_last_error()` or `json_last_error_msg()`
  (`if (JSON_ERROR_NONE !== json_last_error()) { … }`), or by a `return`
  or expression statement holding a ternary with such a condition
  (`return json_last_error() === JSON_ERROR_NONE ? $data : $body;`; not
  inside a closure). When that statement is the last of a branch of an
  `if`, `elseif` or `else` (at any depth), the statement following the
  whole `if` counts as the next one (`if ($empty) { $rows = []; } else {
  $rows = json_decode($out, true); } if (json_last_error()) { … }`). A plain assignment to a property (`$this->data =
  json_decode(…)`) counts like one to a variable: the first access to
  the same property after it in the function is the one tested.
- **E10** (custos, see Divergences) Kind E for `json_encode` when the
  value cannot fail to encode: an integer literal (optionally negated), a
  string literal of valid UTF-8, `true`, `false`, `null`, or an array
  literal of such keys and values, nested less than 64 levels deep, with
  no unpacking, reference or empty slot (`json_encode(['id' => 1, 'tags'
  => ['a']])`). A call of one of PHP's own functions that return only ASCII
  text or an integer counts as such a value: `base64_encode`, `bin2hex`,
  `dechex`, `decbin`, `decoct`, `crc32`, `strlen`, `count`, `time`,
  `intval`, `intdiv`, `rand`, `mt_rand`, `random_int`, and `md5` or
  `sha1` given their text alone (a second argument may ask for the raw
  binary digest), and `str_repeat` given two arguments whose text is
  itself such a value other than an array (`str_repeat('A', 1024)`). So does `+`, `-` or `*` between two integers (literals,
  such calls or such operations) and the negation of one: an overflow
  gives a finite float, which encodes (`['exp' => time() + 3600]`; an
  operand may be a local variable whose every reaching value is such an
  integer, `$t = time(); ['exp' => $t + 3600]`);
  division and `**` may give an infinite one. So does `.` between two
  such values other than arrays: text joined from valid UTF-8 is valid
  UTF-8 (`['token' => 'T' . count($rows)]`). A class name written `Name::class`, `self::class` or
  `parent::class` counts as such a string; `static::class` and
  `$object::class`, known only at run time, do not. A constant counts
  when its value is such a value: a global constant, or a class constant
  named through a class name, `self` or `parent` (`self::KEY_ID` holding
  a string literal), but not through `static`, which a subclass may
  redefine; each constant read counts as one level of nesting. A constant
  declared in another file counts when its initializer is an integer
  literal or a single quoted string of valid UTF-8 with no quote, `$` or
  backslash inside; one of PHP's own constants counts when its value is
  an integer (`E_ALL`, `\LIBXML_NOENT`), not when it is a string, whose
  value depends on the installation (`PHP_VERSION`). Floats are not
  included: a literal such as `1e999` is infinite, which json_encode
  cannot encode. The call must keep the default depth, and its flags, when
  given, must be a `|` chain of `JSON_*` constants and `0` without
  `JSON_NUMERIC_CHECK`, which turns a string such as `'1e999'` into such a
  number (`json_encode([[1]], 0, 1)` and
  `json_encode(['1e999'], JSON_NUMERIC_CHECK)` are reported).
  A local variable counts when every value that may reach the read is
  known and is such a value, and none of its elements is written in place
  (`$rows = ['a' => 1]; json_encode($rows);`, not after `$rows[] = $text;`);
  a parameter, a by-reference write or any other write leaves it unknown,
  except a parameter declared with a type made only of `int`, `bool`,
  `true`, `false` and `null` (`?int`, `int|false`) that the function never
  writes, whose value PHP converts or rejects. A call of a function or
  method of the project declared to return such a type counts too, when
  each class the receiver may hold resolves the method
  (`json_encode(['code', $event->getExitCode()])` with `getExitCode()`
  declared `int|false`): an overriding method may only narrow that type.
  PHP's own functions and methods count only as listed above, since an
  override of a method of PHP may drop its return type.
  A method call on a receiver that may be `null` binds its arguments as
  the method of its class declares them: called on `null`, it throws before
  binding any.
  A variable a closure imports by value (`use ($key)`) holds the values of
  the enclosing variable where the closure is created, and counts the same
  way when neither scope writes it otherwise; one imported by reference
  stays unknown.
- **E11** (custos, see Divergences) Kind E for `json_decode` with the
  default depth when its text is directly (parentheses aside) a
  `json_encode` call exempt by E10: that text is valid JSON nested less
  deeply than the depth (`json_decode(json_encode(['data' => 'a']),
  false)`).
- **E12** (custos, see Divergences) Kind E for `json_encode` whose result,
  alone or concatenated with `.` (parentheses and `@` aside), is an
  argument of an object a `throw` creates (`throw new
  RuntimeException($message.': '.json_encode($actual));`): the text only
  describes the error being thrown, and the flag would replace that error
  with a `JsonException`.

## Report

- Range: the whole call expression, from the function name (including any
  leading `\`) to the closing `)`.
- Severity: info (weak warning), both kinds.
- Messages:
  - T: `Pass the second argument to state whether JSON decodes to arrays or objects.`
  - E: `Pass JSON_THROW_ON_ERROR in the flags of this call.`

## Fix

The fix replaces the whole call with newly built text. `NS` is the namespace
qualifier exactly as written before the function name (`\` for
`\json_decode(...)`, empty for an unqualified call). Argument texts are the
argument expressions' source text (without any `name:` label). Separators are
exactly `, `. `C` is the spelling of `JSON_THROW_ON_ERROR` chosen by F6. F1b,
F4 and F5 edit the call in place instead of replacing it.

- **F1** (kind T) `NS json_decode(<arg0>, <bool>)` where `<arg0>` is the first
  argument's text and `<bool>` is `true` when `DECODE_AS_ARRAY` is on, else
  `false`. All other arguments are dropped (see Divergences).
  `json_decode($raw)` → `json_decode($raw, true)` (with DECODE_AS_ARRAY on).
- **F1b** (kind T, custos) When the call passes an argument by name, the
  fix instead appends `, associative: <bool>` after the last argument and
  keeps every argument: `json_decode($raw, depth: 8)` →
  `json_decode($raw, depth: 8, associative: true)`.
- **F1c** (kind T, custos) No fix when the flags are *unknown* under D1a:
  an explicit boolean takes precedence over `JSON_OBJECT_AS_ARRAY`, so
  writing one could switch the decoded type.
  `json_decode($raw, flags: $mode)` is reported and left as written.
- **F2** (kind E, `json_decode`) only when **no** argument is passed by
  name; result
  `NS json_decode(<json>, <assoc>, <depth>, <flags>)`:
  - `<json>`: text of argument `json`/position 0;
  - `<assoc>`: text of argument `associative`/position 1 if present, else
    `true` when `HARDEN_DECODING_RESULT_TYPE` and `DECODE_AS_ARRAY` are both
    on, else `false`;
  - `<depth>`: text of argument `depth`/position 2 if present, else `512`;
  - `<flags>`: `C` if there is no flags argument, else `C | ` + flags
    text, the flags text in parentheses when it binds more loosely than
    `|` (logical operators, `??`, ternary, assignment, `yield`, `print`,
    `include`, `throw`, arrow function).
  `json_decode($raw, true, 64, $mode)` →
  `json_decode($raw, true, 64, JSON_THROW_ON_ERROR | $mode)` (with a bare
  `C`).
- **F3** (kind E, `json_encode`) only when no argument is passed by name;
  result `NS json_encode(<value>, <flags>)` when there is no
  `depth` argument (position 2), else `NS json_encode(<value>, <flags>, <depth>)`,
  with `<flags>` built as in F2.
  `json_encode($row, $mode, 8)` → `json_encode($row, JSON_THROW_ON_ERROR | $mode, 8)`.
- **F4** (custos) With a named `flags:` argument, `C | ` is prepended to
  its value (parenthesised as in F2): `json_encode($v, flags: $m)` →
  `json_encode($v, flags: C | $m)`.
- **F5** (custos) With another argument passed by name, `, flags: C` is
  appended after the last argument and every argument is kept:
  `\json_decode($x, associative: true)` →
  `\json_decode($x, associative: true, flags: \JSON_THROW_ON_ERROR)`.
- **F7** (custos) No fix for `json_decode` when the decoded text may be
  `null`: its inferred type holds `null`, or it reads a property declared
  without a type and without a default, which holds `null` until set
  (`json_decode($this->settings, true)` on a nullable column). The call
  decodes `null` to `null` today; with the flag, it would throw. The
  finding stays.
- **F6** `C` is `\JSON_THROW_ON_ERROR` when the file already writes a global
  constant with a leading backslash (`\PHP_EOL`; `\true`, `\false` and
  `\null` do not count), or when a bare name at the call would not reach
  the global constant (a `use const` import or a constant of that name in
  the current namespace); otherwise `JSON_THROW_ON_ERROR`.

## Options

| Option | Type | Default | Effect |
|---|---|---|---|
| HARDEN_DECODING_RESULT_TYPE | bool | true | Reports `json_decode()` calls that leave the decoded type (objects or arrays) implicit. Also decides the `associative` argument the error-handling quick-fix writes. |
| DECODE_AS_ARRAY | bool | false | Fixes insert `true` (decode to arrays) instead of `false`. |
| DECODE_AS_OBJECT | bool | true | Radio-button companion of DECODE_AS_ARRAY; has no effect on detection or fixes by itself. |
| HARDEN_ERRORS_HANDLING | bool | true | Reports JSON calls whose flags do not make errors throw (PHP 7.3 and later). |

## PHP versions

- Kind T: no gating.
- Kind E: project level ≥ 7.3 (`JSON_THROW_ON_ERROR` introduced in 7.3). Test
  cases without an explicit level run below 7.3, so kind E never appears
  there.
- Named arguments (PHP 8.0 syntax) are parsed at any level and honored in
  argument lookup.

## Examples

Configuration (a): T only, decode as array.

<!-- custos-example: option DECODE_AS_ARRAY=true -->
<!-- custos-example: option HARDEN_ERRORS_HANDLING=false -->

```php
<?php
namespace Feed;

function load(string $body, string $alt) {
    $a = <weak_warning descr="Pass the second argument to state whether JSON decodes to arrays or objects.">json_decode($body)</weak_warning>;
    $b = <weak_warning descr="Pass the second argument to state whether JSON decodes to arrays or objects.">\json_decode(trim($alt))</weak_warning>;
    $c = json_decode($body, false);
    $d = json_decode($body, associative: true);
    $e = json_decode();
    return [$a, $b, $c, $d, $e];
}
```

```php
<?php
namespace Feed;

function load(string $body, string $alt) {
    $a = json_decode($body, true);
    $b = \json_decode(trim($alt), true);
    $c = json_decode($body, false);
    $d = json_decode($body, associative: true);
    $e = json_decode();
    return [$a, $b, $c, $d, $e];
}
```

Configuration (b): E only, PHP 7.3.

```php
<?php
define('EXPORT_FLAGS', JSON_PARTIAL_OUTPUT_ON_ERROR | JSON_UNESCAPED_SLASHES);

class Exporter {
    const MODE = JSON_THROW_ON_ERROR | JSON_PRETTY_PRINT;

    function run(array $rows, int $mode, int $max) {
        $strict = JSON_THROW_ON_ERROR;
        return [
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_decode($rows[0])</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_decode($rows[1], true, $max)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_decode($rows[2], null, 16, JSON_BIGINT_AS_STRING)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_decode($rows[3], flags: $mode)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_encode($rows)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_encode($rows, $mode | JSON_HEX_TAG)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_encode($rows, $mode, $max)</weak_warning>,
            <weak_warning descr="Pass JSON_THROW_ON_ERROR in the flags of this call.">json_encode($rows, flags: $mode)</weak_warning>,

            json_decode($rows[0], true, 32, JSON_THROW_ON_ERROR),
            json_decode($rows[0], true, 32, $mode | JSON_PARTIAL_OUTPUT_ON_ERROR),
            json_decode($rows[0], flags: $strict),
            json_encode($rows, EXPORT_FLAGS),
            json_encode($rows, self::MODE),
            json_encode($rows, 4194304),
            json_encode(),
        ];
    }
}
```

```php
<?php
define('EXPORT_FLAGS', JSON_PARTIAL_OUTPUT_ON_ERROR | JSON_UNESCAPED_SLASHES);

class Exporter {
    const MODE = JSON_THROW_ON_ERROR | JSON_PRETTY_PRINT;

    function run(array $rows, int $mode, int $max) {
        $strict = JSON_THROW_ON_ERROR;
        return [
            json_decode($rows[0], false, 512, JSON_THROW_ON_ERROR),
            json_decode($rows[1], true, $max, JSON_THROW_ON_ERROR),
            json_decode($rows[2], null, 16, JSON_THROW_ON_ERROR | JSON_BIGINT_AS_STRING),
            json_decode($rows[3], flags: $mode),
            json_encode($rows, JSON_THROW_ON_ERROR),
            json_encode($rows, JSON_THROW_ON_ERROR | $mode | JSON_HEX_TAG),
            json_encode($rows, JSON_THROW_ON_ERROR | $mode, $max),
            json_encode($rows, flags: $mode),

            json_decode($rows[0], true, 32, JSON_THROW_ON_ERROR),
            json_decode($rows[0], true, 32, $mode | JSON_PARTIAL_OUTPUT_ON_ERROR),
            json_decode($rows[0], flags: $strict),
            json_encode($rows, EXPORT_FLAGS),
            json_encode($rows, self::MODE),
            json_encode($rows, 4194304),
            json_encode(),
        ];
    }
}
```

## Divergences

- **Thrown messages (custos diverges, E12).** Upstream asks for
  `JSON_THROW_ON_ERROR` on a `json_encode` that builds the message of an
  exception being thrown; the flag would throw a `JsonException` instead of
  the intended error. custos accepts it.
- **Handled failures (custos diverges from upstream, E8).** Upstream asks
  for `JSON_THROW_ON_ERROR` on every call. When the code already tests the
  result for the failure value and falls back (`?: []`, `is_array()`,
  `false === $json`, `!$data instanceof \stdClass`), adding the flag turns that fallback into an
  exception the caller does not catch: the suggested fix changes
  behavior. custos does not report kind E there, nor when the next
  statement checks `json_last_error()` (php-cs-fixer, nikic/php-parser),
  nor when a PHPUnit assertion checks the result's type (EasyAdmin's
  functional tests).

- **Literal values (custos diverges, E10).** Upstream asks for
  `JSON_THROW_ON_ERROR` on `json_encode(['a' => 'b'])` too. Encoding a
  literal of integers, UTF-8 strings, booleans and null cannot fail, so the
  flag only adds noise (Symfony and media-platform test payloads); custos
  does not report it. Decoding such an encoding cannot fail either (E11).
- **Case of the name (custos diverges from upstream).** Upstream compares
  the written name case-sensitively, so `JSON_DECODE($s)` is not reported.
  custos matches any case; the fix keeps the name and qualifier as written.
- **Unstable variables — custos refinement, not upstream.** Value discovery ignores `++`/`--` and compound assignments upstream, so a variable later incremented or extended is analyzed with its initial value only. custos makes the result unknown (kind E is not reported, since the flags may well include a strict flag added through `|=`), as in the shared value discovery of `CallableMethodValidity`. No upstream fixture relies on such a variable.
- F1 keeps only the first argument; with named trailing arguments
  (`json_decode($s, depth: 4)`, `json_decode($s, flags: X)`) upstream drops
  them. custos keeps them and appends the boolean as a named `associative:`
  argument (F1b). No upstream fixture covers it.
- **Argument unpacking is left alone (custos diverges, E6).** A call that
  spreads an array into its arguments may receive the result type and the
  flags from that array, and a rebuilt call would lose the spread or pass
  the array itself as the JSON text. custos reports nothing for such calls,
  nor for a first-class callable.
- **`JSON_OBJECT_AS_ARRAY` counts as a stated target (custos diverges, D1a,
  E7, F1c).** Without an `associative` argument that flag selects arrays, so
  the call is explicit already; appending `associative: false` would turn
  the arrays into objects. custos stays silent when the flag is provably
  there and withholds the fix when the flags cannot be read.
- **Low-precedence flags are parenthesised (custos diverges, F2–F4).**
  Prepending `JSON_THROW_ON_ERROR | ` to `$pretty ? JSON_PRETTY_PRINT : 0`
  gives `(JSON_THROW_ON_ERROR | $pretty) ? JSON_PRETTY_PRINT : 0`, which
  drops the strict flag and changes the flags; custos writes
  `JSON_THROW_ON_ERROR | ($pretty ? JSON_PRETTY_PRINT : 0)`.
- **Named arguments are kept (custos diverges, F1b, F4, F5).** Upstream
  rebuilds the call positionally, turning `json_decode($x, associative: true)`
  into `json_decode($x, true, 512, JSON_THROW_ON_ERROR)`, and its result-type
  fix drops named trailing arguments (`json_decode($s, flags: X)` lost its
  flags). When the call already uses named arguments, custos appends the
  missing one by name (or extends the named `flags:` value) and leaves the
  others untouched.
- **Constant spelling follows the file (custos diverges, F6).** Upstream
  always inserts the bare `JSON_THROW_ON_ERROR`, out of place in a file that
  writes `\JSON_PRETTY_PRINT` or `\PHP_EOL`, and wrong where a namespaced
  constant of that name would capture the bare name.
- The numeric check treats a literal `512` as a strict flag; the value equals
  `JSON_PARTIAL_OUTPUT_ON_ERROR`, so it is correct for the flags slot. Keep.
- With both kinds enabled on the same `json_decode` call, applying both fixes
  in sequence is order-dependent; upstream fixtures never enable both.
  custos reports both kinds independently, each with its own fix;
  conformance only checks configurations (a) and (b).
- Value discovery treats an unresolvable constant as "no value" → reported.
  custos accepts the names `JSON_THROW_ON_ERROR` and
  `JSON_PARTIAL_OUTPUT_ON_ERROR` directly, as well as their values 4194304
  and 512.
- Conformance note: upstream fixture configurations are (a) T only —
  HARDEN_DECODING_RESULT_TYPE on, DECODE_AS_ARRAY on, HARDEN_ERRORS_HANDLING
  off, default PHP level; (b) E only — HARDEN_DECODING_RESULT_TYPE off,
  HARDEN_ERRORS_HANDLING on, PHP 7.3.
