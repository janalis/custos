# Architecture

custos is one Go module. Core analysis uses the standard library. The MCP adapter uses the official Go
MCP SDK pinned in `go.mod`; Windows storage ACL checks use `golang.org/x/sys`. Feature
roots separate language processing, semantics, inspections, project operations
and adapters. `cmd/custos` only passes process arguments and streams to the CLI.

## Ownership

This table is the canonical package map; the `AGENTS.md` files in each root
summarize the same responsibilities.

| Root | Responsibilities |
|---|---|
| `internal/php` | `syntax`: lexer, parser, arena AST, traversal and positions; `version`: PHP 5.3–8.6; `phpdoc`: doc tags and type expressions.; `regexcost`: bounded, engine-independent cost motifs of regular expressions. |
| `internal/semantic` | `names`, `types`, `index`, `infer` and embedded `stubs`: resolution, declarations, inheritance, inference and narrowing; `wire`: the binary form semantic values take in caches kept between runs; `readmap`: the typed concurrent map of caches stored once per key and read by every worker.; `complexity`: bounded, model-based estimates of callable time and auxiliary space, and the algorithm facts the Complexity rules report; `wiretest` (under `wire`) fills and lists the fields a codec must write, for round-trip tests. |
| `internal/semantic/flow` | Bounded file-local value and state analysis (possible values, origins, integer ranges, receiver state) and immutable project-local callable summaries, exposed through `Context.Flow()`. |
| `internal/inspection` | `analysis`: dispatch, context and suppressions; `meta`: independent rule facts and descriptions; `catalogue`: explicit constructors; `rules`: one package per lowercase inspection ID. |
| `internal/inspection/astquery` | Lexical queries over nodes and tokens, plus exact source-edit builders. Written names do not imply resolved symbols. |
| `internal/inspection/flowquery` | Local reachability, assignments, variable accesses, side effects and possible values. |
| `internal/inspection/semanticquery` | Resolved calls, classes, hierarchies, types, native-function contracts and inspection fix decisions. |
| `internal/inspection/pattern` | Custom rules a project declares: pattern compilation, matching on resolved names, constraints and fix templates. |
| `internal/inspection/phpunit` | Shared assertion-call shapes, method spelling and PHPUnit version detection. |
| `internal/format` | The formatter behind `custos format`, LSP formatting, MCP `custos_format` and the Formatting rule: the settings registry (`settings.go`: ID, group, kind, values, description, risky flag) and the presets (`presets.go`); a one-pass gap engine that decides, from the token stream and the syntax tree, the whitespace between every two significant tokens and the token rewrites, and returns the output with the list of changes that produce it; and a safety check that leaves a file as written unless its output holds the same tokens (apart from the rewrites) and no new syntax error. |
| `internal/format/editorconfig` | EditorConfig parser, glob matcher and per-file property resolution; IO goes through a caller-supplied reader. |
| `internal/diagnostic` | Severity, findings, lazy fixes, edits, file results and positioned items. `markup` parses, sorts and compares the inline finding tags of fixtures (`<warning descr="…">`). |
| `internal/fixing` | Conflict detection, edit application and bounded iterative fixing. |
| `internal/project` | Discovery, bounded reading, indexing and flow snapshots, buffer analysis, project reporting and prepared file fixes; `config` and `baseline` subpackages. |
| `internal/output` | `report` renders text, JSON, Checkstyle, GitHub and SARIF; `diff` renders changes. |
| `internal/cli` | Arguments, configuration precedence, profiling, output, exit codes and file writes. |
| `internal/editor/mcp` | MCP tools, transports, authorization, checkpoints, prepared plan lifecycle and confined writes. |
| `internal/editor/lsp` | Transport dispatch, settings, workspace indexing, documents, diagnostics, code actions, hover, definition and workspace symbols. |
| `internal/platform/safeio` | Bounded filesystem reads, and the replacement of a file that still holds the bytes its new content was computed from. |
| `internal/platform/selfupdate` | Release lookup, install-method detection, the saved update check and checksum-verified replacement of a release binary. |
| `internal/platform/sysmem` | Memory available to the process: physical memory, capped on Linux by the cgroup memory limit. |
| `internal/testing` | `conformance`: fixture and conformance harness; `specmd`: spec reader; `testbudget`: load-scaled test budgets; `ruletest`: one-rule engines and snippet checks for rule tests; `phpcache`: results of real PHP runs on test inputs, kept between runs in `.cache/`. |
| `cmd/custos` | The executable: passes process arguments and streams to the CLI. |
| `pkg/custos` | Public Go API for programs that build their own binary with extra rules; `ast` aliases the syntax tree. |
| `tools` | Generators, architecture enforcement, coverage and clean-room checks. |

```mermaid
flowchart TD
    CLI[CLI adapter] --> Project[Project operations]
    LSP[LSP adapter] --> Project
    MCP[MCP adapter] --> Project
    CLI --> MCP
    CLI --> Output[Report and diff adapters]
    CLI --> Catalogue[Explicit inspection catalogue]
    LSP --> Catalogue
    Catalogue --> Rules[Individual inspections]
    Project --> Analysis[Analysis engine]
    Project --> Fixing[Fixing]
    Rules --> Analysis
    Rules --> Queries[Inspection queries]
    Queries --> Semantic[Semantic services]
    Queries --> Diagnostic[Diagnostic contracts]
    Analysis --> Semantic
    Semantic --> PHP[PHP language]
    Analysis --> Diagnostic
    Fixing --> Diagnostic
    Output --> Diagnostic
    Diagnostic --> PHP
```

## Execution and contracts

