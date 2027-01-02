# Command line

```sh
custos analyse [flags] [paths...]   # report problems
custos fix [flags] [paths...]       # apply quick-fixes
custos format [flags] [paths...]    # format code (--check to only report)
custos explain <rule>               # describe a rule and its options
custos rules [--json]               # list rules
custos test-rules [dir]             # run custom rules over their fixtures
custos lsp                          # language server over stdio
custos mcp [flags]                  # MCP server for AI agents (stdio or HTTP)
custos self-update [--check] [--version X.Y.Z]
                                    # update to the latest release
custos version
```

`analyze` is accepted as an alias of `analyse`, `--version` of `version`, and
`help`, `-h` or `--help` print the list above. Run `custos <command> -h` for
the flags of a command. Flags can be written `--php 8.1` or `--php=8.1`.

## Paths

Paths on the command line are relative to the current directory. Without
paths, custos uses `paths` from `custos.json`, or else the
[project root](./configuration#project-root). Some directories are
[always skipped](./configuration#excluded-directories). Directories are
searched for files ending in `.php`, lowercase (plus the few files some rules
read, such as `composer.json`); `.phtml` or `.inc` files are only analyzed
when named on the command line, which works whatever the extension. A symlink
found in a directory is analyzed only when it leads to a file inside that
directory.

Before checking files one by one, custos indexes the symbols declared under
`paths` from `custos.json` (even when the command line names fewer files) and
under `vendor/` (or Composer's `config.vendor-dir`), so rules know the
classes and functions your code uses, whichever files a run checks. In
`vendor/`, test directories, `exclude` entries and the Composer-installed
`janalis/custos` package are left out. Run `composer install` first: without
`vendor/`, types from dependencies are unknown and rules that need them stay
silent.

When your code calls a function or method of a dependency, custos reads the
one file under `vendor/` that declares it and summarizes it, once per run (or
editor session), so request data passed through library wrappers is followed
like data passed through your own. Each dependency file is summarized on its
own; files over 512 KB and callables declared more than once are left out.

The declarations of the files custos indexes without checking them are kept
between runs, under `custos` in the user cache directory (for example
`~/.cache/custos` on Linux, `~/Library/Caches/custos` on macOS), or in
`$CUSTOS_CACHE_DIR` when it is set. A file is parsed again when its size or
modification time changes, and the whole cache is set aside when the custos
binary, the target PHP version or the parse and inference options change, so
results are the same with or without it. `--no-cache` neither reads nor
writes it. When custos writes to the cache, it deletes its own files there
that no run used for 7 days.

The same cache keeps the cross-file summaries of the checked files. A run
after an edit summarizes again only what the edit reaches: a file whose
source did not change keeps the summaries the code it calls still supports.
The summaries are set aside, and the run summarizes every file, when a
checked file declares something else (a new function, another type or
default; moving code or editing bodies does not count), when the set of
checked files changes, when a file read for its declarations but not
checked changes (a dependency, or a project file outside the checked
paths), when the command runs from another directory, or when such a file
was modified in the last two seconds. Runs over different paths keep their
own summaries, so checking one file before a commit leaves those of the whole
project in place: custos keeps the four sets used last, and that of the last
run over most of the project, for each project and its settings. Findings are the same with or without them.

`analyse` also keeps each checked file's findings. A later run reports them
again, without checking the file, when the file's source is the same and
nothing its findings depend on changed: the checked files' declarations,
the cross-file summaries, the files read for their declarations, Composer's
metadata, the enabled rules and their settings, the baseline, `--parse-once`
and the directory the command runs from. An edit inside a function body that
leaves what the function does for its callers as it was is checked alone;
one that changes it, or changes a declaration, has every file checked again.
Findings are kept in as many sets as summaries, one for each list of checked
files and rule configuration. `fix` never takes findings from the cache.

Cross-file flow follows dependencies even on a first run. Recursive groups
are analyzed under bounded work limits; summaries that do not settle are
left unresolved.

With `--flow-order`, the cache also keeps the order in which the run
summarized the checked files. The next run uses it as a scheduling hint,
which can avoid repeating summaries during dependency discovery. Setting
`flow.order` to `true` in [`custos.json`](./configuration) has the same
effect, also in the language server.

## Common flags

These apply to both `analyse` and `fix`:

| Flag | Meaning |
|---|---|
| `--php 8.1` | Target PHP version; overrides the [usual sources](./configuration#target-php-version). |
| `--rule A,B` | Run exactly these rules (rule IDs or PhpStorm names, in any case), even ones off by default or disabled in `custos.json`. |
| `--all` | Enable every rule, including the ones off by default, except those `custos.json` sets to `"enabled": false`. |
| `--comparison-style regular\|yoda` | Preferred operand order for comparison rules and their quick-fixes. |
| `--config DIR` | Start the search for the [project root](./configuration#project-root) here. DIR must exist; its `custos.json` may be named instead. |
| `--exclude a,b` | Extra directories to skip, as `exclude` in `custos.json`. |
| `--no-cache` | Do not reuse or save the [declarations of dependencies, cross-file summaries and findings](#paths) between runs. |
| `--flow-order` | Summarize cross-file flow in the [order the last run saved](#paths): a scheduling hint for dependency discovery. |
| `--parse-once` | Parse each analyzed file once and keep its syntax tree until it is analyzed, instead of parsing it again in each phase, and keep the types inferred for a file between its cross-file flow summaries. Compared with a run without it: faster (about 1–12% on large projects, most where flow summaries are redone often) at the cost of memory (about 30–65% more at peak). Findings are the same, except possibly where type inference reaches its recursion limit. `analyse` only: `fix` ignores it. |
| `--cpuprofile FILE` | Write a Go CPU profile of the analysis to FILE (for `go tool pprof`). Samples taken while a rule runs carry a `rule` label with its ID: `go tool pprof -tags FILE` lists the time per rule. Data rules share, such as inferred types and flow, is charged to the first rule that needs it in each file. |
| `--complexity` | Opt into the [Complexity rules](#complexity-analysis): report callable costs and algorithm optimization opportunities. |
| `--memprofile FILE` | Write a Go allocation profile of the analysis to FILE (for `go tool pprof`). |

## analyse

| Flag | Meaning |
|---|---|
| `--format text\|json\|checkstyle\|github\|sarif` | Output format (default `text`). |
| `--fail-on info\|warning\|error\|never` | Exit 1 when a finding has at least this severity (default `warning`). |
| `--baseline FILE` | Ignore the findings recorded in FILE, relative to the current directory. The file must exist and be a baseline. |
| `--stdin`, or the path `-` | Analyze standard input. Not combined with other paths or `--generate-baseline`. |
| `--stdin-path FILE` | File standard input stands for, which need not exist: its configuration, exclusions and baseline entries, and the name in messages. Default `stdin.php`. |
| `--generate-baseline FILE` | Record all current findings in FILE, relative to the current directory, and exit 0. |
| `--stats` | Print file and rule counts, the target PHP version and its source, and the time taken on stderr, plus the number of findings the baseline suppressed. |

Without `--baseline`, `analyse` uses `baseline` from `custos.json`. See
[Baseline](./suppressing#baseline).

```sh
custos analyse --stdin --stdin-path src/A.php < src/A.php   # an unsaved or staged version of a file
```

The text read replaces that file in the symbol index, so the findings are
those of `custos analyse src/A.php` once it is saved. A file in an
[excluded directory](./configuration#excluded-directories) is not analyzed:
custos says so on stderr and exits 0.

Output formats:

- `text`: `file:line:col: severity: message [Rule] (fixable)` and a summary
  line. A finding whose quick-fix is risky ends with `(risky fix)` instead:
  `fix` applies it only with `--allow-risky`.
- `json`: `{"files": N, "findings": [...], "analysis": {...}}`, each finding
  with `path`, `line`, `column`, `endLine`, `endColumn`, `rule`, `severity`,
  `message` and `fixable` (`fix` applies its quick-fix without
  `--allow-risky`), plus `risky: true` when that quick-fix is risky.
- `checkstyle`: Checkstyle XML, read by many CI dashboards. Each error's
  `source` is `custos.<Rule>`.
- `github`: GitHub Actions workflow commands, shown as annotations on the
  pull request diff, titled with the rule ID. `info` findings become notices.
- `sarif`: SARIF 2.1.0, for GitHub code scanning and other SARIF viewers.
  `info` findings have the `note` level.

Lines and columns start at 1 in every format. A column counts Unicode
characters (code points), not bytes, so `é` is one column; SARIF declares it
with `columnKind: unicodeCodePoints`.

## Tool findings

Three findings come from custos itself rather than from a rule, at `error`
severity:

| Rule | Meaning |
|---|---|
| `syntax` | The file does not parse; findings of other rules may be missing. |
| `io` | The file could not be read. |
| `internal` | A rule failed on the file; the other rules still ran. |

They count for `--fail-on` like any other error, so a syntax error fails the
default run, and they are never recorded in a [baseline](./suppressing#baseline).
One `internal` finding is a `warning` instead: a file with more than 10,000
findings reports 10,000 of them and says so.

## Analysis status

Besides findings, custos reports whether each file was analyzed completely.
When a rule could not reach a conclusion somewhere, for example because the
code is too dynamic or an analysis budget ran out, the file is *incomplete*:
custos then stays silent there rather than guess, so a clean result is not a
proof that the code is correct.

- The CLI prints `custos: analysis incomplete in N file(s): reasons` on
  stderr. The status never changes the exit code.
- JSON output has `analysis.complete` and `analysis.incomplete` (file, range
  and reason of each gap); SARIF has the same object in the run's
  `properties.analysis`.
- The language server logs a message when a document's status changes; see
  [Editors](./editors).

| Reason | Meaning |
|---|---|
| `dynamic-code` | Code built or evaluated at runtime. |
| `unresolved-dispatch` | A call whose target or behavior is unknown. |
| `unsupported-control-flow` | Control flow the analysis does not model. |
| `query-budget`, `flow-budget`, `argument-budget`, `inference-budget` | An analysis limit was reached. |
| `complexity-budget` | An analysis limit was reached while estimating costs. |
| `complexity-scope` | A file the cost estimates need could not be read, or the files were too many or too large. |
| `inference-recursion` | A type depends on itself recursively. |
| `syntax-recovery` | The file has a syntax error; the parser recovered. |
| `finding-limit` | The file has too many findings; the rest are dropped. |
| `rule-failure` | A rule failed on the file. |
| `io-error` | The file could not be read. |
| `internal-failure` | custos hit an unexpected error on the file; the checks it affected were skipped. |
| `status-limit` | Too many gaps; the list was cut short. |

## fix

| Flag | Meaning |
|---|---|
| `--dry-run` | Do not write files. |
| `--diff` | Print a unified diff of the changes. |
| `--allow-risky` | Also apply risky quick-fixes, which rest on a documented assumption about the code. |
| `--baseline FILE` | Leave alone the findings recorded in FILE, relative to the current directory. The file must exist. Without it, `fix` uses `baseline` from `custos.json`. |

Quick-fixes are applied repeatedly until nothing changes (at most 10 rounds),
since one fix can reveal another finding. A file that cannot be read or
written is reported and the other files are still fixed; `fix` then exits 2.
So is a file that changed after custos read it, such as one saved in an
editor meanwhile: it keeps its new content. `format` does the same.
A file that does not parse is named on stderr, as it may lack fixes.
custos never writes through symlinks. `fix` has no `--fail-on`: it exits 0
whether or not findings remain.

## format

`custos format` lays out the code of the same files as `analyse` (minus the
files `format.exclude` lists) with the project's format configuration. See
[Formatting](./formatting) for presets, settings and ignore comments, and
[Format settings](./format-settings) for every setting.

```sh
custos format                           # rewrite the files that change
custos format --check                   # list what would change; exit 1 if anything would
custos format --dry-run --diff src      # print a unified diff, write nothing
custos format --stdin --stdin-path src/A.php < src/A.php   # standard input to standard output
custos format --show-config src         # each setting, its value and its source
```

| Flag | Meaning |
|---|---|
| `--check` | Write nothing; list each change and exit 1 if a file would change. |
| `--dry-run` | Write nothing; as `--check` for files. With `--stdin`, print the formatted code and exit 1 if it changed. |
| `--diff` | Print a unified diff of the changes instead of the listing. Files are written unless `--check` or `--dry-run` is given. |
| `--report text\|json\|checkstyle\|github\|sarif` | Listing format of the changes (default `text`); not with `--diff`. |
| `--stdin`, or the path `-` | Format standard input to standard output. Not combined with other paths. |
| `--stdin-path FILE` | File standard input stands for: its configuration, `.editorconfig`, `format.exclude` and the name in messages. |
| `--preset NAME` | `auto`, `psr1`, `psr12`, `per`, `symfony`, `laravel` or `drupal`; overrides `format.preset`. |
| `--set id=value` | Set one [setting](./format-settings), over every other source; repeatable. The value is JSON when it parses (`--set line_length=100`), else text; a list takes comma-separated items (`--set trailing_comma=arrays,match`). |
| `--allow-risky` | Apply the preset's [risky settings](./formatting#risky-settings). |
| `--show-config` | Print each setting for the first path (default `.`) with its value and source, then exit. |
| `--php 8.1` | Target PHP version: the formatter parses at it, and version-dependent spellings (trailing commas, short `list()`) follow it. |
| `--config DIR` | Start the search for the [project root](./configuration#project-root) here. DIR must exist; its `custos.json` may be named instead. |
| `--exclude a,b` | Extra directories to skip, as `exclude` in `custos.json`. |
| `--no-cache` | Neither skip nor remember the files known to be formatted. |

The listing goes to stdout, one line per change under its file, with the
setting behind it (`format.<setting>`); the summary
(`N file(s) reformatted, N unchanged, N skipped`) goes to stderr. Without
`--check` or `--dry-run`, only what formatting cannot fix (long lines, with
`report_long_lines`) is listed. Files with syntax errors or an ignore comment
are skipped; the first ones with a warning.

## explain and rules

```sh
custos explain UnnecessarySemicolon     # summary, options, suppression comment
custos rules                            # ✓ marks implemented rules; group, severity, default
custos rules --json                     # the full catalogue, for tooling
```

`rules --json` lists one object per rule with `id`, `legacyId` (the PhpStorm
name of EA rules), `group`, `severity`, `enabledByDefault`, `hasFix`,
`implemented`, and, when set, `experimental`, `options`, `typeCheck` (the
[`typeCheck`](./configuration#type-checking) level that enables the rule) and `suppressedBy`
(the rules whose suppression comments also silence this one). Both list and
explain the project's [custom rules](./custom-rules) too.

## test-rules

```sh
custos test-rules                       # fixtures under custos-tests/ (customRuleTests)
custos test-rules path/to/fixtures      # another directory
```

Runs each rule alone over its fixtures and compares findings and quick-fixes
with what they expect (see [Testing rules](./custom-rules#testing-rules)).
`--config` names the directory to look for `custos.json` from; unlike the
other commands, it defaults to the current directory, since the argument names
the fixtures, not the project.

## lsp

`custos lsp` serves the Language Server Protocol over stdin and stdout, the
only transport; `--stdio` is accepted for clients that always pass it. See
[Editors](./editors).

## mcp

`custos mcp` serves the Model Context Protocol to AI agents. See
[MCP server](./mcp) for setup and tools.

| Flag | Meaning |
|---|---|
| `--stdio` | Use stdin and stdout (the default). Cannot be combined with `--http`. |
| `--root DIR` | Workspace root for stdio. Cannot be combined with `--workspaces`. |
| `--workspaces FILE` | Private JSON file listing workspaces, identities and transport settings. |
| `--storage DIR` | Private directory for checkpoints, outside every workspace. |
| `--http ADDR` | Serve Streamable HTTP at ADDR instead of stdio. |
| `--tls-cert FILE`, `--tls-key FILE` | HTTPS certificate and key for `--http`. |

`mcp` takes flags only, no paths.

## self-update

`custos self-update` updates custos the way it was installed. See
[Updating](./installation#updating) for how each install is handled and
for the notice that `analyse` and `fix` print when a release is out.

| Flag | Meaning |
|---|---|
| `--check` | Only report whether a newer release exists; exit 1 when one does. |
| `--version X.Y.Z` | Install this release instead of the latest, including an older one. Release binaries only. |

## Memory

`analyse` and `fix` run Go's garbage collector less often than the default
(`GOGC=200` instead of `100`): most of their heap stays live until the run
ends, so collecting less saves time at the cost of a larger peak heap. To
keep that peak within the machine, they also set a soft memory limit of three
quarters of the physical memory (on Linux, of the cgroup memory limit when
the process's group or one of its ancestors sets a lower one), near which the
collector works harder again. Where the memory cannot be read (on Windows and
the BSDs, or without `/proc` on Linux), they keep the runtime defaults.

Setting `GOGC` in the environment, to any value including `off`, leaves the
collector entirely to it: neither setting is changed, for example `GOGC=100`
to trade speed for a smaller peak. Setting only `GOMEMLIMIT` replaces the
soft limit and keeps `GOGC=200`. `lsp` and `mcp` keep the runtime defaults.

The soft limit is per process: several runs at once (`make -j`, a CI matrix
on one machine) may each grow toward three quarters of the memory. For
parallel runs, set `GOMEMLIMIT` to each process's share, or `GOGC=100`.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success; no finding at or above `--fail-on`. |
| `1` | Findings at or above `--fail-on`; with `format --check` or `--dry-run`, a file would change; with `self-update --check`, a newer release exists; with `test-rules`, a fixture failed. |
| `2` | Usage error (including no or an unknown command), [configuration](./configuration#validation) error, files `fix` could not process, files `format` could not format (a read or write error, or a result its safety check refused), or a failed update. |

`--fail-on` only applies to `analyse`.

## Complexity analysis

`custos analyse --complexity` opts into the **Complexity** rule category and
callable cost reporting. These native rules are separate from the Performance
category and remain disabled by default. They can also be enabled individually
with `--rule` or configuration, or together with other categories through `--all`.
The flag reports modeled time and auxiliary space for functions, methods, closures
and arrow functions, alongside recognized optimization opportunities.
Resolved calls can reuse costs from PHP files in the configured project paths,
while callable reports cover only the requested files. Extra scope reads are
bounded; unavailable or oversized scope produces unknown estimates.
Ordinary analysis is unchanged. Explicitly disabled Complexity rules stay
disabled; `--rule` narrows optimization findings while retaining callable reports.
Selecting Complexity rules without `--complexity` reports their findings without
adding callable estimates.

Complexity analysis requests additional semantic proofs and bounded project
context. It can take more time and memory than ordinary analysis, and callable
estimates add work beyond selecting the rules alone. A warm findings cache does
not eliminate all semantic preparation. Compare the modes on your own project
and cache state rather than assuming a fixed latency.

```sh
custos analyse --complexity src
custos analyse --complexity --format json src
custos fix --complexity --dry-run --diff src
custos fix --complexity --allow-risky --dry-run --diff src
```

Independent input sizes retain separate symbols. Estimates are model-based
upper bounds, not proofs that an algorithm is optimal. Unsupported calls,
loops and recursive patterns produce unknown costs and explanations. Hash-based
improvements use expected lookup costs and state that assumption. Auxiliary
space excludes inputs and returned output, and includes temporary collections
and call stacks where supported.

Repeated aggregation requires proven integer collection elements; joining and
deduplication require native strings and retained loop growth. Their region
models count visited entries and relevant processed/rendered bytes. Implementation-specific
deduplication overhead remains unknown, and these diagnostics have no quick-fix.

Strict searches of growing integer/string collections and whole-string
transforms, splits, replacements, default collection filtering, and set
operations retain their own examined or produced data volumes. Direct splits,
searches, digests, and replacements of unchanged native strings, plus joins
and default filters of unchanged native collections, can be reported for reuse; these diagnostic rules
provide no eager-hoisting or incremental-rewrite quick-fix.

Callable estimates appear as ordinary informational findings with rule ID
`ComplexityEstimate` in every output format. They never trigger `--fail-on`
and are excluded from baselines. Optimization findings follow the usual
severity, suppression and baseline behavior.

Optimization rules also recognize canonical bubble sorting, repeated sums of
growing prefixes, and repeated scans to build per-key groups. Their guarded
whole-function rewrites require risky-fix opt-in; unsupported inputs retain
the original algorithm.

`custos fix --complexity` applies supported safe quick-fixes. Add `--allow-risky`
to accept fixes with documented memory or evaluation-timing tradeoffs. A
finding without a supported transformation remains unchanged. Preview changes
with `--dry-run --diff`.

The optimization catalogue also recognizes repeated `array_shift` draining,
repeated per-key counting scans, and sorting solely to select a minimum or
maximum. Their guarded rewrites require PHP 8 or later and `--allow-risky`.

Additional patterns include strict deduplication by repeated scans, reversal
through repeated `array_unshift`, and repeated fixed-window sums. Their
guarded PHP 8+ rewrites require `--allow-risky`; unsupported inputs retain
the original algorithm.

Optimization rules also cover repeated strict `array_search`, fixed-window
minimum/maximum scans, and repeated string prepending. Guarded PHP 8+ fixes
require `--allow-risky` and retain the original algorithm for unsupported inputs.

Strict intersection/difference filtering can use guarded indexing with
`--allow-risky`. Exact byte-string draining and reversal algorithms have safe
PHP 8+ fixes; they preserve raw bytes rather than Unicode characters.

Range sums, per-key sum scans, and repeated single-byte searches can use
guarded PHP 8+ indexes with `--allow-risky`. Findings disclose memory and
cost assumptions; unsupported values retain the original algorithm.

Order checks, fixed top-k selections, and repeated rank scans can use
guarded PHP 8+ algorithms with `--allow-risky`. Findings state workload
tradeoffs; unsupported inputs retain the original comparison behavior.

Repeated arbitrary-range extrema, per-key extrema, and single-byte counts
can use guarded PHP 8+ indexes with `--allow-risky`. Range indexing states
its preprocessing and workload limits; unsupported inputs retain original errors.

Multiset equality, sorted duplicate checks, and sorted middle-element
selection can use guarded PHP 8+ fixes with `--allow-risky`. Median
selection uses a deterministic linear-time algorithm; unsupported inputs
retain the original sorting behavior.

Two-sum existence, strict set containment, and equal-pair counting can use
guarded PHP 8+ hashes with `--allow-risky`. Rewrites preserve distinct
positions, repeated-needle set semantics, and strict comparison types.

Window/grouped distinct counts and numeric interval scans can use guarded
PHP 8+ fixes with `--allow-risky`. Findings state memory and workload
tradeoffs; unsupported inputs retain original comparison behavior.

Interval sums, sliding-window medians, and range distinct counts can use
guarded PHP 8+ indexes with `--allow-risky`. Findings disclose preprocessing,
workload thresholds, and temporary storage; unsupported inputs retain original behavior.

First-row lookups, inversion counts, and cross-collection equal-pair counts
can use guarded PHP 8+ fixes with `--allow-risky`. Rewrites preserve first-match
order, strict comparison, and pair multiplicities; unsupported inputs retain original behavior.

Repeated key membership has a safe PHP 8+ fix preserving strict key types
and null-valued entries. Shrinking common-prefix loops and repeated suffix
searches have guarded byte-string fixes requiring `--allow-risky`.

Mode selection, strict value-frequency queries, and inclusive interval-existence
scans also have guarded indexing rules. Mode selection preserves the first
encountered value when frequencies tie.

Loop-invariant rules cover supported integer-array aggregates, array-key
construction, and byte-string transforms. Their proofs distinguish unchanged
contents from unchanged keys and order. Caches populate at the original first
use, so zero iterations and short-circuited expressions do not evaluate the
operation early. Unknown mutation or alias effects withhold a quick-fix.

Selected membership, repeated-sort, and growing-merge rules also recognize
methods, closures, and bounded statement regions. A diagnostic does not imply
a fix is available: callbacks, aliases, live loop variables, and surrounding
side effects require separate proof. Indexing and caching fixes require
`--allow-risky` and retain unsupported behavior through their original path.

Growing-loop diagnostics cover repeatedly sorting an expanding collection,
searching an expanding string, and materializing an expanding array for a
small immediate result. They require connected growth and repeated-use proofs;
unknown aliases, references, or dispatch do not establish a warning. Full
intermediate snapshots may inherently require the work. These rules offer no
quick-fixes and do not promise that every repeated operation can be removed.

Growing-state diagnostics track retained collection paths through serialization
and hashing helpers. Regex diagnostics cover a bounded subset of potential
restart rescanning and overlapping generated wildcard fragments, only when
a regex consumer is established. Regex engine optimizations and input contents
can affect runtime, so findings state potential backtracking costs rather than
universal complexity bounds. These rules offer no quick-fixes and never execute
user patterns during analysis. Missing alias or dispatch proofs remain unknown. Growing-state paths with
explicit reference, dispatch, or runtime-exclusion uncertainty are informational
and conditional; they do not establish a quadratic runtime.

Cursor-based parser diagnostics identify unbounded suffix processing, repeated
cursor-helper scans, and repeated Unicode-prefix scans. They use bounded,
project-scoped summaries of the exact analyzed sources and report through the
same findings as other rules. Missing or ambiguous callees remain unknown.
These rules offer no quick-fixes: regex anchors, UTF-8 validation, malformed
input, and grapheme boundaries require separate semantic review. A local
suffix-copy finding does not by itself prove that a whole traversal is
quadratic; caller diagnostics state the established iteration assumptions.

Window XOR can use a rolling mask, target-XOR subarray counts can use prefix
frequencies, and bounded range-value counts can use offline threshold events.
These guarded PHP 8+ fixes require risky-fix opt-in and run the original body
for unsupported data. Predecessor queries and window products also recognize
materialized slices, while longest target-sum scans recognize nested
conditions. Indexes may use extra memory and do not guarantee every workload
is faster.

Range predecessors can use an offline threshold index, longest target-sum
subarrays can use earliest prefix positions, and window products can use
rolling nonzero products and zero counts. These guarded PHP 8+ fixes require
risky-fix opt-in and run the original body for unsupported data. Successor
and anagram queries also recognize materialized slices, while zero-sum scans
recognize nested conditions. Indexes may use extra memory and do not guarantee
every workload is faster.

Range successors can use an offline threshold index, longest zero-sum
subarrays can use earliest prefix positions, and substring-anagram queries
can use exact byte-position counts. These guarded PHP 8+ fixes require
risky-fix opt-in and run the original body for unsupported data. Anagram
indexing includes an alphabet factor of at most 256 byte buckets; it uses
no probabilistic hashes. AND/product queries also recognize materialized
slices, and subarray-range totals recognize min/max updates. Indexing uses
extra memory and does not guarantee every workload is faster.

Range AND and product queries can use sparse and prefix indexes; subarray-range
totals can use extrema ownership spans. These guarded PHP 8+ fixes require
risky-fix opt-in and run the original body for unsupported data. Range XOR
also recognizes materialized slices, subarray-maximum totals recognize max
updates, and rotations recognize countdown loops. Indexes may use more memory
and do not guarantee every workload is faster.

Range XOR queries can use prefix indexes, subarray-maximum totals can use
ownership spans, and repeated array rotations can use normalized slices.
These guarded PHP 8+ fixes require risky-fix opt-in and run the original body
for unsupported data. Range OR also recognizes materialized slices, while
subarray-minimum and stock-profit rules recognize min/max updates. Indexes
may use extra memory and do not guarantee every workload is faster.

Stock-profit and subarray-minimum scans can use linear algorithms; repeated
range bitwise-OR queries can use a sparse index. These guarded PHP 8+ fixes
require risky-fix opt-in and run the original body for unsupported data.
Range medians also recognize descending sorts, nearest-value scans recognize
both subtraction directions, and histogram searches recognize min/max updates.
Indexing may use additional memory and does not guarantee every workload is
faster.

Histogram rectangle searches and trapped-rainwater scans can use linear
algorithms; suffix-set counts can use reverse-byte tries. These guarded PHP 8+
fixes require risky-fix opt-in and run the original body for unsupported data.
Range selection also recognizes descending sorts; range ranks and substring
byte frequencies recognize materialized slices. Indexes may use additional
memory and do not guarantee every workload is faster.

Next-greater-element scans and longest distinct-byte substrings can use linear
algorithms. Byte-anagram sorting checks can use frequency histograms; repeated
range selection and prefix-set counting can use rank indexes and byte tries.
These guarded PHP 8+ fixes require risky-fix opt-in. Increasing-subsequence,
nearest-value, and strict range-frequency rules also recognize equivalent max,
inline-distance, and materialized-slice forms. Indexing may use more memory and
does not guarantee every workload is faster.

Repeated subarray-sum counts can use prefix frequencies, matrix rectangle
sums can use a two-dimensional prefix index, and substring byte-frequency
queries can use byte-position buckets. Their guarded PHP 8+ fixes require
risky-fix opt-in and run the original body for unsupported data. Indexes use
additional memory; small rectangles and short slices may favor the original
algorithm.

Quadratic maximum-subarray sums can use a linear scan. Repeated range ranks
can use an offline threshold index, and substring palindrome queries can use
precomputed byte-palindrome radii. These guarded PHP 8+ fixes require risky-fix
opt-in and run the original body for unsupported inputs. Indexing uses extra
memory; short-range workloads may favor the original algorithm.

Quadratic increasing-subsequence length calculations can use binary-searched
tails. Repeated nearest-value queries can use a sorted index that preserves
first-occurrence ties, and strict range-frequency queries can use position
buckets. These guarded PHP 8+ fixes require risky-fix opt-in, validate native
nonreference inputs, and run the original body for unsupported data. Index
construction uses additional memory and does not guarantee every workload is
faster.

Repeated substring-set scans can use a byte-matching automaton; its completed
256-byte transition tables can consume substantial memory. Interval-containment
counts can use an offline endpoint sweep, and range medians can use persistent
frequency indexes. These PHP 8+ quick-fixes require risky-fix opt-in and validate
native, nonreferenced inputs before indexing. Unsupported data runs the original
body. Their complexity bounds describe repeated-query workloads and do not
promise a speedup for small queries or early matches.

Repeated prefix/suffix pattern-set scans can use byte tries, and interval
overlap counts can use sorted endpoints. Their guarded PHP 8+ fixes require
`--allow-risky`; findings disclose preprocessing, memory, and workload limits.
