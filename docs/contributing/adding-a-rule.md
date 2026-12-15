# Adding or changing a rule

The catalogue contains EA-modeled rules and native custos rules. Rule work
includes fixing a false positive, a missed case or a fix. The workflow is the
same either way: **spec first, then code**, done separately (see the
[clean-room process](./clean-room)).

## Native rules

Native rules are designed for custos, with no upstream counterpart. Their
facts are written by hand in `internal/inspection/meta/native-rules.json`,
one object per rule:

```json
{ "id": "AbstractClassInstantiation", "group": "Probable bugs", "severity": "error", "enabledByDefault": true, "hasFix": false }
```

with an optional `options` list (`name`, `type`, `default`), as in
`rules.json`. `make extract` only regenerates the EA-modeled facts in
`rules.json` and never touches this file. The group must be one of the
existing groups.

A native rule's spec is written directly in our own words, from the PHP
behavior it checks; there is no upstream inspection to read. Native rules
have no PhpStorm name and no conformance run. Their own fixtures remain
mandatory, and the implementation step is the same as for EA rules.

## 1. The spec

`specs/<ID>.md` (start from `specs/_TEMPLATE.md`) describes the rule's
behavior in our own words. It has YAML front matter
(`id`, `group`, `kind`, `needs`, `php: { min, max }`):

- `kind` is `syntax` when the rule needs nothing from other files,
  `semantic` when it needs declarations from other files and `flow` when it
  also needs project-local callable summaries. It must match the rule's
  `Semantic()` and `Flow()` markers (see the implementation step below);
  `make architecture` checks it.
- `needs` lists the semantic data the rule reads, for readers of the spec.
- `php` is the target PHP range in which the rule as a whole is active; the
  rule reference and `custos explain` show it. Leave it empty when the rule
  runs at every version, even if some checks within it depend on the
  version: those belong in the PHP versions section.

It has these sections:

