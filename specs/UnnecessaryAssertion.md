---
id: UnnecessaryAssertion
group: PHPUnit
kind: semantic
needs: [names, types, hierarchy]
php: { min: "", max: "" }
---

# UnnecessaryAssertion

## Summary

Some PHPUnit assertions verify something the language already guarantees:
asserting `null`/emptiness on the result of a `void` function, or the class
or type of a value returned by a function with a declared return type. Also,
`->expects($this->any())` on a mock asserts nothing and can be dropped.

## Detection

Visit every method call (`->`, `?->` or `::`, any receiver). The method name,
compared case-insensitively as PHP does (`AssertNull`, `EXPECTS`, `$this->ANY()`
match; this applies to every method name in this spec), selects the check:
names starting with `assert` go to Part A, every other name to Part B. The assertion call itself is never
resolved and there is no test-context check.

### Part A — assertion on a typed return value (PHP ≥ 7.0)

- **D1** The method name is exactly one of the following; `p` is the 0-based
  position of the checked argument and `T` the expected type:

  | name                 | `p` | `T`                              |
  |----------------------|-----|----------------------------------|
  | `assertNull`         | 0   | `void`                           |
  | `assertEmpty`        | 0   | `void`                           |
  | `assertInstanceOf`   | 1   | class of argument 0 (see D6)     |
  | `assertInternalType` | 1   | type named by argument 0 (D6)    |

  The call must have at least `p + 1` arguments.
- **D2** Compute the possible values of argument `p` (rules V1–V7 below).
  There must be **exactly one** value `F`.
- **D3** `F` is a function call or method call (`f()`, `$o->m()`,
  `Cls::m()`, `$this->m()`; not `new`, not a closure invocation of a
  variable, not a first-class callable `f(...)`, which yields a `Closure`)
  that resolves to a function or method declaration.
- **D4** That declaration has an explicit return type declaration (any
  type). Docblock-only `@return` does not qualify.
- **D5** The inferred type of the call expression `F` (declared return type
  combined with any `@return` docblock types) consists of **exactly one**
  type and contains nothing unknown. So `?Foo` (= `Foo|null`), unions, or a
  declared `object` plus a docblock `@return Foo` (two types) disqualify.
  For a method, `static` stands for the receiver's class and `self` for the
  class that declares the method (not the receiver's: `Node::root(): self`
  called on a `Leaf extends Node` returns a `Node`). When the declaring
  class-like is a trait, `self` is the class importing the trait; if that
  class is not known, `self` stays unresolved and matches no class.