`project.Open` receives resolved options and an explicit inspection list. It
builds an engine and discovers PHP files plus enabled inspections' file patterns.
`AnalyzeReport` indexes project and vendor declarations when needed, reuses
source bytes and removes edit closures while retaining fix titles.
`PrepareFixes` computes deterministic outcomes without writing files. CLI owns
diffs, writes and exit decisions. `AnalyzeBuffer` processes supplied editor
bytes without filesystem reads.

`catalogue.All` constructs inspections in the original group order, sorted by
ID within each group; `tools/gencatalogue` generates it from the rule facts.
Categories are metadata. The engine subscribes inspections by node kind and
walks each parsed file once. Names, symbols,
types, flow environments and memoized queries are lazy per-file context data.
An inspection implementing `analysis.SemanticRule` makes the runner build the
project index first; one implementing `analysis.FlowRule` requests
project-local callable summaries.

Project-local summaries reach a fixed point over rounds: a file is
summarized again when a contract it read changed. Each summary records, per
callable, the contracts it read, and a file summarized again keeps the
summaries of the callables that no changed contract reaches, directly or
through another callable of the file. Every cache that reads contracts
while building file-wide state must replay those reads to later readers,
as the globals, static and overrides caches do, or such a callable could
be kept wrongly. `TestResummaryOracle` in `internal/project` compares each
of these summaries with a full one; set `CUSTOS_ORACLE_CORPUS` to a
project directory to run it over that project's `src`.

An edit within a recursion makes the language server's build summarize
files from none again, as a full build would, since the fixed point can
depend on where it starts. Its builds (`BuildFlowRecorded`) record every
summary they make with the contracts it read, and such a rebuild takes, for
a file whose source is unchanged, a recorded summary those contracts still
support instead of summarizing it. `TestRecordedUpdateOracle` compares each
update with a full build (`CUSTOS_ORACLE_CORPUS` as above;
`CUSTOS_ORACLE_EDITS` picks the edited files).

The command line keeps these steps between runs in the project's cache
directory, next to the symbol cache, and records a build's steps to save
them. A summary also depends on the project index and on the dependency
files the vendor provider summarizes, which no contract records, so the
saved steps are taken only while those are unchanged: the key holds the
binary, the options, the working directory, the vendor directory and the
size and modification time of every file indexed without being analyzed
(a run in which one changed within the racy window neither takes nor saves
steps), and every analyzed file must declare what it declared
(`index.Fingerprint`, which ignores positions as an update does). A file
whose source is unchanged then takes its saved steps as priors. The flow
types are written by a hand-written codec (`flow/wire*.go`, on
`semantic/wire`) that keeps nil slices and maps distinct from empty ones,
so a decoded summary is `reflect.DeepEqual` to the one encoded;
`TestWireFields` lists every field it writes and fails when one is added,
and summaries still holding a syntax node are refused, not encoded.
`TestFlowCacheOracle` compares cached runs with runs without the cache
after edits (`CUSTOS_ORACLE_CORPUS` and `CUSTOS_ORACLE_EDITS` as above).

`Engine.WithIndex` and `Engine.WithFlow` return configured copies; published
engines are never reconfigured in place. Project indexes are built in memory.
The LSP builds its workspace index in the background and publishes
replacement engines while holding its server mutex. Keep shared declarations immutable during
context-dependent member lookup.

Source positions remain `uint32` byte offsets; diagnostic items use rune
columns and LSP uses UTF-16 columns.

### Custom rules

A rule outside the embedded catalogue implements `analysis.Described`: it
carries its own facts and description, and its ID must not name a catalogue
rule (`NewEngine` refuses it, and duplicate IDs). Lookups that accept such
rules take the rule list (`analysis.Lookup`, `analysis.Describe`); the bare
`meta` lookups know the catalogue only. A rule whose behavior depends on
data outside the binary implements `analysis.Fingerprinted`, which the
findings cache key includes.

The project's custom rules come from its configuration: `config` compiles
`customRules` and `customRuleFiles` with `internal/inspection/pattern`, and
`Config.Registry` appends them to the catalogue rules each adapter runs. The
MCP snapshot captures the rule files with the other configuration inputs.

The public Go API (`pkg/custos`, `pkg/custos/ast`) wraps these contracts for
programs that build their own binary: `cli.RunWith` and `lsp.ServeWith` take
the rules such a program adds. `pkg/` may use the internals it wraps;
nothing under `internal/` may import `pkg/`. `pkg/custos/ast` holds type
aliases of the syntax tree, which a test keeps complete
(`go test ./pkg/custos/ast -update` rewrites them after a syntax change).
`custos.Context` wraps `analysis.Context` rather than aliasing it: a method
added to the engine's context is not public until the wrapper forwards it,
and none returns an internal semantic type.

### The index world