| Section | Content |
|---|---|
| Summary | What the rule reports and why, for users. Shown by `custos explain` and on the rule's page. |
| Detection | Numbered conditions (D1, D2…) for a report. Rendered on native rule pages. |
| Exceptions | Numbered cases (E1, E2…) that are not reported. Rendered on native rule pages. |
| Report | Range, severity and message. |
| Fix | What the quick-fix produces (F1…), if there is one. |
| Options | Each option, its type, default and effect. Shown to users. |
| PHP versions | Version gating. |
| Examples | New PHP examples (a `json` block for a rule on `composer.json`) using the [fixture markup](./fixtures#markup). The first block, which must mark a finding, is shown on the rule's page, and the block right after it as the result of the fix, which a rule with a quick-fix must show; `TestSpecExamples` checks both against the rule (see [the example checks](./#documented-php-examples)). |
| Divergences | Intentional differences from upstream, and why. |

Rule pages and `custos explain` show the D/E labels only when the page
refers to them elsewhere, and drop parenthetical references to labels the
page does not show, such as "(D2)" in an option description. So describe
options and the summary in words ("reports empty bodies"), not by label
("enables D2"). `make architecture` rejects D/E/F labels and tables
without rows in Options; a rule without options says `None.` there, and a
rule without version gating says `No gating.` under PHP versions.

A spec describes observable behavior only: no Go identifiers, repository
paths, analysis budgets or advice to implementers. Those belong in the rule's
[implementation notes](#implementation-notes). For a behavior change, update
the spec first, in the same pull request.

## 2. The implementation

Rules live in `internal/inspection/rules/<lowercase-ID>/`. `rule.go` carries
the package comment and `New()`; the private implementation type lives there
or, for larger rules, in `<rule_snake>.go`:

```go
// rule.go
// Package unnecessarysemicolon implements the UnnecessarySemicolon inspection.
package unnecessarysemicolon

import "github.com/janalis/custos/internal/inspection/analysis"

// New returns the UnnecessarySemicolon inspection.
func New() analysis.Rule { return unnecessarySemicolon{} }
```

```go
// unnecessary_semicolon.go
type unnecessarySemicolon struct{}

func (unnecessarySemicolon) ID() string { return "UnnecessarySemicolon" }

func (unnecessarySemicolon) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KNop, syntax.KEcho}
}

func (r unnecessarySemicolon) Check(ctx *analysis.Context, n syntax.Node) {
	// follow the spec's D/E items in order; ctx.Report(span, msg, fixes...)
}
```

- The package comment opens with
  `Package <pkg> implements the <ID> inspection.`, or `the native <ID>
  inspection.` for a native rule; further sentences may follow.
  `make architecture` checks it.
- List only the node kinds the rule needs; the engine dispatches by kind.
  Whole-file rules also implement `analysis.FileRule` (`CheckFile`).
- Semantic data is lazy: `ctx.Names()`, `ctx.Index()`, `ctx.TypeOf()` and
  `ctx.Flow()`. A rule that needs declarations from other files implements
  the `Semantic()` marker (`analysis.SemanticRule`); one that needs
  project-local callable summaries implements `Flow()` (`analysis.FlowRule`).
- A function, method or static call that only builds a closure (`f(...)`,
  or a PHP 8.6 partial application such as `f(?, 1)`) calls nothing, so the
  engine dispatches it only to rules implementing `PartialCalls()`
  (`analysis.PartialCallRule`), such as ArgumentCountMismatch. The shared
  call matchers (`GlobalFunctionName`, `NativeBuiltin`, `NativeMethod`)
  answer the same for every rule, so a rule that finds calls by walking
  from another node checks `ArgList.Partial()` itself. A rule about the
  arguments a call binds (an unsafe option, a weak key) may opt in too: a
  partial application binds the arguments it is written with, and every
  call of the closure uses them.
- Keep rule-specific helpers and companion tests in the inspection package.
  Shared helpers live in `astquery`, `flowquery` and `semanticquery`; see
  [Inspection helpers](./architecture#inspection-helpers). Tests build a
  one-rule engine with `ruletest.Engine(t, New(), version)`.
- Do not edit `internal/inspection/catalogue/catalogue.go` by hand: it is
  generated from the rule facts and the rule packages, in group execution
  order and sorted by ID within each group. Run
  `go generate ./internal/inspection/catalogue` (also part of
  `make rules-doc`) once the rule's facts and `rule.go` exist; a test fails
  when the committed file is stale, and `make architecture` checks complete
  and unique registration.
- A fix is a `diagnostic.Fix{Title, Edits}` whose `Edits` function returns text
  edits on exact byte ranges. A fix must never change behavior or produce
  invalid PHP; when that cannot be guaranteed, do not offer it.
- Messages are short and imperative: *"Stray semicolon; remove it."*
- Version-gate the rule on `ctx.PHP` when the spec says so, with
  `ctx.PHP.AtLeast(phpversion.PHP80)` or `ctx.PHP.Below(phpversion.PHP80)`
  (`make architecture` rejects `<`/`>=` on version constants).

### Complexity quick-fixes

A Complexity rule's quick-fix must stay a fix a reviewer can read: on the
spec example, the result has at most twice the non-blank lines of the
example, and it is written in the Symfony coding standard, byte for byte
(indented from the surrounding code, one statement per line, `[]` from PHP
5.4). `TestSpecExamples` enforces both. A faster algorithm that needs more
code than that is not offered as a quick-fix: the spec's Fix section says
"No quick-fix." and describes the approach in prose. Keep generated
temporaries few and short-named, check eligibility once and fall back to the
original code once, and release a temporary only when its destruction time
can be observed.

### Implementation notes

This is the reference for `NOTES.md`; other files only point here. When a
rule has something worth keeping that the spec must not say, add
`internal/inspection/rules/<lowercase-ID>/NOTES.md`: a non-obvious algorithm,
budgets and limits, reliance on shared helpers, or known gaps. Create it only
when there is such content. Start with `# <RuleID> implementation notes`,
then use free `##` sections, written in our own words.

## 3. Fixtures and checks

1. Write or extend the [fixtures](./fixtures) in
   `internal/inspection/rules/<lowercase-ID>/testdata/`.
2. `make fixtures RULE=<ID>`.
3. For EA-modeled rules, `make conformance RULE=<ID>` when you have the
   upstream checkout. A mismatch means the spec is wrong or incomplete, or the
   difference is an intentional divergence to document.
4. Touching a hot path? Add or extend a benchmark (`make bench`).
5. `make rules-doc`, then `make verify`. The rule reference marks a rule as
   having a quick-fix when one of its `*.fixed.*` fixtures differs from its
   source, which is why fixture changes need `make rules-doc` too. `custos fix`
   runs only the rules so marked, and `make fixtures` fails when a rule reports
   a quick-fix without being marked: run `make rules-doc` after adding one.
6. Add a line under `## [Unreleased]` in `CHANGELOG.md`.