- **D6** Match against `T`:
  - `assertNull` / `assertEmpty`: report when that single type is `void`
    (compared case-insensitively, a leading `\` ignored).
  - `assertInternalType`: argument 0 must be a single- or double-quoted
    string literal (decoded) naming a PHPUnit internal type, and the single
    declared type must always satisfy it (type names compared
    case-insensitively; `X[]` counts as `array`, `\X` as a class):

    | type name                      | satisfied by                         |
    |--------------------------------|--------------------------------------|
    | `array`                        | `array`, `X[]`                       |
    | `bool`, `boolean`              | `bool`, `true`, `false`              |
    | `float`, `double`, `real`      | `float`                              |
    | `int`, `integer`               | `int`                                |
    | `numeric`                      | `int`, `float`                       |
    | `string`                       | `string`                             |
    | `scalar`                       | `int`, `float`, `string`, `bool`, `true`, `false` |
    | `null`                         | `null`, `void`                       |
    | `object`                       | `object`, any class                  |
    | `resource`                     | nothing (see Divergences)            |
    | `callable`                     | `callable`, `\Closure`               |
    | `iterable`                     | `iterable`, `array`, `X[]`           |

    Any other name, a non-literal argument 0, or a declared type that does
    not satisfy the name (`assertInternalType('string', f())` with
    `f(): object`) → no report.
  - `assertInstanceOf`: argument 0 must be `X::class` where `X` resolves to a
    class-like; report when the single type, as a fully-qualified class name,
    equals the FQN of `X` (`\Ns\Box` vs `\Ns\Box`; compare
    case-insensitively). A parent/child relationship is **not** enough —
    only the identical class. If argument 0 is not a resolvable `X::class`
    (string class name, variable, unknown class), no report (see
    Divergences).
- Report finding **TYPED** on the whole assertion call.

Possible-values rules for D2 (recursive; each node visited at most once;
parentheses stripped first):

- **V1** Ternary `c ? a : b` / `c ?: b`: union of the values of both result
  branches.
- **V2** `a ?? b`: union of the values of `a` and `b`.
- **V3** Variable `$v`: take the innermost enclosing function, method,
  closure or arrow function (none → no values). Add the values of the default
  of a same-named parameter if any; then for every plain `=` assignment (by
  value or by reference; not compound, not list destructuring) anywhere in
  that function's body (nested closures included) whose left side is `$v`,
  add the values of the assigned expression (for chains `$v = $w = e` the
  innermost `e`). Position relative to the assertion is irrelevant.
  **Unstable variable** (custos refinement, see Divergences): if `$v` is also the operand of `++`/`--` or the target of a compound assignment (`+=`, `.=`, `??=`, …) anywhere in that scope body, the whole result is *unknown* → no report.
  **Rebound variable** (custos refinement, see Divergences): the result is
  also *unknown* when the same scope (nested closures and functions
  excluded) can give `$v` a value by another route:
  - it is a `foreach` key/value target, a `catch` variable, a `global` or
    `static` declaration, an `unset()` argument, or a slot of a `list()` /
    `[...]` destructuring;
  - an array element of it is written (`$v[] = 1`, `$v['k'] = 1`; a property
    write `$v->p = 1` does not count);
  - a reference to it is taken: `$w = &$v`, `[&$v]`, a closure `use (&$v)`;
  - it is an argument of a call or `new` that takes any argument by
    reference (declared `&$p` parameter or call-time `&`), or whose callee
    cannot be resolved. Exception: an unresolved method whose name starts
    with `assert` is taken as by-value (the assertion itself is never
    resolved); a resolved class without a constructor takes nothing by
    reference.

  The check applies to every variable followed, including those reached
  through another variable's assignment.
- **V4** Property fetch: resolve the property; add the values of its default
  (unless the default's text ends with the property name); then apply the V3
  assignment scan for that fetch in the enclosing function and in the
  declaring class's constructor.
- **V5** Class constant fetch: values of the constant's initializer.
- **V6** Global constant (not `true`/`false`/`null`): its `define()`/`const`
  value as-is; unresolvable → no values.
- **V7** Anything else (calls included): the expression itself.

### Part B — `expects($this->any())`

- **D7** The method name is exactly `expects`, with exactly one argument.
- **D8** That argument is a method call (`->`, `?->` or `::`, any receiver,
  any arguments) named exactly `any`. A plain function `any()` does not
  match. Report finding **ANY** on that argument.
- No PHP-level gating for Part B.

## Exceptions (no report)

- **E1** Part A when the PHP language level is below 7.0.
- **E2** Other assertions (`assertNotNull`, `assertIsString`,
  `assertSame`, `assertTrue`, …), and the listed ones with too few arguments.
- **E3** Arguments with zero or several possible values (variable assigned
  twice, ternary of two calls, parameter without default, top-level variable).
- **E4** Values that are not resolvable calls, calls to functions without a
  declared return type, calls whose inferred type is nullable, a union, or
  unknown.
- **E4b** (custos) Calls reached through a nullsafe access anywhere in
  their chain (`$r->find()?->bag()`, `$r?->owner->bag()`): the chain
  yields `null` when it short-circuits, whatever the last call declares.
- **E4c** (custos) Variables that are unstable or rebound (V3): overwritten
  by `foreach`, `catch`, destructuring, `global`/`static`, `unset`, an
  element write, a reference, or a by-reference / unresolvable call.
- **E5** `assertNull`/`assertEmpty` on a non-`void` call;
  `assertInternalType` whose type name is not a literal, is not a PHPUnit
  internal type, or is not guaranteed by the declared type;
  `assertInstanceOf(A::class, …)` where the call's single type is a
  different class (even a subclass) or a non-class type.
- **E6** `expects($this->once())`, `expects($this->never())`,
  `expects($matcher)`, `expects(any())`.
- **E6a** (custos) `expects($this->any())` when the call chain continuing
  from it calls a method whose name starts with `with` (`->with(…)`,
  `->withAnyParameters()`, `->withParameterSetsInOrder(…)`, compared
  case-insensitively): those check the arguments of every call, and PHPUnit
  13 deprecates them without `expects()`
  (`$repo->expects($this->any())->method('find')->with(3)->willReturn($row);`).
- **E7** (custos) Part A when the assertion is the only assertion or
  expectation of its function or method, counting closures inside it: no
  other method or static call there is named `assert…` or `expect…`
  (case-insensitive). The assertion is then what keeps the test from
  checking nothing, and removing it leaves a test PHPUnit reports as risky.
  A call does not count when it sits in a branch (`if`, `elseif`, `else`,
  `case`, `match` arm, ternary branch), a loop body (`while`, `for`,
  `foreach`), a `catch` block or the right operand of `&&`, `||`, `and`,
  `or` or `??` that does not also hold the assertion: it may not run when
  the assertion does (`if ($error) { $this->expectException(…); }` before
  `if ($error) { return; } $this->assertInstanceOf(…);`). Nor does an
  assertion that Part A itself finds redundant: when every check of a test
  is redundant, removing them all would leave a test that checks nothing,
  so none of them is reported.

## Report

- Range:
  - TYPED: the entire assertion method-call expression, from the start of
    its receiver (`$this`, `self`, `static`, a variable…) to its closing `)`;
    the statement's `;` is excluded.
  - ANY: the `expects` argument expression exactly (e.g. `$this->any()`).
- Severity: info (weak warning) for both.
- Messages (our wording):
  - TYPED: `The declared return type already guarantees this; the assertion can go.`
  - ANY: `expects(any()) verifies nothing; drop the expects() call.`

## Fix

- TYPED: no fix.
- **F1** ANY, only when the `expects` call is a plain instance call
  (`recv->expects(...)`): replace the whole `expects(...)` call expression (receiver,
  arrow/`::`, name and argument list) with the source text of its receiver
  expression. Whatever follows the `expects(...)` call (e.g.
  `->method('x')->willReturn(1)`) stays as it is, including the whitespace
  before the next `->`. Whitespace/comments that were between the receiver
  and `->expects` disappear with the call.
  - `$double->expects($this->any())->method('save')->willReturn(true);`
    → `$double->method('save')->willReturn(true);`
  - multi-line
    `$double\n    ->expects(self::any())\n    ->method('save');`
    → `$double\n    ->method('save');`
  - a bare statement `$double->expects($this->any());` → `$double;`
- **F2** ANY is reported **without a fix** when the rewrite is not provably
  equivalent:
  - `Cls::expects(...)`, `static::expects(...)`, `$obj::expects(...)`: the
    part before `::` is not an expression that `->method()` can follow;
  - `$double?->expects(...)`: the following links are only skipped for a
    `null` receiver while the nullsafe call is there (a `?->` deeper in the
    receiver, `$a?->b->expects(...)`, is kept by F1 and is fine);
  - a class the receiver may double declares a real method named `method`:
    PHPUnit then does not generate its own `method()` and
    `$double->method('x')` would call the original. The classes considered
    are the receiver's inferred classes plus every `X::class` appearing in
    the receiver's possible values (D2 rules), e.g.
    `createMock(Request::class)` or
    `getMockBuilder(Request::class)->getMock()`. Methods declared inside the
    `PHPUnit\` namespace and `@method`-documented magic methods do not count.

## Options

None.

## PHP versions

- Part A requires PHP language level ≥ 7.0 (return type declarations).
  The EA fixture runs at 7.1 and uses `void` (7.1) and `object` (7.2)
  return types; custos parses them regardless of level, only the 7.0 gate
  applies.
- Part B: no gating.

## Examples

<!-- custos-example: php=7.4 -->

```php
<?php