A missing declaration proves nothing by itself: the index may simply not hold
the file that declares it. `Index.World` says how much of the project's
loadable code the index holds. The project layer (`project.ComposerWorld` for
the CLI and the LSP, the snapshot's captured metadata for MCP) sets it before
freezing the index (the LSP builds its index again, open buffers included, when
the vendor directory's `installed.json` or the part of `composer.json` the
world reads changes: `project.ComposerWorldKey`), and layers over that index
report the same world. It is complete only when `composer.json` and the vendor
directory's `composer/installed.json` exist, every package the project
requires, requires for development or suggests is installed (or replaced or
provided), every installed package that autoloads code has indexed files, no
vendor file was skipped, every required `ext-*` is one the stubs describe
(`stubs.Extensions`), every classmap entry (the project's or a package's) was
read whole and every files entry was read. PSR-4 and PSR-0 prefixes whose
directories lie outside the indexed paths or in a skipped directory are listed
as blind (`World.Blind`, namespace prefixes), and so are, below a PSR-4
directory, the namespaces of skipped directories (`World.Blind`) and of
skipped files (`World.BlindExact`), each with its sub-namespaces: a skipped
file may declare anything there once loaded. "Skipped" is recorded by the walks
themselves (`project.Skipped`: excluded, hidden, symlinked and vendor test
directories, declaration-only and non-`.php` loadable files) and by the
indexing (files too large or unreadable), so the world never re-derives
discovery's rules; a directory the project walk skipped that holds the vendor
directory does not hide the packages the vendor walk reads. `World.Vendor`
names the vendor directory (composer.json's `config.vendor-dir`), complete
world or not, in the form the index's file paths take, and `World.Dependency`
tells a dependency's file. `Index.DynamicAliases` reports a
`class_alias()` with computed names, and `Index.BuiltinPrefixes` the namespaces
and leading words (of functions and of class-likes) PHP extensions use. Rules
ask `semanticquery.UndeclaredEverywhere`, which combines them, rather than
reading the world directly; fixtures opt in with the `completeWorld` sidecar
key.

A `diagnostic.Fix` builds exact edits lazily. Fixing depends on an `Analyzer`
interface returning findings for a parsed file. It selects one fix per finding,
keeps multi-edit fixes together, rejects ambiguous insertion conflicts and
iterates at most ten times. Single-pass mode preserves editor/conformance
semantics. Rule implementations decide whether a proposed fix is safe.

## Inspection helpers

Each inspection exposes `New() analysis.Rule`; its implementation type and
private helpers stay in its package. Keep a helper there until another
inspection needs it, then choose its owner by behavior:

- `astquery` for lexical AST and token queries and edit builders;
- `flowquery` for local reachability, assignments and possible values (its
  package comment states the completeness contract);
- `semanticquery` for resolved symbols, types and native-function contracts.
  Operation histories (`semanticquery.CallHistory`) separate mandatory from
  possible predecessors; their doc comments define when a history proves
  absence.

The written shapes the algorithm rules match (`astquery.BareVariableName`,
`StatementList`, `SoleStatement`, `PlainAssign`, `PlainAssignStmt`,
`FunctionParts`, `IntLiteral`, `OrdinaryLocalName`, `LiteralIndex`,
`VariableIndex`, `CountingLoop`, `CountingLoopAfter`, `CountingHeader`,
`NextIndex`, `InclusiveWidth`, `EnclosingForeach`, `InsideConditional`,
`DeclaresTicks`, `ObservableSource`, and `semanticquery.GlobalCallArgs`,
`WrittenConst`, `ArrayInputCallable`, `RewritableRoles`), and the helpers
other rules once copied (`astquery.StatementCall`, `EndsInRejection`,
`EditFix`, `ShortCircuitOperator`, `IsVariableNamed`, `DimFetchBase`,
`NameByte`, `IdentifierValue`, and `semanticquery.NativeByteLength`,
`NativeNumber`, `ParseStrPairs`, `PriorRegexMatch`, `RequestKey`,
`ArgAtBindsByRef`, `FiberStartedBefore`, `SameLocalObject`) are shared
once: `make architecture` reports a rule function that copies one of them,
whatever its local names. It also rejects a rule slicing a file's `Src`
(`ctx.File.Src`, `ctx.Src` or a local `f.Src`) over one node's span:
`ctx.Text(n)` returns that text, and a `diagnostic.Fix` literal of one
edit: `astquery.EditFix`, `DeleteFix`, `RiskyEditFix` and `LazyEditFix`
(text computed only when the fix is applied) build those.

Two queries answer for code that names locals at run time (`compact()`,
`extract()`, `include`, `eval`, `$$name`): `semanticquery.LocalsReadByName`
tells which locals a node may read that way, and `ScopeWritesByName` whether a
scope may write them.

Three more keep one reading of PHP for every rule. `semanticquery.CurlWrites`
lists the options a call sets on a cURL handle, through `curl_setopt()` or
`curl_setopt_array()`. `CallbackArgument` returns the argument a builtin calls
back. `NativeRequestUnwritten` tells whether an element of a request
superglobal still holds what the client sent: flow keeps the request origin
of `$_GET` and its like through a write to them, so a rule about a value read
from them asks this query too.

Loop-effect queries in `semanticquery` distinguish stable contents from stable
keys and insertion order. Their bounded, analysis-local summaries include
plain writes, reference exposures, captures and unresolved effects; unknown
answers never justify caching. First-use caches preserve the original expression
position and reset on loop entry. Region fixes retain surrounding statements
and live loop variables; fallback must not replay an entire callable.

### Guards are narrowing questions

A rule that needs "this value was tested on the way here" asks the native
environment (`Env.Native()`) for the narrowed type instead of walking the
enclosing branches, ternaries, short-circuit operands and early exits itself.
The engine already handles chains, negations, saved results, loops and the
writes, calls and references that end a fact.

- For a read, use `TypeOf`, or `NarrowedFrom(x, seed)` when the rule models
  values the declaration cannot express. Seeds can carry int values
  (`types.Ints`), string lengths (`types.StringLengths`), enum cases
  (`types.EnumCases`) and string values (`types.TrackedStrings`). These
  facts exist only where a caller seeds them, so ordinary inference never
  pays for them.
- For a place that does not read the value, use `NarrowedVarAt` (locals) or
  `NarrowedMemberAt` (properties and elements).
- For the result of one call or comparison node, use `CallResultAt` or
  `CallResultAsAt`. In `semanticquery`, `NativeEarlierCallProves` scans the
  earlier calls of the scope, and `NativeCallSucceeded` and
  `NativeNarrowedExcludes` cover the common cases.

An unknown result from a known seed means the place is unreachable, or that
the analysis gave up (dynamic writes, budgets). Treat it as proof only to
withhold a finding, never to raise one. Where a `goto` label may let a jump
bypass a guard, `semanticquery.NativeLabelled` says so, and the guard proves
nothing.

Constant string consumers can use `syntax.LiteralStringValue` for decoded
quoted strings, heredocs and nowdocs. `syntax.DecodeLiteralString` additionally
maps each decoded byte to its original source span, including entire escape
sequences and indentation removal. Request that mapping only when source
positions are needed; quoted-string helpers retain their narrower contracts.

`flowquery.MethodReceiverEffect` describes a possible receiver mutation through
member accesses and fluent chains. Its conditional flag records nullsafe
accesses; a possible mutation is never proof that a write occurred.
`Flow().ParameterRead` uses CFG results to ask whether a parameter's entry
value is read. Only a known negative result proves that value unused; unknown
values and incomplete scopes stay conservative. Captures are observed when the
closure is created; arrow parameter names shadow outer names. Scope introspection
observes the possible current parameter bindings at the call's execution point.

PHPUnit declaration metadata, call and version support belongs in `phpunit`. Preserve the
difference between a written call name and its actual runtime target,
especially when deciding whether a fix is safe.

## Semantic evidence and fix safety

`infer.Env.BuiltinArguments` resolves a native function and returns source
expressions in parameter order. It validates the entire call, including PHP
version rules, duplicate bindings and bounded literal argument packs; unknown
or variadic bindings establish no value or omission proof. Use this when a rule
needs runtime argument roles rather than their written positions. Nested literal
packs are expanded with depth and entry budgets; numeric keys are renumbered on
array spread, and string keys follow the configured PHP version's overwrite rules.
`types.Type.ArrayCardinality` supplies lower and upper bounds from sealed,
array-only types and explicit finite bounds independent of key identities.
Key-changing operations derive new bounds; mutation drops them. Normal
`count()` and `sizeof()` calls can use those bounds. Constant slice offsets and
lengths refine the bounds; proven zero-entry alternatives contribute no element
widening in unions. Recursive counts require separate evidence. A quick-fix needing runtime cardinality uses native
inference and requires equal bounds; documented shapes alone cannot authorize the edit.

A written name is not enough to identify a builtin. Use the analysis context's
resolved global-function queries so namespace functions and imports retain
PHP's runtime behavior. Function, method and class names are case-insensitive;
variables, properties and ordinary constants are case-sensitive.

Pick the narrowest query that says what the check needs:

- `semanticquery.NativeBuiltin` / `NativeBuiltinName`: the call reaches a
  builtin available at the configured PHP version. The default for rules
  about PHP's own functions.
- `semanticquery.GlobalCall`: an expression that is a call to one of several
  global functions, with the matched name.
- `ctx.GlobalFunctionName` / `ctx.IsGlobalFunctionCall`: the global function
  a call reaches, whether or not PHP still declares it at that version (for
  removed or polyfilled functions).
- `semanticquery.QualifiedBuiltin` / `QualifiedBuiltinFor`: the name a fix
  must write so that its call still reaches the builtin.
- `astquery.IsFuncNamedFold` / `CallName`: the written name only, for
  syntax-level heuristics that do not claim runtime behavior.

PHPDoc supplies useful analysis evidence, but it does not enforce runtime types.
When a fix requires native type evidence, use `Env.Native()` to exclude user
PHPDoc. Unsupported operations, escaped values and exhausted analysis budgets
must discard definite facts rather than authorize a finding or fix.

### Native and proven types

`Env.Native()` ignores user PHPDoc and index-time inferred types, and its
narrowing facts are proofs: a condition on a property also stops holding
after a write of a property of that name through another receiver and at a
read that may run code (a hook, `__get`), and a condition on an aliased local
(a reference, a `global` or `static` local, a by-reference parameter) after
any write or call that may reach it. In every environment, a condition on a
property stops holding after a call that may run project code. A local read still takes the type of its
reaching definitions, so `$a = 1; unknown_fn($a);` types `$a` as `int` there.

`Env.ProvenTypeOf(x)` (the `Env.Proven()` environment) is the stricter
contract a check needs before calling a value wrong. Over the native rules, a
local read is unknown when, between its reaching definitions and the read:

- it, or one of its elements, is passed to a callee that takes it by
  reference or that cannot be resolved (an unknown function, a callable
  variable, a method of an unknown receiver, a class held in a string);
- it is bound by reference (either side of `=&`, a by-reference `foreach`
  over it or into it, a by-reference closure capture anywhere in the scope,
  an array holding a reference to it) and a write or a call that
  may run project code occurs;
- it is a `global` or `static` local, a by-reference parameter or a variable
  of the file's top-level scope, and a call that may run project code or a
  write to `$GLOBALS` occurs.

A write into an offset of a local or a property that may hold false
(`$x[] = 1`, `$this->items[] = 1`) makes false an array there, as PHP does
(deprecated from PHP 8.1), in the proven environment only: the others keep
false, which the rules reporting an offset access on false or an unhandled
false result rely on. A property no native type restricts (PHPDoc only,
none, or `mixed`) becomes an array there only when the conditions guarding
the write prove it held null, false or an array; its native type stays
unknown. The argument, return and property assignment checks, native and `Documented*`,
therefore judge by its proven type a value whose proven type is known and
drops the false its native type keeps, or that its native type does not
know (`vivified`).

A call may run project code unless it resolves to a builtin function without
a callable parameter. `extract()`, one-argument `parse_str()`, `$$name`
writes, `eval()` and `include` already make the locals defined before them
unknown in every environment. Properties need nothing more: native property
types are their declarations, and native narrowing of a property ends at the
next call. Code run implicitly (magic methods, destructors, autoloaders,
property hooks) is not modeled. The proven environment has its own caches:
use it only for the values a check is about to report, after the default or
native environment already found a candidate.

`types.Accepts(expected, actual, ctx)` answers whether a value of `actual`
may be passed where `expected` is declared: `Yes`, `No`, or `Maybe` whenever
the answer depends on what the types do not show (unknown, `mixed`,
templates, `static`/`self`, unresolved classes, weak-mode scalar coercion,
null to a builtin's scalar parameter outside strict mode, value refinements
against a value without facts). `AllRejected` (every member rejected) and
`SomeRejected` (at least one member rejected, such as a nullable value where
null is not allowed) split definite from possible mismatches. The types
package cannot see the index: `semanticquery` supplies the strict mode of
the file and index-backed class relations in the acceptance context its
argument, property, return and type-check queries pass. A known non-subtype is rejected only when
the actual class is final or both are classes; an interface the actual class
does not implement stays `Maybe`, since a subclass may implement it. Pair
`Accepts` with `ProvenTypeOf` for proven findings.

## Flow and project summaries

Published call histories preserve source order. Their node index is rebuilt after
sorting so argument and sink queries can look up calls directly, including calls
whose evaluation order differs from source order.

Flow queries track reachable assignments, branch guards, object and resource
identities and context-specific validation, and distinguish an unchecked read
result from one rejected by a strict failure check. Project analysis builds
summaries for resolved project functions and methods so supported wrappers
carry return values and unsafe uses across files; the LSP updates them for
open documents.

- Sink summaries keep array values apart from keys. Numeric values stay safe
  for text-injection contexts when a wrapper uses only those values; keys and
  whole-array formatting keep their input provenance. Numeric content alone
  never validates file paths or network destinations.
- A method wrapper needs a final receiver class, a final method or an
  accessible private method, with one unconditional declaration. Overridable
  methods stay conservative: a call through an interface, an abstract method or
  an overridable method keeps the sources the declared body may return, but its
  result is never complete. In a trait method, `$this->m()` resolves to the
  trait's own or used non-abstract declaration on the same open terms; closures
  and other receivers holding `$this` do not. A native receiver union of at most eight
  classes may instead join return contracts and possible sinks when each target
  is non-overridable (a final class, a final method or an accessible private
  method) and every target, declaration chain and argument binding is known. PHPDoc-only unions,
  escaped receivers, missing targets, generators and reference bindings do not
  establish that proof. Each class-metadata and callable contract participates
  in the cross-file dependency graph.
- Locally created closures and arrows use bounded invocation frames with
  argument values and by-value capture snapshots. Caller-specific bindings never
  replace the ordinary symbolic scope cache or enter project snapshots. Reference
  captures/parameters, generators, static state, escaped values and ambiguous
  callees remain conservative. Supplied optional arguments are bound directly;
  omitted defaults require supported pure primitive values. Variadics retain
  bounded individual entries. Invocation work is charged to the caller's budget
  and incomplete status propagates to it.
- First-class project-function references and known project callbacks passed to
  `call_user_func` or `call_user_func_array` reuse complete callable summaries and
  binding proofs. Native function targets reuse native contracts. Closed method callbacks and
  invokable objects require native receiver evidence and non-overridable visible
  targets. Complete finite alternatives join all targets, including literal
  callable names; unsupported alternatives establish no proof.
- Finite `array_map` inputs evaluate supported callback contracts per element.
  One input preserves literal keys; up to eight complete inputs with proven
  insertion order bind positional values, pad shorter inputs with null and use
  numeric output keys. Proven sealed argument packs use the runtime-role binder;
  an unpacked pack must retain every entry, independently of its native shape.
  A null callback keeps one input or zips several inputs into numeric rows.
  Immutable nested element provenance crosses local
  invocation frames and bounded syntax-free return templates. Callback effects do not establish caller operation
  facts or execution-order proofs. Unknown inputs and unsupported bindings use
  conservative aggregate provenance.
- Pure array transforms can project indexed columns, combine nonempty equal-length
  arrays and replace keys across two positional arrays. New index values require
  proven source-free integer/string keys; collisions retain winning provenance
  at the first insertion position. Local one-level destructuring snapshots its
  input and validates every requested field before binding fresh slots. Canonical
  foreach updates can prepare one fresh per-entry local; required reads still
  run when unused, and that local is hidden after the loop and between stages.
  Shared expression, copy, shape and execution limits bound all these forms.
- Audited pure array fills, keyed fills, flips and chunks reserve combined work,
  copies and shape widths before constructing immutable records. Key-producing
  scalar values must be source-free integers/strings; chunking retains individual
  entry provenance. Integer-only sums check every intermediate addition and
  retain numeric provenance. Missing reads, coercions, aliases, observable
  lifetimes and exhausted depth/source bounds establish no exact result.
- Pure array padding and integer ranges share that construction budget; ranges
  accept only steps that every supported PHP version handles alike. Text case
  changes are compiled only from PHP 8.2 (locale-independent), trims read their
  character list as a byte set without ranges, and text padding bounds its
  output bytes. Stub metadata repeating an optional parameter is accepted only
  for that exact duplicate.
- Pure duplicate removal compares text forms of proven integers and strings;
  strict searches reuse strict query identity and return plain keys; integer
  minimum and maximum keep the winning entry; products check every
  multiplication for overflow. Variadic natives compile only plain positional
  arguments.
- Named and returned callbacks can publish bounded syntax-free primitive return
  expressions, literal defaults and immutable captured parameter slots. Resolved
  pure wrapper calls compose these contracts; evaluation checks discarded local
  assignments too. Invocation binding uses call-site strictness, while return
  conversion uses definition strictness. Recursion, uncertain conversions and
  exhausted work limits retain unknown results. Scalar evaluation refines
  provenance separately; exact record forwarding additionally proves caller
  resource identities and preserves field aliases.
- Pure callback contracts also encode bounded conditional returns, ternaries,
  short-circuit boolean operations and null coalescing. Only the selected operand
  is evaluated. Audited native `strlen` and default `trim` calls require proven
  strings. Immutable literal-array defaults and known-key projections preserve
  field provenance, with canonical PHP integer-key normalization and no
  warning-producing key conversions; structural refinement rejects observable object/resource
  inputs. Compiled wrapper spreads reuse the runtime argument-role binder.
- Pure summaries also resolve the audited native `COUNT_NORMAL` constant and
  PHP 8 byte-string prefix, suffix and containment predicates. Strict membership
  can use an empty array or a decisive matching scalar entry, while unknown
  entries establish no absence proof. Bounded immutable array spreads follow
  version-specific key rules. Empty array accumulators with one append-only
  foreach update preserve insertion order and individual element provenance;
  aliases and observable object or resource lifetimes remain unsupported.
- Supported accumulator loops can feed one final pure expression over the carry
  and unchanged entry bindings; loop key/value variables establish no post-loop
  binding. Append-only loops can filter by a proven per-entry pure condition.
  Ordered native array queries preserve individual elements and exact key types;
  primitive type predicates require scalar or immutable record evidence. Bounded
  byte slices use PHP-version range behavior, retain input provenance and clear
  escaping proofs. Unknown conditions and unsupported conversions stay unknown.
- Complete immutable arrays supply boolean truth and quiet empty-query results.
  Computed integer/string keys and fresh keyed accumulators share canonical key
  handling and preserve insertion order and field provenance. Array unions keep
  left entries and numeric keys while still evaluating both operands. At most
  two sequential canonical foreach stages compose with distinct carry slots and
  one shared work budget; loop-local bindings do not leak between stages or into
  final expressions. Uncertain keys, membership and lifetimes remain unknown.
- Pure wrappers compose native mapping/filtering with fixed named project
  callbacks, shared role binding and internal callback coercion. Two complete
  equal-length mapping inputs pair by position and produce numeric keys; one
  input preserves keys. Audited string-only `strlen` and default `trim` callbacks
  compose without publishing effects. Filter modes bind value, key or value/key
  roles while retaining original entries and their provenance.
  Canonical first-match searches stop evaluation at the first proven match, and
  continue guards skip update keys and values; break guards stop the loop. Audited explicit casts and typed
  callback binding retain scalar sources with conversion-specific safety.
  Strict record identity compares ordered keys and nested values, with decisive
  mismatches and shared recursion/work limits, also used by array-valued match
  and strict membership queries. Uncertain earlier query comparisons remain
  unknown. Callback effects and exhausted
  comparisons establish no caller facts.
- Direct noncapturing arrow callbacks compile with fresh parameter bindings and
  shared expansion limits; they publish neither closure identities nor effects.
  Native scalar folds compose fixed project callbacks over ordered immutable
  inputs. Array slices normalize proven bounds without overflowing and preserve
  only selected values; strict filtered keys require every membership outcome.
  One-level foreach destructuring binds fresh field slots and validates every
  requested read before guards, including fields unused by an update. Field
  bindings never escape into a later stage or final expression.
- Audited native string joins/splits retain only emitted source provenance and
  enforce byte, cardinality and origin bounds without publishing escaping facts.
  Column projections require every requested field; two-input merges rebuild
  provenance from winning entries after numeric reindexing and string overwrites.
  Direct noncapturing ordinary closures share the inline callback compiler and
  dependency/parameter/expansion checks. Destructured first-match searches use
  required-field reads before each visited condition, then stop at the match.
- Checked integer division/remainder and bitwise instructions reject implicit
  coercions and unsafe bounds while retaining numeric source provenance.
  Byte replacement/repetition validate expansion before allocation and publish
  no escaping facts. Reversal preserves per-entry provenance and key rules.
  Terminal integer switches use proven integer tests and one pure return per
  arm, selecting default only after all tests fail and never merging unused
  selector or return origins into the selected result.
- Callback truth outcomes are separate from literal equality. Each normal return,
  including implicit null, is converted before joining truth outcomes. Agreeing
  falsy returns can remove entries without treating different literals as equal.
- Finite `array_filter` inputs reuse callback binding and sink contracts in
  value, key or combined mode. Retained entries keep their original provenance;
  predicate results never act as transformations. Unknown truth keeps possible
  entries without establishing complete output membership. Mutable entry values
  establish no output-field proof.
- Returned closure contracts contain only parameter metadata, symbolic values,
  bounded nested shape templates and sinks. Capture-free closures and immutable by-value captures can cross
  project boundaries; references, mutable captures, generators and static state
  cannot. Each caller supplies its own factory argument snapshots.
- Indirect native closes remain pending until the exact result is proven true.
  Fixed quiet wrappers returning an unchanged close result reuse that relation,
  including supported wrapper chains and closed method calls. Scalar return
  coercions establish no such boolean identity proof.
  Saved results retain that proof only while the pending operation is current;
  failure branches, later operations and escapes establish no close proof.
- Closure invocation frames copy operation states. A returned fresh resource gets
  a caller identity; a borrowed identity preserves the existing caller state.
  Only states shared by normal completions are projected, and a newly observed
  close requires proven success. Other callee-local identities are dropped.
- `Flow().ReferenceResult` also projects reference outputs from a proven
  final or private method. Nullable, escaped and PHPDoc-only receivers do not
  establish that replacement proof. Multiple reference outputs require distinct,
  unaliased local cells; globals, static locals and element lvalues remain unknown.
- Fixed quiet wrappers project common `fread`, `fwrite` and checked-close states
  onto proven borrowed resources. Escapes, repeated actual handle identities,
  reference parameters and variadics establish no effect proof.
- Catch paths are pruned only for blocks proven non-throwing. Calls, uncertain
  reads or writes, callbacks and object destruction keep exception paths;
  `finally` blocks follow the applicable exits. `declare(ticks=…)` disables
  pruning for the whole file.
- Ambiguous declarations, escaped resources, unsupported operations, recursion
  and exhausted budgets discard definite facts: an unknown result is never
  proof of a bug.
- Dependency callables have no published summaries: a lookup that no
  snapshot file declares goes to the options' `Vendor` provider, which
  summarizes the single dependency file declaring the callable (or the class
  whose metadata is asked) alone, without a snapshot or further provider, and
  memoizes per file and per key. Results therefore never depend on which
  lookup comes first. Snapshots built with different providers are
  incompatible; `Engine.WithFlow` adopts the snapshot's provider. The
  editor's provider records what each answer and each file's summaries asked
  the index: after a declaration change, `Drop` forgets in place those the
  change reaches (a lookup computed across a `Drop` is computed again), and
  keeps their keys pending until a published build summarized again the
  files that consulted them (`Pending`, `Settle`, `FlowBuild.Published`).
- Expression depth counts nesting, not fluent links: a call or property fetch
  used as the receiver of the next link is evaluated at the same depth (parsing
  already bounds tree depth). Each evaluated call memoizes what its operands
  let escape, so later links do not walk the chain again.

Nested element facts have bounded depth and branching cost even when loops wrap an
earlier array. Exhaustion discards field detail while retaining aggregate
provenance. Return templates use a deterministic budget for the whole tree.
Whole-entry completeness and insertion order are separate from value completeness;
losing an entry invalidates complete-pack and exact-cardinality proofs. Optional
filter entries retain all possible values for single-input mapping but establish
no exact argument-pack or multi-input positional proof. Scalar
coercions and predicates discard operand array shapes. Compact templates are
immutable: unchanged subtrees and empty sets are shared, while changed fields
trigger a map copy. Predicate literals are retained only when declared parameter or return
conversion cannot change their scalar kind.

Expression values use small, lazily allocated blocks behind per-scope indices;
queries still return value copies. Branch bindings retain copy-on-write maps
whose immutable value cells remain shared when a map is cloned. Writes replace
shared cells; cells still private to one frame can be updated in place.
Lookups return value copies. Recording an unchanged fact keeps the
existing map shared. Class identity
keys may be cached, but each contract use must still record its dependency.
Summarization reuses its declaration inventory for local producer queries.
Resolved member declaration metadata is cached per call site, index identity
and revision, and PHP version. Unresolved lookups remain eligible for later
inference. Keep live receiver, visibility and contract dependency proofs at
each use.
Terminal native-value queries may skip discovery only when they produce the
same candidate as the full discovery procedure; properties, constants and
conditional alternatives keep their existing resolution path.

### Assertions

By default `assert()` establishes no guard: on PHP 7+ its arguments may be
skipped, so assignments and sanitizers inside them prove nothing. With
`flow.assertions: true`, direct `assert` calls are assumed to run and to
terminate on failure, in inference, project summaries and the LSP (which
rebuilds dependent summaries when the setting changes). Before PHP 8 a string
assertion can execute code, so a string — or any argument not syntactically
known to be non-string — invalidates local proofs; native type predicates and
strict comparisons stay usable. From PHP 8 a plain variable assertion may also
supply a guard.

File-query environments inventory local declarations without following bodies.
They mask the indexed version of the buffer immediately and compute demanded
contracts and their dependencies in isolated workers. Acyclic dependencies need
one pass; recursive closures replay in declaration order when discovery did not
already start at their first declaration. A bounded discovery budget ensures
inspection query order cannot change their contracts. Stable contracts
remain private to the environment, and only scopes whose recorded answers still
match are reused. Workers share completed global facts, pure metadata caches and
the file-local resource-identity registry; active scopes are never borrowed.
Rebasing a query environment rebuilds its local cache. Project
snapshot publication remains exhaustive through `Summarize`. Deferred worker
failures run inside the context's shared flow-data guard, so they do not disable
the inspection that happened to request the contract.

## Analysis status

Analysis gaps are reported as status reasons instead of findings:

- inference: `argument-budget`, `inference-budget`, `inference-recursion`;
- flow: `unresolved-dispatch` (no flow contract for a call), `dynamic-code`,
  `unsupported-control-flow`, `flow-budget`, and `status-limit` when the
  per-file gap list is bounded;
- `semanticquery` helpers: `query-budget` (`ctx.Gap`);
- complexity project scope: `complexity-scope` when configured scope cannot be
  fully read or exceeds its bounded analysis allowance;
- engine: `syntax-recovery`, `finding-limit`, `rule-failure`, and
  `internal-failure` when building data rules share (names, symbols, types,
  flow) crashed; `io-error` from `diagnostic.Status`; `project.AnalyzeBuffer`
  and LSP guarded analysis: `internal-failure`.

A type that reads itself (a loop-carried variable narrowed back to a class)
is first inferred with the recursive read unknown. When that type is known, it
is assumed for the recursive read and inferred again; the same type back is a
fixpoint covering every value the cycle produces, and no gap is reported.
Otherwise every cached result derived from the assumption is retracted and the
first behavior, with its `inference-recursion` gap, stands. Re-inference is
bounded per environment and never nests.

The LSP discards results from an older document version, a reopened document
or a replaced engine before publishing diagnostics or status. Lazy fixes are
tied to the analysis that produced them and are rechecked before returning
edits. Status log messages are sent only when a document's reasons change.

## Bounded analysis and input

Repository content and editor buffers are untrusted input. Preserve bounds on
source size, syntax nesting, findings, PHPDoc parsing and expansion, hierarchy
traversal and local-flow work. When adding a traversal, account for cycles and
repeated queries as well as recursion depth; cache reusable scope queries and
fall back conservatively when a budget is exhausted.

Filesystem reads belong to bounded `safeio` operations, which require regular
files and check the opened descriptor as well as the path. Adapters retain
responsibility for writes, path validation and protocol framing. Malformed or
oversized input must produce a controlled error rather than hang or panic.

A crash on one file must not end the process or other files' results. Work
fanned out per file goes through the `project` worker pool, which recovers
panics on its goroutines; `AnalyzeBuffer` turns a crash outside any rule into
an `internal-failure` result, and `fixing.Edits` computes a lazy fix's edits
under recovery. Cross-file flow composition discovers dependencies, groups
recursive files, and processes dependency groups before their readers.
Graph rediscovery and per-file summarization are bounded; summaries still
unsettled after those limits are dropped, so calls into those files read as
unresolved rather than as clean.

Use hostile-input regression tests and fuzz targets for these contracts.
Measure hot-path changes with `make bench` and allocation counts.

## Dependency enforcement

`make architecture`, included in `make verify`, checks production imports,
forbids cross-inspection dependencies and validates catalogue completeness,
unique registration, lowercase ID directories, constructors, specs and fixtures.
Each inspection package's comment opens with
`Package <pkg> implements the [native ]<ID> inspection.`, and its fixtures
follow the [naming scheme](./fixtures#files) without sidecars that restate
the defaults. It also holds each spec's `kind` to the rule's `Semantic()` and `Flow()`
markers, and inspection code to `AtLeast`/`Below` for PHP version gates.
PHP, semantic, diagnostic, analysis and fixing packages cannot depend on CLI,
LSP, reporting, project orchestration or filesystem adapters. Project
orchestration may use the PHP, semantic, diagnostic, fixing, format and
platform packages, analysis contracts, rule metadata and custom rules, but
never an adapter, the catalogue, an inspection or a test harness. The MCP
adapter may use project operations, fixing, analysis contracts, rule
metadata, the formatter, the diff renderer, `safeio`, and the PHP and
semantic packages its type and symbol answers read, but not the catalogue
or the report formats. The language server does not import the catalogue
either: the CLI hands both adapters the same inspection list, the catalogue
followed by the rules a program adds. Those analysis packages cannot import the
standard packages that reach the system (`os`, `os/...`, `syscall`, `net`,
`net/http`): what a rule needs from outside the source, such as the project
root of a file (`Context.ProjectPath`), comes from the adapter through the
analysis configuration. A package missing from the tool's table may import
nothing internal until it is added there. An exported `astquery`,
`flowquery` or `semanticquery` declaration that a single inspection uses is
reported: it belongs in that inspection's package. One that only tests use
is reported too: delete it, or move a shorthand the tests read into an
`export_test.go`. Test imports may cross boundaries
to exercise complete execution paths.

## Extending features

- Add an inspection in its ID package with its spec and fixtures, then
  regenerate the catalogue; see [Adding a rule](./adding-a-rule).
- Improve inference in `semantic/infer`, with tests there. Environment,
  expressions, operators, calls, members, variables, conditions, guards and
  invalidation have separate files in the same package and share existing caches.
- Add a fix to its inspection using diagnostic edits. Generic conflict/application
  changes belong in `fixing`; project preparation and adapter writes stay separate.
- Add a format setting in `internal/format`; see
  [Adding a format setting](./index#adding-a-format-setting).
- Add an output adapter in `output/report` using positioned diagnostic items.
  Core analysis and baselines do not depend on reporting.
- Extend syntax in `php/syntax`, then regenerate node kinds with
  `go generate ./internal/php/syntax` and verify all PHP versions. Keep arena
  ownership, parser recovery and exact spans intact.

## Generated files

`make rules-doc` regenerates `inspection/meta/descriptions.json`
(`tools/genexplain`), the public rule reference and sidebar
(`tools/rulesref`), the internal status table (`tools/rulesdoc`) and the
format settings reference `docs/guide/format-settings.md` (`tools/formatdoc`,
from the settings registry and presets). They
read specs through `internal/testing/specmd`, which also makes spec text
readable for users (see [Adding a rule](./adding-a-rule#_1-the-spec)).
`make stubs` rebuilds embedded semantic assets; rerun it whenever a change to
symbol extraction or annotation resolution alters the stub data, and bump the
index revision that `tools/genstubs` records in `VERSION`. Specifications and
inspection fixtures remain ID-based.
