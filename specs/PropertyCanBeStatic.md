---
id: PropertyCanBeStatic
group: Architecture
kind: semantic
needs: [names, hierarchy, index]
php: { min: "", max: "" }
---

# PropertyCanBeStatic

## Summary

A non-public instance property initialized with a sizeable array literal
(several nested arrays or strings) is copied into every object. When such data
is really per-class configuration it is cheaper as a static property — or, on
PHP 5.6+, as a class constant.

## Detection

- **D1** A property declaration in a class body (each property of a
  multi-property declaration `private $a = …, $b = …;` is checked on its own).
  Promoted constructor parameters are not property declarations here.
- **D2** The property is not static and not public: it is `private` or
  `protected` (a `var` property is public and skipped). Class constants are
  never considered.
- **D3** Its default value is an array literal (`[...]` or `array(...)`).
- **D4** Parent check: if the class has an `extends` clause whose parent
  resolves, look up a property with the same name in the parent class
  *including everything the parent inherits* (its ancestors' properties of any
  visibility, private included, and properties of traits used anywhere in that
  chain). If found → no report. An unresolvable parent, or no parent, passes.
- **D4a** (custos) Subclass check: if a class extending this one, directly
  or transitively (as far as the project is indexed), declares a property
  with the same name → no report.
- **D5** Walk the array literal's top-level elements in order; for a
  `key => value` element take the value, for a plain element take the
  element's expression. Count the elements whose (unparenthesised) value is
  an **array literal** or a **string literal** (single/double quoted,
  interpolated, heredoc, nowdoc). Spread elements and all other values (numbers,
  constants, concatenations, `null`, …) are not counted but do not reset the
  count. Report once the count reaches **3**.

## Exceptions (no report)

- **E1** Public, `var` and static properties; constants.
- **E2** Defaults that are not array literals.
- **E3** Fewer than 3 array/string values among the top-level elements
  (nested levels are not counted).
- **E4** The property re-declares a property already present in the parent
  chain (D4).
- **E4a** (custos) A subclass re-declares the property (D4a).
- **E5** The class modifies the property per instance, or the property has
  hooks (see Divergences).
- **E6** Suppression comments (a doc comment carrying `@noinspection` with the legacy ID
  on the declaration) are handled by the generic suppression mechanism.

## Report

- Range: the property name including `$` (e.g. `$labels`), not the default
  value.
- Severity: info.
- Message: PHP < 5.6: `Large array default on an instance property; consider
  a static property.` PHP ≥ 5.6: `Large array default on an instance property;
  consider a static property or a class constant.`

## Fix

None.

## Options

None.

## PHP versions

- No gating of the detection itself.
- Only the message depends on the configured level: the "class constant"
  suggestion appears from PHP 5.6 (array constants). The upstream positive
  fixture runs at PHP 5.5; the false-positive fixture runs at the test default
  (between 5.6 and 7.0) — messages are not compared.

## Examples

<!-- custos-example: php=8.0 -->

```php
<?php
class Base {
    protected $routes = [];
}

class Router extends Base {
    private <weak_warning descr="Large array default on an instance property; consider a static property or a class constant.">$verbs</weak_warning> = ['GET', 'POST', 'PUT', 'DELETE'];
    protected <weak_warning descr="Large array default on an instance property; consider a static property or a class constant.">$matrix</weak_warning> = array('a' => [1], 'b' => [2], 7, 'c' => "x");
    private array <weak_warning descr="Large array default on an instance property; consider a static property or a class constant.">$mixed</weak_warning> = [1, 'one', 2, <<<TXT
two
TXT, 3, ['three']];

    protected $routes = ['a', 'b', 'c'];
    private $pair = ['x', 'y'];
    private $nested = [['a', 'b', 'c', 'd']];
    public $open = ['p', 'q', 'r'];
    var $legacy = ['p', 'q', 'r'];
    private static $shared = ['p', 'q', 'r'];
    private $numbers = [1, 2, 3, 4];
    const NAMES = ['p', 'q', 'r'];
}
```

## Divergences

- **Per-instance state (custos diverges).** A property the class body can
  modify through `$this` holds state of each instance; a static property
  would share it between instances (Roundcube's `rcube_db::$options`, set per
  connection; a step queue consumed with `array_shift($this->steps)`). Such
  properties are not reported. `$this->p`, also behind any chain of `[...]`
  subscripts, counts as modified when it is:
  - the target of an assignment (`$this->p = …`, `$this->p['k'] = …`,
    `$this->p[] = …`, compound assignments), of `++`/`--` or of `unset()`;
  - an element of a `list()`/`[...]` destructuring target, at any nesting
    depth, or the key or value target of a `foreach`;
  - bound to a reference: the right-hand side of `=&`, an `&` element of an
    array literal, the source of a destructuring or `foreach` that binds
    elements by reference (`[&$x] = $this->p`, `foreach ($this->p as &$v)`),
    or a value returned or yielded by a by-reference method, closure or arrow
    function (`function &all() { return $this->p; }`);
  - an argument of a call (function, method, static method, `new`) that binds
    to a by-reference parameter of the resolved callee — positional, named,
    variadic tail or spread — or a legacy call-time `&` argument. When the
    callee cannot be resolved (dynamic name, receiver of unknown type,
    unknown class) every argument is assumed to be taken by reference.

  Writes through another object of the same class (`$other->p = …`), from
  subclasses or from outside the class are not tracked.
- **Hooked properties (custos diverges).** A property declared with hooks
  can be neither static nor a constant, so it is not reported.
- **Subclass re-declarations (custos diverges, D4a).** Upstream looks only
  up the hierarchy. A subclass that re-declares the property gives it a
  value of its own, and once the base property is static that
  re-declaration is a fatal error ("Cannot redeclare static … as non
  static"), so the advice cannot be followed (Symfony's `UrlGenerator`,
  Drupal's `EntityFormHandlerBase`).