namespace Shop;

class Cart {}

abstract class CartTest
{
    abstract protected function flush(): void;
    abstract protected function cart(): Cart;
    abstract protected function maybeCart(): ?Cart;
    abstract protected function anything();

    public function testTyped(bool $flag)
    {
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">$this->assertNull($this->flush())</weak_warning>;
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">self::assertEmpty($this->flush())</weak_warning>;
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">$this->assertInstanceOf(Cart::class, $this->cart())</weak_warning>;
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">$this->assertInternalType('object', $this->cart())</weak_warning>;
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">$this->assertInternalType('object', $this->cart())</weak_warning>;
        $this->assertInternalType('array', $this->cart());
        $this->assertInstanceOf(\ArrayObject::class, $this->cart());
        $this->assertInstanceOf(Cart::class, $this->maybeCart());
        $this->assertNull($this->cart());
        $this->assertNull($this->anything());

        $made = $this->cart();
        <weak_warning descr="The declared return type already guarantees this; the assertion can go.">$this->assertInstanceOf(Cart::class, $made)</weak_warning>;

        $either = $flag ? $this->cart() : $this->flush();
        $this->assertNull($either);
    }

    public function testMatcher()
    {
        $double = $this->createMock(Cart::class);
        $double->expects(<weak_warning descr="expects(any()) verifies nothing; drop the expects() call.">$this->any()</weak_warning>)->method('total')->willReturn(9);
        $double
            ->expects(<weak_warning descr="expects(any()) verifies nothing; drop the expects() call.">self::any()</weak_warning>)
            ->method('count');
        $double->expects($this->once())->method('total');
    }
}
```

```php
<?php

namespace Shop;

class Cart {}

abstract class CartTest
{
    abstract protected function flush(): void;
    abstract protected function cart(): Cart;
    abstract protected function maybeCart(): ?Cart;
    abstract protected function anything();

