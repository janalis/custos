---
id: UnusedConstructorDependencies
group: Unused
kind: semantic
needs: [names, types, hierarchy, index]
php: { min: "", max: "" }
---

# UnusedConstructorDependencies

## Summary

A private property that is assigned in the constructor but never touched by
any other method of the class (or its traits) is dead state — typically a
leftover injected dependency. Point at the constructor assignments.

## Detection

Visit every class's own constructor.

- **D1** The containing type is a class (not an interface or trait), it
  declares its own constructor (`__construct` in the class body itself),
  and it declares at least one property and at least one method (the
  constructor counts).
- **D2** Candidate properties: the class's **own** declared properties that
  are `private`, not `static`, declare no property hooks (custos) and are
  not *annotated*. A property is annotated
  when its doc comment contains at least one tag whose name (including the
  `@`) is not entirely lower-case — e.g. `@Id`, `@ORM\Column`,
  `@Inject` — while lower-case tags such as `@var`, `@internal` do not count.
  Stop if there are no candidates.
- **D3** A *relevant reference* to candidate `p` inside some method body is
  any property access named `p` (instance `$x->p` on any object, nullsafe
  `$x?->p`, or static `X::$p`), at any depth including nested closures and
  arrow functions, that either resolves to the candidate property `p` of
  this class or cannot be resolved at all. Accesses resolving to some other
  class's property are ignored. Dynamic names (`$this->{$n}`) are ignored.
- **D4** Collect relevant references sitting directly in the constructor's
  own scope (not inside a closure or arrow function defined there). Stop if
  none.
- **D4a** References inside closures/arrow functions defined in the
  constructor are treated separately, because such a function can run after
  the constructor returns: a reference that is the target of a plain `=`
  assignment is ignored (neither reported nor a use); any other reference
  (a read, a call on it, `++`, a compound assignment…) counts as a use, like
  a D5 reference.
- **D4b** Code that runs after construction without being a method body is
  scanned like a D5 method: the bodies of the property hooks (PHP 8.4)
  declared in the class and in its directly used traits, including the
  hooks of promoted constructor parameters.
- **D5a** A string literal in the body of a `__sleep()` method of the class
  or of a directly used trait that spells a candidate's name (plain, or in
  the `"\0Class\0name"` form) is a use of that candidate: the property is
  serialized.
- **D5** Collect relevant references inside every other method declared in
  the class and in every method declared in the traits the class uses
  directly (`use T;`). (Methods of parent classes and of traits used by
  those traits are not scanned.)
- **D6** For each candidate `p` that has D4 references but no use (D4a or
  D5), report every D4 reference to `p` that is the **target** of a plain
  assignment (`$this->p = …` or `$this->p = &…`; compound
    assignments like `.=` and `??=` are not targets). Reads (`$this->p->run()`,
    `++$this->p`, uses on the right-hand side) are not reported.

## Exceptions (no report)

- **E1** Non-private or static properties; properties declared in parents or
  traits; annotated properties.
- **E2** Properties referenced in any other method of the class or of a
  directly used trait (any access — read or write, on `$this` or another
  instance of the class, including inside closures of those methods).
- **E3** Properties referenced in the constructor only from closures; a
  property read by a closure or arrow function defined in the constructor
  (`$this->cb = fn() => $this->logger->info('x');`); plain writes inside such
  closures are never reported.
- **E4** Classes without their own constructor, interfaces, traits.
- **E5** Properties read by a property hook, and properties named by
  `__sleep()`.
- **E6** An assignment storing an array literal with at least one
  by-reference item (`$this->roots = [&$this->data, &$this->count];`):
  building it turns the referenced variables into references, which clones
  of the object then share, so the assignment has an effect of its own.
- **E7** An assignment storing an object whose class declares or inherits
  `__destruct()`: holding it keeps the object alive, delaying its
  destructor until this object goes away (Doctrine DBAL's mysqli `Result`
  keeps its `Statement`).
- **E8** (custos, see Divergences) Classes in a test context: the file name
  ends with `Test.php`, `Spec.php` or `.phpt` or the path has a
  `/Fixtures/` directory, or the class name ends with `Test` or its
  namespace has a `Tests` or `Test` segment. Test fixtures keep values that
  their tests read by reflection.

## Report