    public function testTyped(bool $flag)
    {
        $this->assertNull($this->flush());
        self::assertEmpty($this->flush());
        $this->assertInstanceOf(Cart::class, $this->cart());
        $this->assertInternalType('object', $this->cart());
        $this->assertInternalType('object', $this->cart());
        $this->assertInternalType('array', $this->cart());
        $this->assertInstanceOf(\ArrayObject::class, $this->cart());
        $this->assertInstanceOf(Cart::class, $this->maybeCart());
        $this->assertNull($this->cart());
        $this->assertNull($this->anything());

        $made = $this->cart();
        $this->assertInstanceOf(Cart::class, $made);

        $either = $flag ? $this->cart() : $this->flush();
        $this->assertNull($either);
    }

    public function testMatcher()
    {
        $double = $this->createMock(Cart::class);
        $double->method('total')->willReturn(9);
        $double
            ->method('count');
        $double->expects($this->once())->method('total');
    }
}
```

## Divergences

- **`resource` (custos diverges).** A native return type `resource` names a
  class called `resource` (PHP has no resource type declaration), so a
  function declared `: resource` returns an object and
  `assertInternalType('resource', f())` is not redundant; custos never
  reports the `resource` type name.
- **Argument checks (custos diverges, E6a).** Upstream reports
  `expects($this->any())` followed by `->with(…)`, and dropping it leaves
  `with()` without `expects()`, which PHPUnit 13 deprecates and PHPUnit 14
  rejects. custos keeps such chains.
- **Nullsafe chains (custos diverges, E4b).** Upstream reads the declared
  return type of the last call only, so
  `$s = $this->regions->find('x')?->sidebar(); $this->assertInstanceOf(Sidebar::class, $s);`
  was called redundant although `$s` is `null` whenever `find()` returns
  `null`. custos skips values whose access chain contains `?->`.
- **Case of method names (custos diverges from upstream).** Upstream
  compares the assertion, `expects` and `any` names case-sensitively, so
  `$this->AssertNull($this->clear())` is not reported although PHP calls the
  same method. custos compares them case-insensitively.
- **Unstable variables — custos refinement, not upstream.** Value discovery ignores `++`/`--` and compound assignments upstream, so a variable later incremented or extended is analyzed with its initial value only. custos makes the result unknown (no report), as in the shared value discovery of `CallableMethodValidity`. No upstream fixture relies on such a variable.
- **Rebound variables — custos refinement, not upstream.** Upstream value
  discovery only reads plain assignments, so
  `$box = make(); foreach ($rows as $box) { assertInstanceOf(Box::class, $box); }`
  or a variable later filled through a by-reference parameter is analyzed
  with its first value and called redundant. custos makes the result unknown
  (V3). Calls it cannot resolve count as possibly by-reference, which can
  hide a true positive when the variable is also passed to an unknown
  callee.
- **Only check of a test (custos diverges, E7).** Upstream reports a
  redundant assertion even when nothing else in the test asserts or
  expects anything; removing it, as advised, turns a test that proves the
  call does not throw into one PHPUnit flags as risky. custos stays silent
  there.
- **`self` return type (custos diverges).** `self` is resolved to the
  declaring class (or the class importing the declaring trait), never to the
  receiver's class, so `assertInstanceOf(Leaf::class, $leaf->root())` with
  `Node::root(): self` is not reported.
- **First-class callables (custos diverges).** `assertNull(flush(...))`
  checks a `Closure`, not the result of a `void` call; not reported.
- **Withheld fix (custos diverges, F2).** Upstream always offers the
  replacement. custos keeps the report but offers no fix for `::` and
  nullsafe `expects` calls (invalid PHP, lost null short-circuit) and when
  the doubled class declares a method named `method` (the rewritten chain
  would call it).
- `assertInstanceOf` whose argument 0 is not a resolvable `X::class`
  (e.g. `'Shop\Cart'`, `$class`, an unknown class): upstream falls back to
  "no expected type" and reports whenever D2–D5 hold, regardless of the
  class asked for. custos does not report that case.
  No upstream fixture covers it.
- **`assertInternalType` — custos diverges from upstream.** Upstream reports
  it whenever the checked value has a single declared return type, without
  reading the requested type name. When the name contradicts the declared
  type (`assertInternalType('array', f())` with `f(): Cart`), or is not a
  type PHPUnit knows (the assertion then errors out), the assertion is not
  redundant and "the declared return type already guarantees this" is
  wrong. custos reports only when the declared type always satisfies the
  named type (D6 table).
- Upstream compares the class FQN case-sensitively; custos compares
  case-insensitively (PHP class names are case-insensitive). Identical
  results on all upstream fixtures.