- Range: the assigned property access expression (`$this->p`), from `$this`
  through the property name; not the whole assignment.
- Severity: info (fixture markup `weak_warning`).
- Message: `Use a local variable instead: this private property is only used in the constructor.`

## Fix

None.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php
trait Describes
{
    public function describe() { return $this->label; }
}

class Mailer
{
    use Describes;

    private $transport;
    private $logger;
    private $label;
    private $retries;
    private $hook;
    private $handler;
    public $onError;
    /** @Inject */
    private $clock;
    /** @var int */
    private $limit;
    protected $debug;

    public function __construct($transport, $logger, $label, $clock, $limit, $handler)
    {
        $this->transport = $transport;
        <weak_warning descr="Use a local variable instead: this private property is only used in the constructor.">$this->logger</weak_warning> = $logger;
        $this->logger->info('ready');
        $this->label = $label;
        <weak_warning descr="Use a local variable instead: this private property is only used in the constructor.">$this->retries</weak_warning> = 3;
        <weak_warning descr="Use a local variable instead: this private property is only used in the constructor.">$this->retries</weak_warning> = $this->retries + 1;
        $register = function () { $this->hook = true; };
        $this->onError = fn($e) => $this->handler->handle($e);
        $this->handler = $handler;
        $this->clock = $clock;
        <weak_warning descr="Use a local variable instead: this private property is only used in the constructor.">$this->limit</weak_warning> = $limit;
        $this->debug = false;
    }

    public function send($msg)
    {
        return $this->transport->push($msg);
    }

    public static function inspect(Mailer $other)
    {
        return function () use ($other) { return $other->hook; };
    }
}
```

## Divergences

- **E8 — custos diverges from upstream.** Upstream also reports test
  fixtures whose private properties the tests read by reflection.
- **D4/D4a — custos diverges from upstream.** Upstream counts references
  inside closures defined in the constructor as constructor references: a
  property written directly in the constructor and read by a closure or
  arrow function created there (a callback that runs later) is reported as
  dead, and writes inside such closures are reported as well. custos treats
  a read inside those closures as a use, and never reports a write inside
  them. No upstream fixture covers it.
- **Attributes (custos diverges).** A property with a PHP 8 attribute
  (`#[ORM\Column]`, `#[ORM\Id]`) counts as annotated (D2/E1) like one with
  a non-lower-case doc tag: mapped properties are read by the ORM through
  reflection (Doctrine ORM test models: 26 reports).
- **Dynamic reads (custos diverges from D3).** When another method of the
  class (or of a directly used trait) reads `$this` properties by a computed
  name (`$this->$name`, `$this->{expr}`) or all at once
  (`get_object_vars($this)`, `foreach ($this as …)`, `(array) $this`), any
  candidate may be read there: nothing is reported for the class (Moodle's
  `cm_info::__get()` returning `$this->$name`). The same holds for a
  property hook and for a closure or arrow function defined in the
  constructor, which can both run after construction. A dynamic read in the
  constructor's own scope is not a later use and changes nothing, like any
  other constructor read (D6).
- **Property hooks (custos, D4b).** Hook bodies are scanned for uses and
  for dynamic reads: `public string $full { get => $this->first; }` reads
  `$first` on every access, long after the constructor returned. A private
  property that declares hooks itself is not a candidate (D2): assigning it
  in the constructor runs its `set` hook, which may do more than store the
  value.
- **`__sleep()` (custos, D5a).** A candidate named in `__sleep()` is
  written to the serialized form, so its constructor assignment is not
  dead. Names listed by any other method remain plain strings.
- **Re-entered constructors (custos diverges).** A constructor that calls
  `$this->__construct(…)` (SimplePie's `File` follows a redirect by
  re-running itself) reads, in the second run, what the first one stored:
  such classes are not reported.
- **Arrays of references (custos, E6).** Upstream reports a property
  only ever assigned `[&$this->data, …]` in the constructor. That
  assignment is what makes `$data` shared between the object and its
  clones (Symfony's `DumpDataCollector`), so removing it changes behavior:
  custos does not report it.
- **Objects with destructors (custos, E7).** A property only written in
  the constructor may still matter when the object it holds has a
  destructor: the reference decides when that destructor runs, so custos
  does not call the assignment dead.
