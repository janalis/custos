# Changelog

All notable changes to custos. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `custos mcp --http` serves clients in a browser: pages of the configured
  `origins` get answers to their preflight requests and the CORS headers.
- `Context.Accepts` in the Go API tests an expression's type with subclasses,
  as a `type` constraint of a custom rule does.
- custos warns about unknown keys in custom rules, such as `"excludes"`.

### Changed

- SodiumNonceLengthMismatch, FiberResumeBeforeStart and
  ArrayMultisortLengthMismatch report errors instead of warnings: PHP 8
  throws each time. A build running with `--fail-on error` may now fail on them.

### Fixed

- `custos fix` and `custos format` no longer overwrite a file that changed
  after they read it: it is left alone, named on stderr, and the exit code is
  2. An interrupted run no longer leaves a truncated file.
- Setting `php` to the version custos assumed without it reports
  UnavailableFunction at once. The findings kept by an earlier run were
  reused.
- `--generate-baseline` writes the same file each time. Findings of one rule
  on equal lines changed places from run to run.
- OpAssignShortSyntax marks its quick-fix risky when the target holds a call:
  `$q[array_shift($k)] = $q[array_shift($k)] + 5` takes two keys, the
  compound form one.
- ForeachInvariants no longer replaces the counter of a loop that includes a
  file or evaluates code, which may read it.
- DateIntervalSpecification no longer judges a variable by the text it was
  assigned when an included file, `eval`, `parse_str($s)` or a variable
  variable may have set it since. IncorrectRandomRange and ReferencingObjects
  follow the same rules, and every rule trusting an assigned value sees
  `foreach ($a as $$name)` and `$r = &$$name`.
- UntrustedSqlConstruction, UntrustedHeaderValue and UntrustedShellCommand no
  longer report `sprintf()` or `vsprintf()` with a literal format that writes
  only numbers, such as `'… WHERE id = %d'`. UnescapedHtmlOutput also accepts
  `%ld` and, from PHP 8.0, `%h`.
- ArgumentCountMismatch no longer reports `pg_escape_string($s)` and six
  other `pg_*` functions called without a connection.
- IsCountableCanBeUsed stays silent when the operand changes between two
  evaluations, as in `is_array(next($a)) || next($a) instanceof Countable`.
- The language server answers hovers, definitions and edits while it computes
  code actions, fixes or formatting, and honors `$/cancelRequest`. Listing
  the actions of a file with hundreds of findings takes a fraction of a
  second instead of many; one request offers at most 50 suppressions.
- Fixing on save right after typing fixes the text being saved: the language
  server answered that there was nothing to fix until its diagnostics caught
  up. The Neovim recipe of the editor guide waits for the fixes before the
  file is written.
- The editor action to fix all problems in a file is not offered when only
  risky quick-fixes are left and `allowRisky` is off.
- The language server follows the protocol where it was lax: requests before
  `initialize` or after `shutdown` are refused, `exit` without `shutdown`
  ends with exit code 1, the answer to an unreadable message carries
  `"id": null`, and clients that do not take versioned edits
  (`documentChanges`) get plain ones.
- `custos mcp --http` lets running calls finish when it is stopped, by SIGTERM
  too, admits 16 calls at once as documented instead of 4, and warns at
  startup about expired credentials.
- The MCP tool `custos_workspace` lists the other workspaces when one has an
  invalid `custos.json`, whose error it reports, and honors `workspaceId`.
- `"exclude": ["src/Debug"]` in a custom rule covers the folder, like
  `"src/Debug/"`; so does `paths`. A custom rule's message may mention
  `$GLOBALS` or a variable such as `$Repository`.
- A run over a few files, such as a pre-commit hook, no longer discards the
  summaries and findings kept for the whole project: on Laravel, the next
  full run executes 4.7 billion instructions instead of 51.
- The cache directory no longer grows without end: custos deletes its files
  there that no run used for 7 days, and the declarations of deleted files.
- `custos format` takes time in proportion to the source on generated files:
  an array of 4,000 entries on one line takes a fraction of a second instead
  of many seconds, and so do long switches and member access chains.
- `--diff` uses a fraction of the memory on files with thousands of changed
  lines. Past 4,000 of them, the changes of a file print as one hunk.
- MissingOrEmptyGroupStatement takes time in proportion to the number of
  `foreach` loops in a function, not to its square.
- The MCP tool `custos_prepare_fixes` analyzes a file once, however many of
  its fixes are chosen: ten fixes in one file take a tenth of the time.
- Twelve cURL rules, such as CurlExplicitInfiniteTimeout and
  BasicAuthenticationOverPlainHttp, read options set with
  `curl_setopt_array()` and a literal array, which silenced them.
  UntrustedNetworkDestination follows a URL through a function that sets it so.
- UntrustedLdapFilter, UntrustedXmlWriterRawContent,
  UntrustedXmlExternalEntityExpansion, DynamicCorsOriginWithoutVary,
  AeadDecryptionTagLengthUnchecked, PasswordUsedDirectlyAsEncryptionKey and
  RequestControlledSessionId still report request data after an unrelated
  call, such as `ldap_connect()`. UntrustedLdapFilter accepts
  `$_SERVER['REMOTE_ADDR']`, which holds no filter syntax.
- DynamicCallsToScopeIntrospection reads a callback passed by name, such as
  `array_filter(callback: 'compact', array: $rows)`, and UnqualifiedReference
  checks the callback of `array_walk_recursive()`.

## [0.3.8] - 2027-01-01

### Added

- `custos analyse --stdin --stdin-path FILE` (or the path `-`) analyzes
  standard input as FILE, with its configuration, baseline and cross-file
  facts.
- The MCP guide shows how a UTCP client uses `custos mcp` through its MCP
  plugin, over stdio or HTTP.

### Changed

- ArgumentCountMismatch no longer looks for overrides of a method whose own
  signature accepts the call, which takes about 1% off the CPU time of an
  analysis of Laravel.

### Fixed

- `mb_parse_str()` without a result argument counts as a write to every local
  variable, as `parse_str()` does: CompactArguments, IntdivZeroDivisor,
  IssetArgumentExistence, MemberAccessOnNonObject and other rules no longer
  judge a variable by the value it had before.
- NeverFunctionFallsThrough no longer reports a function whose paths all end
  in calls that never return inside a `try`, `switch`, `finally` or
  `do`-`while`, and such a guard narrows the variables it tests, as one
  ending in `exit` does.
- A destructuring that binds an element by reference (`[&$v] = $list`) counts
  as a reference to the array: what is written through it is no longer missed
  by the rules that judge a variable by its assigned value.
- ArrayChunkInvalidSize, FilteredListJsonShape,
  GdJpegQualityOutsideSupportedRange, GdPngCompressionOutsideSupportedRange,
  IntdivZeroDivisor, IntlTwelveHourFieldUsedForTwentyFourHourTime,
  InverseTrigInvalidRealDomain, JsonEncodeNonFiniteNumber,
  JsonForceObjectChangesNestedLists, JsonInvalidDepth, SqliteBindingIndexZero,
  SysvMessageExceedsReceiveCapacity and SysvMessageSerializationMismatch
  report a variable whose value is known at the call again: a write after the
  call, or to another function's variable of the same name, silenced them.
- OptionalRegexCaptureReadWithoutNullFlag no longer judges a pattern with a
  quantifier such as `{,2}`, which PCRE releases read differently.
- HostCookiePrefixContractViolation also checks cookies whose expiry is
  computed, such as `time() + 3600`. It, CookieDeletionScopeMismatch and
  SameSiteNoneWithoutSecure follow PHP when an options array spells one
  option several ways: the last one counts.
- A crash while the cache of data-flow summaries is written no longer ends
  the run.
- Blanks and empty items in `--rule` and `--exclude` lists are ignored:
  `--rule "X,"` also ran AbstractClassInstantiation, `--exclude "a, b"` did
  not skip `b`, and `custos explain ""` described a rule. An `exclude` entry
  may be written `./name`.
- `--config` fails (exit 2) when it names neither a directory nor a
  `custos.json`, and a baseline fails when its `version` is not 1. Both were
  accepted and ignored. A baseline without findings holds `[]`, not `null`.
- `custos fix` and `analyse --generate-baseline` name on stderr the files
  that do not parse, whose findings may be missing. The exit code is the same.
- `custos format --stdin --check --diff` prints the diff, as it does for
  files. It printed the listing.
- `custos format --stdin-path FILE` without `--stdin` or `-` is an error. It
  ignored standard input and formatted the files of the project.
- A custom rule whose ID differs only in case from a built-in rule or another
  custom rule is a configuration error, as IDs ignore case. `--rule` ran only
  one of the two.
- The MCP server no longer rejects a workspace because of a symlink that is
  not a PHP file to analyze, such as `CLAUDE.md`. One that may lead to PHP
  code is listed under `limitations`.
- On Windows, `--format github` writes paths with slashes: GitHub did not
  attach the annotations to their files.
- `custos mcp` starts on Windows when run as an administrator. It refused the
  storage directory it had created.
- The MCP server analyzes and formats a file named in `paths` whatever its
  extension (`bin/console`), as the command line does. It was ignored.
- The summary of the MCP tool `custos_format` counts files with only lines
  too long as `tooLong`, no longer as `changed`.
- An explicit `"comparisonStyle": "regular"` in `custos.json` holds in
  editors whose settings do not set one. They took PHP-CS-Fixer's or Mago's.
- Errors and warnings about editor settings say `editor settings:` instead
  of `config:`, and the MCP server names `custos.json` and the key when it
  does not decode.
- `custos <command> -h` prints its flags on stdout, and a mistyped flag is
  reported once, without them. `rules`, `lsp` and `version` reject arguments
  instead of ignoring them, and `test-rules` a second directory.

## [0.3.7] - 2026-12-19

### Changed

- `analyse`, `fix` and `format` run without path arguments name files
  relative to the current directory, as when paths are given, instead of by
  absolute path, in every output format.
- Rule IDs and PhpStorm names match regardless of case in `--rule`,
  `explain`, the `rules` of `custos.json` and the editor's `custos.fixRule`,
  as they already did in MCP, and an unknown one suggests the IDs that
  contain it.
- Go API: the `pkg/custos/ast` helpers (`Children`, `Inspect` and the
  others) are functions rather than variables a program could reassign, and
  `custos.Described`, `custos.Facts` and `custos.Description`, which no
  function of the package takes or returns, are removed.
- `analyse` run again on unchanged sources takes the data-flow summaries the
  cache holds as they are instead of checking each against the others:
  about half the work of such a run on composer and laravel, and a quarter
  to two fifths less memory.
- A short run, such as `analyse` of one file, does about a fifth less work:
  the builtin PHP symbols are embedded uncompressed.
- A finding whose quick-fix is risky is no longer reported as `(fixable)`,
  since `fix` skips it without `--allow-risky`: the text format says
  `(risky fix)`, and JSON has `fixable: false` and `risky: true`, also when
  the findings come from the cache.

### Fixed

- SARIF output lists `rules` as an empty array, not `null`, when there are
  no findings, as the SARIF 2.1.0 schema requires.
- GitHub output escapes `,` `:` and `%` in the file and title properties,
  and SARIF output percent-encodes artifact URIs (`file://` for absolute
  paths, Windows drive paths included), so a path such as `a,b%c.php`
  points at the right file.
- SARIF output declares `columnKind: unicodeCodePoints`: its columns count
  characters, while SARIF assumes UTF-16 units by default.
- A suppression comment before the first statement of a line now also
  covers the statements after it on that line, so the stray `;` of
  `echo 1;;` can be suppressed, and the editor offers to suppress it.
- Configuration errors say where the bad value is (`config: php:`,
  `--php:`, the key of a JSON value of the wrong type) and what is expected,
  instead of Go type names or an internal `phpver:` prefix.
- `custos format --report` and MCP `custos_format` list changes the same
  way: `format --report json` marks the changes formatting makes `fixable`,
  and MCP items gain `severity`, come in source order, and give skipped
  files the `format.skipped` rule.
- Editor: a quick-fix whose edits overlap is refused, as `custos fix` leaves
  it out, instead of applying only the edits that fit.
- Editor: a `paths` entry that does not exist is shown as an error, not
  only logged, since the workspace is then not indexed.
- `custos rules --json` and MCP `custos_rules` give `enabledByDefault: true`
  for the 12 rules the default `typeCheck: proven` level turns on, as
  `custos rules` and `explain` already did.

## [0.3.6] - 2026-12-17

### Changed

- UnsafeIssetOverArray's quick-fix no longer wraps the null comparison in
  parentheses under `&`, `|` or `^`, which bind more loosely than `!==`.
- `custos fix`, the editor's fix-all, `custos.fixFile` and `custos.fixRule`
  commands, and MCP iterative `custos_prepare_fixes` no longer fix findings
  the baseline hides. `fix` takes `--baseline FILE` like `analyse`.
- The messages of 38 more rules now say what to do first, then why, for
  example NullPointerException's "Check for null before dereferencing: this
  value may be null." Baselines that record the old messages need updating.

### Fixed

- MCP: a checkpoint is no longer `complete` where `custos analyse` reports
  the analysis incomplete (dynamic code, unresolved dispatch and the other
  reasons of the JSON report); `incomplete` lists the places and
  `incompleteTotal` counts them.
- Editor: a quick-fix whose result would parse worse than the buffer is no
  longer offered, as `fix` and MCP already refused it.
- MCP: `custos_rules` gives `hasFix` as `custos rules --json` does, from
  the quick-fixes custos offers: six rules claimed one they do not have.
- Editor: a baseline that cannot be read is shown as a warning, not only
  logged, since every finding then shows.
- `custos explain --help` prints its usage and exits 0 instead of looking
  up a rule named `--help`. `custos fix -h` says what `--complexity` and
  `--parse-once` do for `fix`.
- MCP: `custos_workspace` settings include `typeCheck`, the `flow`
  settings and the format preset (the one `auto` picks, and what picked it),
  which change what is reported.
- A `severity` set for a rule in `custos.json` now applies to all of its
  findings. Rules that report some problems at another severity than their
  default, such as TypeUnsafeComparison, AlterInForeach or
  NotOptimalIfConditions, kept that severity before.

## [0.3.5] - 2026-12-17

### Added

- Editor: the `allowRisky` setting lets fix-all and the `custos.fixFile` and
  `custos.fixRule` commands apply risky quick-fixes, like
  `custos fix --allow-risky`.
- MCP: each finding lists its risky fixes in `riskyFixes`, and
  `custos_prepare_fixes` takes `allowRisky` for iterative fixing.

### Changed

- Editor: a risky quick-fix ends in *(risky)* and is no longer the preferred
  one; the first safe quick-fix is.
- Go API: `custos.Run` calls with different rules may now run at once; the
  rules were shared by every call of the process before. Runs that
  profile take turns, and a `--memprofile` run no longer leaves allocation
  sampling on for later runs.
- Messages of IncorrectRandomRange, SuspiciousBinaryOperation,
  SuspiciousAssignments, ClassMockingCorrectness, PotentialMalware,
  SuspiciousReturn and UnsupportedStringOffsetOperations now say what to do,
  for example "Swap the bounds: the minimum is greater than the maximum."
  Baselines that record the old messages need updating.
- UnescapedHtmlOutput, UnnecessaryCasting, OneTimeUseVariables and
  ReturnTypeCanBeDeclared no longer slow down quadratically on long
  templates, functions and traits: generated 4,000-statement files took
  8.7 s, 12.8 s, 7.3 s and 3.0 s respectively, now 1.9 s, 0.1 s, 0.04 s and
  0.23 s.
- PotentialMalware checks a scope for dynamic calls once, not once per
  `get_defined_functions()` call.
- `custos test-rules -h` names the default of `--config`, the current
  directory.
- `custos format` no longer slows down quadratically on large files it
  changes in two passes: a generated 680 KB file took 1.2 s, now 0.33 s.
  Every file also allocates less.
- `custos format` builds each file's output once when wrapping long lines
  changes nothing, not twice: about 8% less CPU on laravel and 5% on
  composer.

## [0.3.4] - 2026-12-16

### Added

- MCP: `custos_analyze` accepts `complexity: true`, which works like
  `custos analyse --complexity`: only the Complexity rules, plus a time and
  space estimate for each callable.
- LSP: hover shows the type inferred for the expression under the cursor,
  go to definition finds the declaration of a class, function, constant,
  method or class constant, and workspace symbols searches the project's
  and its dependencies' declarations.
- A rule option in `custos.json` or the editor settings that the rule
  does not have now produces a warning instead of being ignored silently.

### Changed

- Go API (breaking): `custos.Context` is now a type of its own, with only
  the methods documented for rules written in Go; the engine's internals
  (`Flow`, `Index`, `Types`, `Names`, `ScanFacts`…) are gone. Resolve a
  class name with `ctx.ClassName`; `ctx.TypeOf` returns a `custos.Type`.
  `FileRule` and `SemanticRule` are removed: write a whole-file rule with
  `custos.NewFileRule`. Go rules now read the project's declarations.

### Fixed

- MCP: `custos_type` on the target of an assignment reports the type it
  holds once written (the assigned value, or a typed property's declared
  type) instead of the type it held before, often nothing.
- The rule reference now lists the exceptions of 25 Complexity rules
  (`GrowingStringRescan`, the `Quadratic…` family and others), whose pages
  left that section out. The exceptions of 118 Complexity rules are now
  listed one case per item, as other rules list theirs.

## [0.3.3] - 2026-12-12

### Added

- Format settings that write a list one item per line once it holds more
  items than a limit, whatever its width: `max_array_items_on_line`,
  `max_arguments_on_line`, `max_parameters_on_line` and
  `max_match_arms_on_line`, plus `promoted_parameter_line` for constructors
  that promote a property. All are off in every preset.
  `max_arguments_scope` chooses the argument lists `max_arguments_on_line`
  splits: attributes, calls, constructs (`isset`, `unset`, `clone`), `new`.
- The `auto` format preset imports the `multiline_promoted_properties` rule
  of `pint.json` and PHP-CS-Fixer configurations as
  `promoted_parameter_line`.

### Fixed

- Wrapping a `match` no longer puts the conditions of one arm, such as
  `1, 2 => …`, on separate lines.
- `join_fitting_lists` keeps the space before the `}` of a `match` it joins
  on one line.

## [0.3.2] - 2026-12-12

### Changed

- Every rule page with a quick-fix now shows its result in an "After fix"
  tab next to the example; most complexity rules, and some in other groups,
  lacked it.
  The NotOptimalRegularExpressions page now opens with its plain-string
  replacements, the only part of the rule with a quick-fix, and the
  PhpUnitDeprecations example targets PHPUnit 9.1 to show the renamed
  assertions.
- Complexity quick-fixes now write short, Symfony-formatted code, indented
  like the surrounding code, with one fallback to the original code instead
  of one per check; on each rule's documented example the result is at most
  twice as long as the code it replaces.
  QuadraticModeSelection, RepeatedDeduplicationScan and
  SortUsedForDuplicateCheck use simpler fast paths.

### Removed

- The quick-fix of 74 complexity rules, whose safe rewrite needed several
  times the code it replaced. They report exactly as before, and their pages
  describe the faster approach to write by hand:
  `NestedEqualPairCount`, `NestedLoopJoin`, `QuadraticDuplicateSearch`,
  `QuadraticEqualPairCount`, `QuadraticHistogramRectangle`,
  `QuadraticIncreasingSubsequence`, `QuadraticInversionCount`,
  `QuadraticLongestTargetSumSubarray`, `QuadraticLongestZeroSumSubarray`,
  `QuadraticMaximumSubarray`, `QuadraticNextGreaterElement`,
  `QuadraticStockProfit`, `QuadraticSubarrayMaximumSum`,
  `QuadraticSubarrayMinimumSum`, `QuadraticSubarrayRangeSum`,
  `QuadraticSubarraySumCount`, `QuadraticSubarrayXorCount`,
  `QuadraticTrappedRainWater`, `QuadraticTwoSumSearch`,
  `RepeatedArrayRotation`, `RepeatedArraySearch`, `RepeatedByteCount`,
  `RepeatedByteSearch`, `RepeatedCountingScan`, `RepeatedFirstMatchScan`,
  `RepeatedGroupedDistinctCount`, `RepeatedGroupedExtremum`,
  `RepeatedGroupedSum`, `RepeatedGroupingScan`,
  `RepeatedIntervalContainmentCount`, `RepeatedIntervalCount`,
  `RepeatedIntervalExistenceScan`, `RepeatedIntervalOverlapCount`,
  `RepeatedIntervalSum`, `RepeatedMembershipFilter`, `RepeatedMembershipScan`,
  `RepeatedNearestValueScan`, `RepeatedPrefixSetCount`,
  `RepeatedPrefixSetScan`, `RepeatedRangeBitwiseAnd`,
  `RepeatedRangeBitwiseOr`, `RepeatedRangeBitwiseXor`,
  `RepeatedRangeBoundedCount`, `RepeatedRangeDistinctCount`,
  `RepeatedRangeExtremum`, `RepeatedRangeKthSelection`, `RepeatedRangeMedian`,
  `RepeatedRangePredecessorScan`, `RepeatedRangeProduct`, `RepeatedRangeRank`,
  `RepeatedRangeSuccessorScan`, `RepeatedRangeSum`,
  `RepeatedRangeValueFrequency`, `RepeatedRankScan`, `RepeatedRectangleSum`,
  `RepeatedSetContainmentScan`, `RepeatedSubstringAnagramQueries`,
  `RepeatedSubstringByteFrequency`, `RepeatedSubstringPalindrome`,
  `RepeatedSubstringSetScan`, `RepeatedSuffixSetCount`,
  `RepeatedSuffixSetScan`, `RepeatedValueFrequencyScan`,
  `RepeatedWindowBitwiseXor`, `RepeatedWindowDistinctCount`,
  `RepeatedWindowExtremum`, `RepeatedWindowMedian`, `RepeatedWindowProduct`,
  `RepeatedWindowSum`, `ShrinkingCommonPrefixScan`, `SortUsedForMedian`,
  `SortUsedForMultisetComparison`, `SortUsedForOrderCheck`, `SortUsedForTopK`.

## [0.3.1] - 2026-12-11

### Changed

- A rule page's "After fix" tab keeps the fix example's code as written and
  only lays it out in the Symfony style. It used to restyle that code too, so
  17 pages showed changes such as `!=` for `<>`, `elseif` for `else if`, `[]`
  for `array()`, an added `public`, or a dropped import slash.
- Rule page examples now match what the rule reports and what its quick-fix
  writes. Several pages marked findings the rule does not report, missed some
  it does, or showed a different fix result. A page whose example needs a PHP
  version, an option, a comparison style, a file name or a complete project
  now says so.
- Every rule page now shows an example with the reported lines highlighted:
  the Probable bugs and Security pages that had none gained one, and the
  SecurityAdvisories page shows its `composer.json` example.
- Every Complexity rule page now shows an example with the reported lines
  highlighted and the message. The examples follow the Symfony coding standard.
- The rules menu of the documentation lists each group's rules directly,
  without sub-groups by initial letter.
- In the editor, changing a setting the flow summaries do not read, such as
  a rule's severity or a format option, no longer restarts their background
  build or throws away the summaries already built: edits after it update
  them instead of building them all again. Changing the flow options, the
  PHP version, short open tags, the analyzed paths or exclusions still
  rebuilds them.
- In the editor, a configuration enabling a flow rule that arrives just as the
  project index is built no longer builds the flow summaries twice: the
  build the index was about to begin reads the new configuration.

### Fixed

- GeneratorRewindAfterAdvance no longer crashes on `rewind()` called on the
  result of a function declared outside the file, as in
  `tap($response->getBody())->rewind()`; it skipped the whole file before.
- Rules that skip code control never reaches, or code a constant condition
  keeps from running, no longer climb a long expression once per node of
  it: a condition of 4,000 comparisons takes about a quarter less CPU
  again, and one of 2,000 assignments a third less.
- The analysis finds the function around a variable from an index of the
  file once the expression around it is deep, instead of climbing it for
  each variable: on top of the change below, a condition of 4,000
  comparisons takes about a quarter less CPU.
- A chain of `&&`, `||`, `and` or `or` now costs time in proportion to its
  length instead of its square, unless each operand assigns another variable:
  a condition of 4,000 comparisons, such as `$x === 'a0' || $x === 'a1' || …`,
  is analyzed in 1.6–2 s instead of 6.5–8.4 s, and one of 2,000 variables in
  0.1 s instead of 0.7 s.
- The branch of an `if`, `while` or ternary where every operand of its
  `&&`/`||` condition ran reads what those operands assigned: in
  `if ($c && ($x = 'ls')) { system($x); }`, `system()` no longer receives the
  request data `$x` held before the condition, and UntrustedShellCommand no
  longer reports it. This holds too when the condition mixes the two
  spellings or nests a chain in parentheses, wherever it sits, as in
  `$c && ($x = 'ls') and $d` or `$d and $c && ($x = 'ls')`.
- An operand of such a chain reads what the operands before it assigned:
  in `$c || ($x = h()) && $d || probe($x)`, `probe()` no longer receives the
  request data `$x` held before the chain.
- The branch an `||` condition takes when one of its operands held reads
  what that operand assigned, when the operand is an `&&` chain that ran
  to its end, and the same for the branch an `&&` condition takes when
  one of its operands failed, however the chains nest: in
  `if ($c && ($x = 'a') || $d && ($x = 'b')) { system($x); }`,
  UntrustedShellCommand no longer reports `$x`, nor in a nested mix of
  `||` and `&&` identity tests that each path into the branch passed one
  of.
- A condition silenced with `@`, or a comparison of a silenced operand, now
  tests what it silences: in `if (@($x === 'ls')) { system($x); }`,
  `if (@$x === 'ls') { system($x); }` or
  `if ($d && @($c && ($x = 'ls'))) { system($x); }`, UntrustedShellCommand
  no longer reports `$x`. The same holds for an allow-list of silenced
  comparisons, `if (@$x === 'a' || @$x === 'b')`. An ordered comparison of a
  silenced operand bounds the integer, as `@$n < 0` does for `$n`.
- A `preg_match('/[\r\n]/', $h) === 0` test now clears `$h` for headers
  when the call is in parentheses or its subject is silenced, as in
  `if ((preg_match('/[\r\n]/', $h)) === 0) { header($h); }`.
- Type inference reads a comparison of a silenced operand as the comparison
  of the operand: after `if (@$a !== null)` or `if (@count($x) > 0)`, `$a`
  is known not to be null and `$x` not to be null or empty, as without the
  `@`.
- A `match` arm whose conditions are literals now clears request data in
  the variable the match reads, as an identity test does:
  `match ($f) { 'report.txt', 'summary.txt' => $f, default => 'index.txt' }`.
  Security rules such as UntrustedFilesystemPath reported it. Past a
  condition that may have written the variable (anything but a literal,
  `null`, a boolean or a negated number), the arms say nothing.
- The language server no longer restarts the project's flow summaries at
  each typing pause after a configuration change: steady typing kept the
  rebuild from finishing, and flow rules went without the summaries of the
  other files meanwhile.
- The language server shows a configuration error again when the
  workspace's `custos.json` or the editor settings change and still fail the
  same way; it showed each error text once.
- A long `&&`/`||` chain whose operands each assign and test a variable
  of their own takes about a third less CPU: the paths that leave the chain
  early no longer join again the variables an earlier operand assigned and
  no later one changed. A function holding a 2,000-operand chain is
  analyzed in about 0.95 s of CPU instead of 1.3 s.
- A function holding a long chain of one operator, such as a string built
  from about 60 or more concatenated parts, a condition of about 60 or more
  `&&` operands, or a long `??`, `?:` or `**` chain, is now analyzed to its
  end. Rules that follow values, such as the security rules, reported nothing
  in such a function. A query written as dozens of concatenated literal lines
  no longer has the same effect, and a condition of 1,000 operands is now
  analyzed in under a second instead of about 9 seconds. Decoding the quoted
  string literals of such a chain no longer walks the whole chain for each
  one, and rules that look for the values a variable may hold analyze a
  3,900-operand `??` chain in about 4 seconds instead of 40.
- When the analysis gives up part of a function because it ran out of its
  budget or met an expression nested too deeply, it now reports
  `flow-budget` at the expression or call where it stopped (at the
  function when it stopped between statements), and a legacy
  `assert()` of code reports `dynamic-code`. When an unresolved call had
  already given another reason, only that one was listed.
- An allow-list of several values, `if ($f === 'a.txt' || $f === 'b.txt')`
  or `if ($f !== 'a.txt' && $f !== 'b.txt') { return; }`, now clears request
  data, as one test or an `elseif` chain did. Security rules such as
  UntrustedFilesystemPath reported it.
- An allow-list test written value-first, such as `'report.txt' === $file`,
  now clears request data inside the branch as `$file === 'report.txt'`
  does. Security rules such as UntrustedFilesystemPath and
  UntrustedNetworkDestination reported the Yoda form of a correct allow-list.
- A variable compared with a literal (`if ($r === 1) {}`) keeps what was
  known about it after the branch, unless the branch writes it: the call
  that produced it, its exact length, and that it is not null or false.
  Rules that follow a value, such as NonblockingWaitZeroTreatedAsReaped,
  missed findings past such a test.
- QuadraticLongestZeroSumSubarray, RepeatedRangePredecessorScan,
  RepeatedRangeSuccessorScan, RepeatedStringSliceDrain and
  ShrinkingCommonPrefixScan now also report code that writes the comparison in
  Yoda order (`null === $best`, `'' !== $remaining`,
  `0 !== strpos($string, $prefix)`), as Symfony-style code does.
- 34 more rules report an equality comparison written in either operand
  order. Thirteen Probable bugs rules missed the Yoda form Symfony-style code
  uses, such as `false !== curl_exec($ch)`, `false === fwrite($fp, $data)`,
  `0 === $pid` or `-1 !== $result`. Twenty-one Complexity rules missed a
  comparison between two values written the other way round, such as
  `$key === $row['category']` or `$target === $sum`.
- ZipExtractionExceedsConfiguredBudget no longer reports an extraction whose
  per-entry check rejects a failed stat with `false === $s`; it accepted only
  `$s === false`.
- NonblockingWaitZeroTreatedAsReaped also reports `0 <= $r`, `$r > -1` and
  `-1 < $r`, which accept a pending result as `$r >= 0` does.
- WaitStatusUsedAsExitCode also reports an ordering comparison with the exit
  code written first (`3 < $status`), and FilePermissionFailurePassesPolicy a
  mask written before the permissions (`0002 & fileperms($path)`).
- WaitStatusUsedAsExitCode no longer reports `$status >= 1` or `$status < 1`:
  like a comparison with zero, they only tell a clean exit from any other.
- The reasons a repeated-serialization cost stays unknown are listed in one
  fixed order. They varied from run to run, so the same code could produce a
  different complexity estimate text, and an editor update could disagree
  with a full analysis.

## [0.3.0] - 2026-12-07

### Added

- `analyse --complexity` reports modeled callable time and auxiliary space,
  with independent input sizes, bounded project context, and explicit unknown
  costs when a complete estimate cannot be proved.
- Algorithm diagnostics cover repeated membership, deduplication, grouping,
  counting, joins, sorting and selection, plus prefix, window, range, interval,
  matrix, and byte-string queries.
- Canonical sequence and subarray scans, histogram rectangles, trapped
  rainwater, stock profits, and array rotations have dedicated diagnostics.
  Distinct-byte substring analysis describes repeated work within the fixed
  byte alphabet without claiming a quadratic asymptotic improvement.
- Diagnostics identify repeated processing of growing collections and strings,
  including searches, sorting, aggregation, joining, filtering, deduplication,
  transforms, splitting, replacement, set operations, partial projections,
  and retained serialization work.
- Invariant-operation diagnostics cover stable aggregates, keys, collection
  joins and filters, and string transforms, splits, searches, digests, and
  replacement, with mutation and reference uncertainty kept explicit.
- Project-scoped source-region and helper summaries support diagnostics for
  unbounded suffix processing, repeated cursor and Unicode-prefix scans,
  growing-state serialization, potential regex restart backtracking, and
  overlapping generated wildcards.
- `fix --complexity` applies supported safe quick-fixes. Selected patterns also
  offer guarded risky rewrites through `fix --allow-risky`, retaining the
  original algorithm for unsupported inputs. Other findings are diagnostic-only.

### Changed

- Edits that change a file's declarations no longer make the editor rebuild
  every cross-file flow summary: it summarizes again the edited file and the
  files whose summaries asked the project index about what the edit changed
  (a class and its subclasses, a function, a constant), with the dependency
  summaries resting on it and the files reading them. It rebuilds only when
  the edit changes autoloaders, class_alias() calls it cannot read, or what
  decides whether another file's aliases and constants exist, or when a
  document is opened whose inferred return types rest on a namespaced
  function the project declares; an edit reaching more than a third of the
  files is summarized from none, taking the others' earlier summaries. On
  laravel, edits to the most used classes (the Eloquent model and builder,
  the container, collections), which dependency summaries read, no longer
  rebuild every summary either. With every
  Complexity rule enabled, the update after an edit declaring a function
  went from about 5.8 s to 1.3 s (CPU from about 16 s to 2.6 s); body edits
  and command-line runs cost the same.
- Edits that add, remove, rename or change functions, methods, properties or
  parent classes no longer make the editor rebuild the whole complexity view:
  it analyzes again the edited functions, those whose calls the edit resolves
  differently, and their callers. Over 890 recent laravel file changes, 57%
  changed declarations and paid that rebuild; on laravel, the update after
  such an edit went from about 8.3 s to 5.8 s (the rest is the cross-file
  flow update), while an update after a body edit costs about 4% more.
- Saving or closing a document, and a function body changed on disk in a
  file of the project, no longer make the editor rebuild the whole complexity
  view: it updates it as after an edit (on laravel, about 0.65 s instead of
  2 s after a save).
- With complexity rules enabled, the editor updates the project complexity
  view after an edit by analyzing again only the edited functions and their
  callers, when the edit keeps every declaration (facts derived from bodies,
  such as whether a method returns a value, may change; opening a document
  does not force a full build): on a laravel-sized project
  the update after a pause went from about 2 s to about 0.65 s. Complexity
  summaries now merge in one canonical order and are iterated to a fixed
  point instead of a fixed number of passes, so their results no longer
  depend on the order callables are analyzed in or on how deep helper chains
  go; findings on the benchmark projects are unchanged. Regex builders
  returned through more than four wrapper functions now reach their sinks
  too.
- Complexity analysis stops its helper-summary passes once one adds nothing,
  about a tenth faster on large projects with the same results.
- With complexity rules enabled, the editor publishes an edited file's
  diagnostics without waiting for the project complexity view: its scan facts
  come from its own text until the view is rebuilt once editing pauses. On a
  laravel-sized project, diagnostics after an edit went from about 2 s to
  about 50 ms.
- `--complexity` runs about a quarter faster on large projects, and the
  editor builds the complexity scope once less per edit.
- Move the opt-in algorithm analysis rules into a dedicated Complexity category.
  `--complexity` selects that category from rule metadata; rule IDs, defaults,
  severity, and quick-fix availability are unchanged. Their reference pages move
  from `/rules/performance/` to `/rules/complexity/`.

- Format documented PHP examples with the Symfony preset, preserving samples
  whose original form demonstrates a finding and keeping example highlights
  aligned with the formatted code.

- Show canonical PHP-version notes consistently on rule pages, including
  maximum bounds and separate reporting and quick-fix restrictions where
  applicable.

### Fixed

- In the editor, a configuration change that arrives while the cross-file
  summaries are being built now builds them again for the new
  configuration. Before, the build in progress published nothing, so a
  newly enabled flow rule ran without summaries, or with outdated ones,
  until the next edit.
- In the editor, a configuration change that enables a flow rule and
  disables another rule removes the disabled rule's findings at once,
  rather than after the cross-file summaries are built (seconds on a large
  project). The summaries are no longer built twice when the same change
  retries a failed index build, nor started again when an index build
  fails while they are being built.
- The language server starts when the configuration cannot be loaded (an
  invalid `custos.json`): it shows the error and analyzes once the
  configuration is fixed. A failed `initialize` made clients that follow
  the protocol stop the server until the editor restarted.
- In the editor, a file deleted while the project index builds and created
  again as a new configuration restarts the build stays indexed: the
  changes coming during the restart were applied before those held, and
  the deletion replayed last dropped the file.
- The MCP server no longer counts `composer.lock` against a checkpoint's
  64 MiB input budget or keeps its text: only its hash is compared.
- With the `Formatting` rule enabled, the MCP server's checkpoints go
  stale when an `.editorconfig` above an analyzed file is edited, created
  or deleted; they were kept with the old settings.
- In the editor, a `custos.json` or `composer.json` created in the
  workspace folder, below a project root found above it, moves the project
  root there, as `custos analyse` run from the workspace finds it; it took
  a restart. A project root moving builds the project index again for the
  files of the new one, and the old one's is read no more meanwhile.
- In the editor, the PHP version `composer.json` (`require.php`,
  `config.platform.php`) or `.php-version` sets, and the PHPUnit version
  `composer.json` or PHPUnit's configuration (`phpunit.xml`,
  `phpunit.dist.xml`, `phpunit.xml.dist`) names, follow their edits; they were
  read only when the editor started or `custos.json` changed.
- The PHPUnit rules read the PHPUnit version from the schema
  `phpunit.dist.xml` names too (PHPUnit 10 and later read that file),
  after `phpunit.xml` and before `phpunit.xml.dist`.
- In the editor, settings naming no PHP version no longer make the
  fallback version count as configured: `UnavailableFunction` stays silent
  then, as `custos analyse` does.
- The MCP server analyzes projects whose PHP version comes from
  `.php-version`, or whose comparison style comes from `mago.toml` or from
  a PHP-CS-Fixer configuration outside the project paths (the snapshot
  failed with "configuration changed during snapshot capture"), and those
  with a `composer.lock` over 8 MiB; an edit to `.php-version`,
  `pint.json`, `mago.toml` or a PHP-CS-Fixer configuration makes its
  checkpoints stale.
- In the editor, enabling in `custos.json` or the editor settings a rule
  that reads the project index, when no rule read it before, builds the
  index (it was built only when the editor started); enabling a rule that
  reads flow summaries builds them (before the files are analyzed again,
  when the index is built already).
  Disabling the last rule reading the index stops a build running;
  enabling one again no longer reads the index kept meanwhile, which may
  miss dependency changes, until it is built again.
- In the editor, with no flow or complexity rule on, an edit changing
  declarations analyzes the edited file once, not twice (on laravel's
  largest files, 20 to 400 ms of an analysis slot saved per edit).
- In the editor, a `custos.json` created or deleted below the project root
  (or a `composer.json` with neither file above it) moves the project
  paths of the files below it, which rules matching paths read (custom
  rule path filters included), and open documents are analyzed again,
  also when the editor reports the folder in another letter case (as
  macOS disks allow).
- In the editor, format settings follow an `.editorconfig` (or another
  formatter's configuration) changed, and a folder deleted above open
  documents, when the editor reports it, or the file's name, in another
  letter case than the documents (as macOS disks allow). On a disk that
  tells cases apart, folders or files differing only in case may then
  reconfigure once more than needed.
- In the editor, a `custos.json` or custom rule file changed reloads the
  configuration, a baseline changed is read again, and a `composer.json`
  or `installed.json` changed (or the `vendor` folder deleted, or moved
  into place, as one event) rebuilds the project's dependencies, also
  when the editor reports it in another letter case (as macOS disks
  allow). A project
  path created in another case retries an index build that failed
  without it. On a disk that tells cases apart, a file or folder
  differing only in case may then reload the configuration, rebuild the
  whole index, or retry a failed build, once more than needed.
- In the editor, a file change arriving while the project index builds
  starts another build once it ends only for a `composer.json` or
  `installed.json` changed back meanwhile, and one batch changing both the configuration and
  Composer's metadata starts one build, not two. A folder reported
  changed above `installed.json` rebuilds only when that file's content
  changed.
- In the editor, the format settings follow `.editorconfig` files more
  closely. Deleting a folder above open documents updates their settings
  only when it, or a folder in it, held an `.editorconfig`. A document
  opened below one changed (or below a folder deleted or created again)
  while nothing open read it takes the new settings, once an index build
  running ends. With `format.editorconfig` off, changing one no longer
  reconfigures and analyzes again.
- In the editor, when a file starts or stops declaring a namespaced
  function, or changes the type aliases its classes declare or import
  (`@phpstan-type`, `@phpstan-import-type` and their psalm forms), the
  files whose inferred return types or imported aliases rest on them, even
  through other classes' imports, are indexed again, from their open
  buffer if any: before, they kept what they had read until the next full
  index build.
- In the editor, a file open under two URIs (`localhost` in one, or
  another spelling of the same path) is indexed, by every install (an
  edit, a pause, an index rebuild, a full flow build, a file read again or
  a close of another view), from the view edited last, or opened first,
  among those still open, else from the one open longest. A view opened
  again with no close keeps its place, and another text is an edit of it.
  Before, which one an install took could change from one to the next, or
  drop the edits of the other. Closing one of the two URIs of a file other
  than `.php` keeps the other's buffer indexed, rules reading summaries
  on. The complexity view, which was never published while a file was open
  twice, reads that buffer too.
- In the editor, closing a document whose file is not named `.php` no
  longer keeps the whole saved text in memory until the next index
  build: only the names its declarations hold are kept.
- In the editor, with semantic rules but no flow or complexity rule, an
  open document's edits now reach the project index at each analysis, and
  the other open documents are analyzed again, in the background after it,
  when its declarations change: before, they kept reading those it had
  when the index was built.
- Changing the PHP version or `shortOpenTag` while the editor runs builds
  the project index and the flow summaries again; before, they kept the
  files as read the old way (code after `<?` stayed unseen).
- Closing an edited document whose edits the views held (a template, or
  any file when no project index is built) no longer blocks the editor's
  requests while the flow summaries and the complexity view are built
  again and the documents analyzed (seconds on a large project): it
  happens in the background, once with the file events queued.
- The editor no longer stays stuck "indexing" after a Composer change when
  flow summaries were published during the rebuild: file events kept
  piling up and were never applied until the settings changed.
- A failed or finished project index build replaying the file changes held
  back during it analyzes the open documents once, and still analyzes them
  when replaying a change fails.
- A folder deleted, created or renamed while the editor runs takes the
  files under it out of the project index or into it, as a build would read
  them: the editor now asks the client to report folders as they come and
  go. A folder deleted and created again holds what is on disk. A folder
  created or deleted holding the configuration's files, or created holding
  an `.editorconfig`, counts as a change of them. An `.editorconfig` counts
  only where an analyzed file reads it:
  in a folder holding a project path or an open document, or one the
  analysis enters (not a `vendor`, `node_modules`, hidden or excluded
  folder); the other formatters' files count at the configuration root,
  where they are read.
- Changing `paths` or `exclude` in `custos.json` builds the project index
  again, also after a build that failed; creating a missing project path
  builds it again too.
- File events no longer index what the index build leaves out (an excluded
  or hidden folder, a vendor package's tests, a file outside the project
  paths, a project path or vendor directory that is a symbolic link), a
  closed excluded file leaves the index as a fresh build would, and a file
  a project path names directly is watched and indexed again when it
  changes on disk, including one listed while the editor runs.
- Closing an edited document whose file is not named `.php` (a `.phtml` or
  `.inc` file, an unsaved buffer) no longer leaves its unsaved declarations
  in the project index: the editor puts the saved file's declarations back
  when the index build reads that file (none when it was never saved, or
  when the build never reads it, as for a template). When the closed text differed from the
  saved file, or the flow summaries or the complexity view last read
  something other than the saved text (an edit not saved, or an update still
  pending), it also rebuilds them and analyzes the open documents again,
  unless the build never reads the file and it declares nothing (a plain
  template).
- A burst of file events (a checkout, a code generator) costs the editor
  one flow build and one analysis of the open documents instead of one per
  event, and closing a document no longer waits for file events in
  progress.
- The editor applies file events in the order they arrive, and replays
  those held back during a project index build before any later one: a
  file deleted then created again no longer drops out of the index when the
  events were handled out of order.
- When the project index's build fails, the editor replays the changes
  held back during the build (a closed document, a file changed on disk)
  and analyzes the open documents again, as a finished build does; they
  were dropped before.
- When the project index's build failed, closing a document whose file is
  not named `.php` rebuilds the complexity view without the closed buffer
  when the view read anything but the saved file.
- With no rule reading flow summaries or the complexity view, closing a
  document whose declarations the index holds differently from its saved
  file (an unsaved buffer, or a file changed on disk while open) puts the
  saved declarations back and analyzes the open documents again.
- The editor refreshes complexity findings when a PHP file changes on disk
  while the project index is unavailable, for example after its build failed.
- When several files were edited before a pause, the editor rebuilt the
  project complexity view once per file; it now rebuilds it once.
- MCP checkpoints bound complexity analysis like `analyse --complexity`: past
  the project budget, or with a malformed file in scope, the affected rules
  report an incomplete analysis instead of silently missing findings, and
  indexing vendor declarations no longer drops an analyzed file from it.
- The membership loop quick-fix is not offered when the searched array may be
  undefined before the loop, where the rewrite would warn twice.
- Quick-fixes are never applied, in `fix`, the editor or MCP, when they would
  change the text a file prints, such as inserting code after a `?>` that ends
  a statement.
- Grouped membership quick-fixes respect disabled rules, source suppressions,
  and baselines; undefined callback captures no longer cause eager reads.
- Loop caching and region rewrites reject reference-returning scopes and
  key writes whose evaluation order or loop-carried mutation invalidates
  the existing-key proof. Reference-taking consumers remain excluded from
  lazy-cache rewrites.
- Region and cache fixes preserve explicit line-number constants by withholding
  line-changing rewrites in files using them. Callback indexing rejects
  scope-mutating needles and retains the original callback stack depth.

## [0.2.7] - 2026-11-24

### Fixed

- A `foreach` key is `int|string` only when the subject is an array. A
  subject that may be an iterator (untyped, `Traversable`, `iterable`, or a
  generator yielding untyped keys) leaves the key's type unknown, and
  `$map ?? []` over a `WeakMap` joins the map's object keys to the array's,
  so `MemberAccessOnNonObject` and the other proven-level type rules no
  longer report a method call on such a key
  ([#53](https://github.com/janalis/custos/issues/53)).
- A template bound to objects (`@template T of object`) no longer takes a
  scalar or an array from an argument:
  `new \ReflectionClass($key)->newInstanceWithoutConstructor()` with an
  `int|string` key is an `object`, not an `int`
  ([#54](https://github.com/janalis/custos/issues/54)).

## [0.2.6] - 2026-11-24

### Added

- A Claude Code plugin: the repository is a plugin marketplace, and its
  `custos` plugin, developed in
  [janalis/custos-claude-plugin](https://github.com/janalis/custos-claude-plugin),
  runs `custos mcp` for the agent, reports custos findings
  for each PHP file Claude edits, and runs `custos lsp` when no other plugin
  handles PHP files (`claude plugin marketplace add janalis/custos`, then
  `claude plugin install custos@custos`). It runs custos from `PATH`, or
  with `CUSTOS_PROJECT_LAUNCHER=1` the project's Composer launcher. With
  `CUSTOS_CROSS_FILE=1`, it also reports the findings that appeared in other
  files of the project since the previous edit.
- PHP 8.6 is a supported target (`"php": "8.6"`, `--php 8.6`, a
  `.php-version` file or a Composer constraint). Partial function
  application parses and formats (`f(?, 2)`, `f(name: ?)`, `f(1, ...)`):
  such a call only builds a closure, so no rule takes it for a call of its
  function, a pipe through it (`$s |> str_pad(?, 4)`) gets the function's
  result type, and the version a file requires accounts for it, as it does
  for readonly properties with a default value and for writes through an
  object held by a constant (`O->p = 1`).
- `ArgumentCountMismatch` checks a partial application as PHP does when it
  builds the closure: each `?` counts as an argument, a trailing `...`
  leaves the rest to the call, and extra arguments are reported for
  functions of the project too.
- `OverrideAttributeWithoutTarget` checks `#[\Override]` on class constants
  and enum cases from PHP 8.6, and `AttributeTargetMismatch` reports
  `#[\Override]` where the target version does not accept it: on a
  property before 8.5, on a constant before 8.6, on a class or function.
- `ReadonlyPropertyReassignment` reports, from PHP 8.6, a write to a
  readonly property whose default value already initialized it, when the
  property is private or its class final.
- `DeprecatedFeature`, a new rule, reports what PHP deprecates at the
  project's target version: PHP's own functions, methods and constants
  deprecated from PHP 8.0 on (`strftime()`, `utf8_encode()`,
  `ReflectionProperty::setAccessible()`, `FILTER_SANITIZE_STRING`,
  `E_STRICT`, `spl_object_hash()`, the `mb_ereg` family, ...), and the
  language deprecations of PHP 8.6: `define()`'s third argument, a class
  name given to `is_a()` without `allow_string`, an object walked as an
  array, a `return` in `finally`, a value returned from a constructor, a
  nullable `__debugInfo()` return type, and declarations named `let`, `is`,
  `readonly` or `_`.
- Syntax errors now include what PHP rejects when it compiles a call or an
  enum: a placeholder in `new`, after `?->` or in an attribute's arguments,
  a positional argument or an unpacking after a named one, and the magic
  methods an enum may not declare (`__toString()`, `__construct()`, ...;
  `__debugInfo()` before PHP 8.6). Such a file is still analyzed in full.
- `AttributeTargetMismatch` checks PHP's own attributes at the target
  version: `Attribute`, `AllowDynamicProperties`, `ReturnTypeWillChange`,
  `SensitiveParameter`, `Deprecated` (on a trait but no other class-like),
  `NoDiscard` and `Override`, unless `DelayedTargetValidation` accompanies
  them.
- Autoloaders registered as a partial application (`load(?, $dir)`) are
  resolved like `load(...)`, and a partial application's closure returns
  its function's result type (`$len = strlen(?); $len('x')` is an int).
- Go API: `ast.ArgPlaceholder` (`?`, `name: ?`) and `ArgList.Partial()`
  describe partial applications. A rule written in Go receives calls that
  only build a closure (`f(...)`, `f(?, 1)`) only when its `custos.Info`
  sets `PartialCalls`; a pattern written as `\f(...)` also matches
  `f(?, 1)`.

### Fixed

- The PHP declarations custos ships dropped every mention of PHP 8.6:
  what 8.6 adds (`clamp()`, `Time\Duration`, ...) counted as available at
  every version, so `UnavailableFunction` missed it in older projects, and
  a parameter declared differently from 8.6 counted twice, which kept
  `ArgumentCountMismatch` from checking `trim()`, `rtrim()`, `ltrim()`,
  `stream_select()` and a dozen more. `ArgumentCountMismatch` and
  `UnknownNamedArgument` leave `openssl_sign()` and `openssl_verify()`
  alone, whose PHP 8.6 `$salt_length` the declarations lack.
- Parameter lists that PHP's declarations version through an aliased
  marker (much of intl and ldap) listed every version's parameters at once,
  so `ArgumentCountMismatch` could not check about thirty more functions
  and methods (`locale_get_display_language()`, `IntlDateFormatter::format()`,
  ...); they now resolve per version.
- `exit(?)` and `die('x', ...)` build closures: code after them is no
  longer taken as unreachable.
- A variable assigned a first-class callable or a partial application
  (`$g = items(...)`, `$h = fopen($path, 'r', ...)`) holds a closure, not
  the call's result: rules that follow a value back to the call that
  produced it no longer report a failed or reused result there
  (`StreamOpenFailureUnchecked`, `ExhaustedGeneratorReused`,
  `GeneratorReturnBeforeCompletion`, `SortResultUsedAsArray`,
  `TempnamDirectoryFallbackUnchecked`, `ZipEntryStreamUsedAfterArchiveClose`,
  `SodiumSecretboxKeyLengthMismatch`, `SodiumSecretboxNonceReused`,
  `HashContextUsedAfterFinalization`, `WriteToReadOnlyStream` and about
  fifteen more).
- Wrapping a long call that already ended in a trailing comma reported
  two quick-fixes that undid each other (remove the comma, add one after
  the last argument); the comma now stays where it is.
- A partial application that binds a variable to a reference parameter
  (`preg_match('/a/', ?, $m)`) keeps it bound by reference: data-flow
  analysis no longer trusts the variable's earlier value once the closure
  may have run, and a partial call such as `is_string($x, ...)` no longer
  narrows `$x` in a condition.
- `UnknownNamedArgument` checks the name of a named placeholder
  (`f(typo: ?)`).
- `UnserializeExploits`, `TypeUnsafeArraySearch` and the untrusted-input
  rules (shell commands, SQL, filesystem paths, headers, LDAP filters,
  network destinations, redirects) check a partial application as the call
  each use of the closure makes: `unserialize(?)` lets any class be
  created, `in_array(?, $haystack)` searches loosely, and
  `exec($_GET['cmd'], ...)` runs request data every time.
- No rule takes a partial application for a call any more, however it
  finds the call: `if ($zip->open('a.zip', ?))` or `unlink('x', ...)` built
  closures that rules such as `ZipOpenTruthyResult` or
  `UnlinkFailureReportedAsSuccess` reported, one with a quick-fix that changed
  the code's meaning.

## [0.2.5] - 2026-11-22

### Added

- `UnavailableFunction` reports a call to a function PHP only provides from
  a later version than the project targets (`str_contains()` in a PHP 5.6
  project) or removed before it (`each()` in a PHP 8 project), unless the
  project or a package declares it (a polyfill) or a `function_exists()`
  or PHP version check guards the call. Like `UndefinedFunction`, it needs
  every Composer dependency installed, and it stays silent when no target
  version is configured. Only extensions that ship with the latest PHP are
  checked, and sodium or zip functions are left alone when the project
  requires the extension, which PECL builds for older PHP.

### Fixed

- Data-flow analysis follows calls to a trait method imported under an
  alias (`use T { boot as load; }`): what the method returns or taints
  reaches its callers, as for other methods, and a subclass aliasing
  another method of the trait to that name replaces it. Inside a trait, a
  private or final method of a trait is no longer taken as the one that
  runs: the class using the trait may declare its own. Two traits
  aliasing different methods of a shared trait to one name now conflict,
  as in PHP.
- `UndefinedClass` and `UndefinedFunction` no longer report PHPStan's
  classes, nor the libraries it bundles, in a PHPStan extension: a package
  whose autoloader loads classes from a phar now makes its namespace, and
  any name in a file written for it, count as possibly declared, through
  the command line, the language server and MCP alike. The class name
  prefixes such an autoloader tests count too, so Rector's classes in
  `rector.php` are not reported either, whether the callback is a closure,
  or a function or method that the registration names exactly (a method
  through `$this`, `self`, `parent` or its class, by an array, a string
  or a first-class callable such as `$this->load(...)`), declared in any
  file, a method possibly taken from a trait (under an alias too) or a
  parent. `$this` and `static` stand for the class and its subclasses
  (through `class_alias()` too), except that `$this` keeps a private
  method of the class, and `self` and `parent` in a trait for the
  classes using it and their parents.
- `UndefinedClass` and `UndefinedFunction` no longer report names of an
  optional extension used in an instance method when the class's
  constructor throws unless `extension_loaded()` finds the extension, or
  when the extension's name starts the name (`extension_loaded('opendkim')`
  for `OpenDKIMSign`).
- Quick-fixes and the formatter never make a file need a newer PHP version
  than the project targets (unless the file already needs that version):
  `custos fix` leaves out such a fix and still applies the others, the
  language server no longer offers it, MCP refuses to prepare it, and
  `custos format` keeps the file as written.
- `custos format` no longer turns the invalid `array($a, $b) = $x` into a
  `[$a, $b] = $x` destructuring (PHP 7.1).
- A `composer.json` PHP constraint without a minor version (`5.*`, `>=5`,
  `^7 || ^8`) now sets the target to that major's lowest version (5.3, 7.0)
  instead of falling back to 8.4.
- `TypesCastingCanBeUsed` no longer suggests `(string)$x` for
  `strval($x)[0]` and similar below PHP 7.0, where the parenthesized cast
  cannot be dereferenced.
- `VariableFunctionsUsage` no longer rewrites `call_user_func($cb, …)` to
  `$cb(…)` below PHP 7.0 when `$cb` may hold a `'Class::method'` string,
  which `$cb()` cannot call before 7.0.

## [0.2.4] - 2026-11-21

### Added

- `custos format` lays out PHP code: indentation, spaces, line breaks,
  braces, blank lines and token spellings such as array syntax, keyword
  case and trailing commas. It keeps the line breaks you wrote and splits
  lists wider than the line length one item per line. Presets follow PER
  Coding Style (the default), PSR-1, PSR-12, Symfony, Laravel and Drupal;
  every setting can be changed in the new `format` section of
  `custos.json` or with `--set`, `.editorconfig` files apply, and with the
  `auto` preset the style of a `pint.json`, PHP-CS-Fixer or Mago
  configuration is taken over. Risky settings (Yoda comparisons, single
  quotes, unused imports, strict types...) are opt-in. `--check` and
  `--dry-run` list the changes in any report format and exit 1, `--diff`
  prints them, `--stdin` formats standard input, `--show-config` shows each
  setting and its source; ignore comments (`@custos-format-ignore`,
  `@formatter:off`, Mago's) keep code as written, and files already
  formatted are remembered in the cache. See the new Formatting and Format
  settings pages.
- The language server formats documents and ranges with the project's
  format configuration (`textDocument/formatting`,
  `textDocument/rangeFormatting`).
- MCP: `custos_format` checks, previews or applies the formatter.
- `Formatting` rule (off by default): reports each change `custos format`
  would make, with a quick-fix for the change and one for the whole file, so
  formatting shows in `analyse`, the editor and the baseline.
- The competitor benchmark compares formatters: `custos format`, Laravel
  Pint, Mago's formatter and PHP-CS-Fixer's layout rules, in check mode.

## [0.2.3] - 2026-11-20

### Changed

- Type checking is on by default at the `proven` level: a project that sets
  no `typeCheck` now gets the rules that report mistakes the code proves
  (`InvalidArgumentType`, `UndefinedMethod`...). Set `"typeCheck": "off"` to
  keep the previous behavior.

## [0.2.2] - 2026-11-20

### Added

- Custom rules: `customRules` in `custos.json` (and `customRuleFiles`)
  declare a project's own rules as PHP code patterns with metavariables,
  matched on resolved names, optionally constrained by inferred type,
  regular expression or excluded patterns, with an optional quick-fix
  template. They run in `analyse`, `fix`, the language server and the MCP
  server, and appear in `custos rules`, `custos explain` and SARIF output.
- Custom rule patterns can span several statements, use statement
  metavariables (`$S;` for one statement, `$_;` for any run of them) and
  require or exclude enclosing code (`inside`, `notInside`).
- A custom rule metavariable can stand for a function, class or method name
  (`$F(...)`, `new $C()`, `$C::create()`, `$X->$M()`); `where` tests the
  name as it resolves, and a name repeated in two spellings still matches.
- `custos test-rules` runs rules over marked-up fixtures in `custos-tests/`
  (`customRuleTests`) and compares their findings and quick-fixes.
- The language server applies edits to `custos.json` and to custom rule
  files without a restart, when the editor watches files for it.
- Go API for rules written in Go: `github.com/janalis/custos/pkg/custos`
  builds a custos binary with extra rules (`custos.Main`, `custos.NewRule`,
  `custos.Pattern`), and `pkg/custos/ast` exposes the syntax tree. It is
  unstable until 1.0.

### Changed

- The Go module path is now `github.com/janalis/custos`.

## [0.2.1] - 2026-11-19

### Added

- `DocumentedMemberAccessOnNonObject`, `DocumentedForeachOverNonIterable`
  and `DocumentedOperandType` report member access on a non-object, a loop
  over a non-iterable value and arithmetic on arrays or plain objects when
  PHPDoc shows the mistake but native declarations alone do not. They are
  off by default and part of the `typeCheck: documented` level.

### Fixed

- PossiblyNullAccess no longer reports a fetch in parentheses that PHP
  reads quietly, such as `($order->customer) ?? null` or
  `isset(($order->customer)->name)`.

## [0.2.0] - 2026-11-19

### Added

- `@psalm-template-contravariant` and `@phpstan-template-contravariant`
  declare templates like the other template tags, and each template keeps
  the variance its tag declares.
- Doc types keep the value of integer literals (`0|1`, `0x1F`, `1_000`) and
  understand `int-mask<…>`, `int-mask-of<…>` and `enum-string<T>`;
  `new<T>` and `template-type<…>` no longer read as a class of that name.
- Callable doc types keep which parameters are optional, by reference or
  variadic (`callable(int, string=, float ...$rest): void`).
- Object shapes (`object{a: int, b?: string}`) keep their properties instead
  of reading as a plain `object`.
- `@phpstan-method`, `@psalm-method` and the prefixed `@property`,
  `@property-read` and `@property-write` tags declare magic members, and win
  over the unprefixed tag of the same name.
- PhpStorm attributes document types: `#[ArrayShape]`, `#[ObjectShape]`,
  `#[NoReturn]` and `#[ExpectedValues]`, with literals, class constants,
  `valuesFromClass` and `flagsFromClass`.
- A doc type naming class constants (`@param Mode::FAST|Mode::SLOW $m`) rejects
  an exact value that none of them holds.
- Builtin parameters whose type depends on the PHP version are checked
  against the type of the configured version.
- The `Documented*` type rules compare generic arguments by the variance of
  each template, through `@extends` and `@implements` too: `Box<string>` is
  reported where `Box<int>` is documented.
- The `Documented*` type rules compare array and object shapes: a missing
  required key, a key the sealed shape does not list, or a value of another
  type is reported.
- The `Documented*` type rules compare the key types of non-empty arrays.
- The `Documented*` type rules compare callable signatures: return type,
  parameter types and the number of required parameters.
- The `typeCheck` setting of `custos.json` (`off`, `proven`, `documented`)
  enables the type-checking rules as a group; a rule's own `enabled` wins.
- New rules, off by default and part of `typeCheck: proven`:
  `MemberAccessOnNonObject`, `ForeachOverNonIterable` and `InvalidOperandType`.
- `ArgumentCountMismatch` has a `strictUserArgs` option that also reports
  extra arguments to project functions that cannot read them.
- `@mixin` types the members of the named class on the class that declares
  it, and `@phpstan-self-out` and `@psalm-this-out` change the type of the
  local variable or property a method is called on.
- A [type checking guide](https://janalis.github.io/custos/guide/type-checking)
  lists the levels, the rules and the declaration formats custos reads.

### Fixed

- A class constant in a positional shape entry (`array{self::A, int}`) no
  longer reads as a key named `self`.

## [0.1.16] - 2026-11-18

### Added

- `analyse` keeps each checked file's findings in the cache and reports them
  again, without checking the file, while nothing they depend on changed;
  the cache also keeps the checked files' declarations, trusted while a
  file's content is the same. On laravel/framework (Linux, 4 cores), a run
  with nothing changed took 1.5 s of CPU and 0.7 s against 6.5 s and 2.0 s
  with 0.1.15's cache (composer: 0.4 s against 2.7 s of CPU), and an edit
  inside a function body that keeps what it does for its callers has only
  that file checked again. Findings are the same; `--no-cache` turns it off
  with the rest of the cache.
- `--cpuprofile` labels the samples taken while a rule runs with the rule's
  ID, so `go tool pprof -tags` shows the time each rule takes.

### Changed

- Sixteen rules that trust a local variable's resolved value
  (ArrayFillNegativeCount, ArrayRandInvalidCount,
  CollatorSortDiscardsRequiredKeys, CompressionDecoderFormatMismatch,
  CompressionLevelOutsideSupportedRange, ExplodeEmptySeparator,
  GdImageDimensionsNotPositive, GmpAutomaticBaseChangesDecimalInput,
  GmpDivisionByKnownZero, IntlCalendarSecondsPassedAsMilliseconds,
  ZipEntryIndexPastEnd and the five request-data rules UntrustedHeaderValue,
  UntrustedNetworkDestination, UntrustedShellCommand,
  UntrustedSqlConstruction and UnvalidatedRedirectTarget) now share one
  definition of the bindings that can change it behind its assignments, the
  union of what each checked before: `++`/`--` on it or an element, `catch`,
  `foreach`, `global` and `static` bindings, references (assignments,
  `foreach`, array items, captures, by-reference arguments), writes through
  variable variables, `extract()`, one-argument `parse_str()`,
  `include`/`require`, `eval` and `$GLOBALS`, also through the locals
  assigned into it. A rule no longer trusts the value in such scopes where it
  did before; a two-argument `parse_str()` into another variable, a
  namespaced function named `extract()`, or (for ArrayRandInvalidCount) a
  write inside a nested function, no longer withdraws the proof. A local passed
  to a call custos cannot resolve is no longer trusted either, as the callee
  may take it by reference.
- The rule reference and `custos explain` state each rule's PHP range as the
  rule applies it: ArrayColumnMissingField runs from PHP 5.5,
  UnpackedNamedArgumentCollision from PHP 8.1 and SimpleXmlLoadFileUsage up
  to PHP 7.4, and rules that run at every supported version no longer show
  "PHP ≥ 5.3". Rules without options no longer list an empty options
  section. Findings are the same.
- Output, messages and docs use US spelling: the text report ends with
  "file(s) analyzed", and files skipped for size or nesting depth are
  reported as "not analyzed". The `analyse` command keeps its name.
- The language server stops an index or cross-file flow build as soon as a
  later one replaces it (a configuration change, an edit to declarations),
  instead of finishing it and discarding the result.

### Fixed

- A file named on the command line both relatively and absolutely (or once
  more through its directory written another way) is analyzed and fixed
  once, not twice.
- The MCP server follows data through dependency functions again when it
  does not run from the workspace root: it looked for the vendor files
  relative to its own working directory, found none, and missed findings
  such as request data reaching a shell command through a library call.
- `analyse`, `fix` and the language server index the declarations of
  `*.stub.php` and `*.api.php` files found below a scanned path, as the
  documentation and the MCP server do: classes and functions declared only
  there are known to the other files again. These files are still not
  analyzed.
- The MCP server no longer fails every analysis when `custos.json` names a
  baseline that was not generated yet: like `analyse` and the language
  server, it then suppresses nothing, and picks the file up once it exists.
  The language server no longer logs an error in that case.

## [0.1.15] - 2026-11-17

### Changed

- The cross-file flow pass numbers the contracts it reads and records which
  ones each result read as bit sets, instead of sets of names. A cold
  `analyse` or `fix` uses about 1–3% less CPU; findings are the same.
- `--parse-once` also keeps a file's inferred types from one cross-file flow
  summary of the file to the next, within a memory budget, instead of
  inferring them again. Compared with `--parse-once` before, `analyse
  --parse-once` finishes about 3–9% sooner, for up to a fifth more memory at
  peak (composer's sources). Findings are the same, except possibly where
  type inference reaches its recursion limit.

## [0.1.14] - 2026-11-17

### Added

- `analyse` and `fix` take `--memprofile FILE` to write a Go allocation
  profile of the run, next to `--cpuprofile`.

### Changed

- `analyse` and `fix` run the garbage collector less often (`GOGC=200`)
  under a soft memory limit of three quarters of the physical memory, or
  of a lower cgroup memory limit on Linux (the process's group or any
  ancestor). When the memory is unknown, the collector keeps the runtime
  defaults. A `GOGC` in the environment, `off` included, leaves the
  collector alone; a `GOMEMLIMIT` replaces only the soft limit. See [Memory](https://janalis.github.io/custos/guide/cli#memory).
- The cross-file flow pass allocates less: flow values keep the references
  and facts they rarely hold apart and take less than half the space, call
  arguments and contract answers are no longer copied, each pair of
  contracts is compared once per round, and control-flow graphs start at
  their expected size. A cold `analyse` of a large project allocates about
  10% less and finishes about 6% sooner, with a lower memory peak.
- Syntax tree walks and name lookups cost less: a walk checks each child
  once, lower-cased names and dependency summaries are cached in a map read
  without locks, and names are lower-cased only when they need it. A cold
  `analyse` or `fix` of a large project finishes about 5% sooner.
- Method lookups cost less: the methods a class declares itself, which most
  lookups of a run ask for, are now cached too instead of resolved again on
  each use. A cold `analyse` uses about 2% less CPU.

### Fixed

- `--parse-once` no longer reports some incomplete analyses at another place
  than a run without it: looking for a `define()` call with a computed name
  inferred the receiver of every method call of the file, and the analysis of
  a file it had already searched met the inference limits elsewhere.
- The type-check rules no longer see null after a write into one of its
  offsets, which PHP turns into an array, in more places: a destructuring
  target (`[$a['x']] = …`), an increment (`$a['k']++`) and a write into a
  property's offset (`$this->items['k'] = 1`, also by destructuring or an
  increment, or through parentheses: `($a)['k'] = 1`) now drop it as a
  plain write into a local's offset already did. An object implementing
  ArrayAccess keeps its type.
- ImpossibleTypeComparison and RedundantTypeCheck report a comparison of a
  local with null or false that they used to leave to
  DomMissingAttributeCheckedAsNull or XmlParseZeroComparedWithFalse when
  the local held a `getAttribute()` or `xml_parse()` result only earlier or
  later in the function, which neither rule reported, and a null-safe
  `getAttribute()` call on a receiver that is never null. A copy of such a
  result (`$copy = $id; $copy === null`) is reported once, by the owning
  rule, instead of twice.
- A baseline keys each line of a file with lone CR (classic Mac OS) line
  endings by its own text, as for LF and CRLF files. Lines after the first
  lone CR used to key as an empty line, so an entry covered any finding of
  the same rule and message below it. Regenerate the baseline
  (`--generate-baseline`) of a project holding such files, or their
  recorded findings are reported again.
- PossiblyNullAccess, PossiblyNullArgument and the other type-check rules
  no longer report a value after an early exit of more than eight `&&`
  tests that may have ruled out null for it
  (`if ($a === null && $b === null && …) { return; }`): the exit is still
  not followed past eight tests, but such a value is now left unjudged
  where later checks test all the other values, and reported only where
  one of them is tested nowhere on the way.
- The type-check rules follow a write into an offset of false
  (`$x = false; $x[] = 1;`, a write into an `array|false` result, or
  into an `array|false` property: `$this->items[] = 1`, also one only
  PHPDoc types, or declared `mixed`, once a test such as
  `$this->items === false` shows it held false), which PHP turns
  into an array: RedundantTypeCheck, ImpossibleTypeComparison,
  InvalidArgumentType, InvalidReturnType, InvalidPropertyAssignment and
  their documented counterparts judge the value as that array afterwards,
  not as false (DocumentedPropertyAssignment no longer reports
  `$this->items = $list` into an `array` property). OffsetOperations and the
  rules reporting an unchecked false result are unchanged.
- A `foreach` loop writing its key or value into an offset
  (`foreach ($rows as $seen['last'])`) now counts as a write into that
  offset: the variable is an array after a loop over a non-empty array
  (an array literal, or a value known to be non-empty) and may be an array
  after any other. RedundantTypeCheck no longer calls `$seen === null`
  always true after such a loop, and PossiblyNullAccess no longer reports
  `$seen['last']` after a loop that runs.
- NullPointerException no longer reports a write into an element of a
  nullable object (`$o['k'] = 1`, `$o[] = 1`, `$o['k']++`, `unset($o['k'])`
  on a `?ArrayObject $o`): PHP turns null into an array there, so it is not
  a dereference. Element reads and method calls are still reported.

## [0.1.13] - 2026-11-13

### Changed

- Reduce parser and flow storage allocation, avoid redundant tree traversal
  and repeated flow expression counting, and release dependency source buffers
  after extracting their metadata.

- Refresh competitor benchmark measurements and pinned tool and project
  versions after the 0.1.12 release.

## [0.1.12] - 2026-11-13

### Added

- ImpossibleTypeComparison (error) and RedundantTypeCheck (warning), both
  off by default, report a `===`/`!==` whose operands share no value, a
  `==`/`!=` whose operands PHP 8 never finds equal (objects of unrelated
  classes, an object against an array, null or false, an array against a
  number or a string), and an `instanceof`, `is_*()` or `null` check
  whose answer is always the same, when the code alone (not PHPDoc)
  decides it. Unknown or mixed values, constants, values written later in
  a loop, builtins whose return type changes in a later PHP version,
  classes of dependencies (in Composer's `vendor-dir`), tests and
  `assert()`, other loose comparisons, integer ranges and string lengths
  stay silent, and so does an always-true last `elseif`. Checks other
  rules already report (CallableParameterUseCaseInTypeContext,
  NotOptimalIfConditions with its instanceof checks on,
  ArraySearchUsedAsInArray, XmlParseZeroComparedWithFalse,
  CollatorComparisonTruthinessReversed, DomMissingAttributeCheckedAsNull)
  are left to them where they run and report them.
- PossiblyNullAccess and PossiblyNullArgument (warnings, off by default)
  report a value the code alone (not PHPDoc) shows may be null, accessed
  with `->`, `::` or `[]`, or passed to a parameter whose declared type
  rejects null. Null checks, early exits (also one taken when several
  values are all null, once later checks show all of them but one are),
  destructuring that replaces an earlier null, `isset()`, `?->`, `??`,
  `assert()`, PHPDoc assertions, a check of the same call made earlier
  and a check of a property before a call keep them silent, and so does
  null passed to a scalar parameter of PHP's own functions outside strict
  mode, or the inner iterator of PHP's iterator wrappers, which PHP
  declares nullable but never returns null (an `IteratorIterator` may be
  an `AppendIterator`, though, and a class of the project may override
  the method). PossiblyNullAccess reports a value once: an access that
  only runs after a reported access on the same value is left out, unless
  a suppression comment or a baseline entry silences that one, a loop may
  change the value before the next iteration, or the function holds a
  `goto`; a generated baseline records every access.
  NullPointerException leaves to them what they report when they run in
  the same analysis (not where their check failed), and its
  suppression comments and baseline entries cover them too.
- UndefinedMethod and UndefinedProperty (errors, off by default) report a
  method call, a property read or a static property access that the
  receiver's class does not declare, when the code alone (not PHPDoc)
  shows the class and its whole hierarchy is known. Magic methods,
  `@method`, `@property` and `@mixin` tags, `stdClass` and
  `#[AllowDynamicProperties]`, members a subclass or an implementation
  declares, traits, closures that may be rebound, classes declared twice
  or conditionally, members PHP declares in another version, and
  `method_exists()`, `is_callable()` (also of a `'Class::method'` string)
  or `property_exists()` checks keep them silent.
- UndefinedFunction and UndefinedClass (off by default) report calls and
  class names nothing declares. They report only when the project's world
  is complete: Composer's packages all installed and indexed, every
  required `ext-*` described by the stubs, and nothing the analysis skips
  (excluded, hidden, symlinked or vendor test directories, files too large
  to analyze) able to declare the name. Existence, extension and version
  checks about the name, early exits included, keep them silent. The
  language server indexes the project again when `installed.json` changes
  or when `composer.json` changes its autoload configuration,
  requirements, suggestions or vendor directory, keeping unsaved edits.
- InvalidArgumentType (error) and DocumentedArgumentType (warning), both
  off by default, report an argument the parameter type can never accept.
  The first judges the argument by the code alone, where PHP would throw a
  `TypeError`; the second takes PHPDoc into account: a `@param` type, or an
  argument typed only by PHPDoc. Both follow PHP's weak-mode conversions
  outside `declare(strict_types=1)` and check PHP's own functions from PHP
  8.0, except those whose stubs declare other parameter types than PHP.
  A value read from `$this` in a closure or an arrow function, which may
  be bound to another object, is reported only when its type does not
  depend on that object (by InvalidArgumentType and InvalidReturnType).
- InvalidPropertyAssignment (error) and DocumentedPropertyAssignment
  (warning), both off by default, report a value stored in a property
  whose type can never accept it, through plain and compound assignments,
  `??=`, by-reference assignments of a local, list destructuring
  (`[$this->a, $this->b] = $pair`), foreach keys and values, and `++`
  (`null` incremented to an integer). The first judges the value by the
  code alone, where PHP would throw a `TypeError`; the second also checks
  `@var` types, made nullable by a `null` default or, on an untyped
  property, by no default, and values typed only by PHPDoc. Both stay
  silent on hooked properties, classes with `__set`, writes the scope
  cannot perform and readonly writes that may be re-initializations.
- InvalidReturnType (error) and DocumentedReturnType (warning), both off
  by default, report a returned value the function's own return type can
  never accept, closures and arrow functions included. The first judges
  the value by the code alone; the second takes PHPDoc into account: a
  `@return` type, or a value typed only by PHPDoc. Generators, `void` and
  `never`, `self` and `static` in traits, templates and inherited
  declarations are left alone.
- `ArgumentCountMismatch` (off by default) reports a call that leaves a
  required parameter without an argument, and a call passing more arguments
  than a PHP function or method declares. Overrides in subtypes that accept
  the call, unpacked or unknown named arguments, magic methods and, before
  PHP 8.0, PHP's own functions are left alone.
- `--parse-once` (or `"parseOnce": true` in `custos.json`) parses each
  analyzed file once and keeps its syntax tree from indexing until its
  analysis, instead of parsing it again in each phase. This trades memory
  for avoiding repeated parsing; findings are the same.
- `analyse` and `fix` keep the cross-file summaries of the checked files in
  the cache, next to the declarations of dependencies. A run after an edit
  summarizes again only what the edit reaches, as the language server does;
  the summaries are set aside when declarations, dependency files, the set
  of checked files or the working directory change. Findings are the same
  with or without them, and `--no-cache` bypasses them too.

### Changed

- DocumentedReturnType, DocumentedArgumentType and
  DocumentedPropertyAssignment compare integer and string literals with
  integer ranges and non-empty strings: `return -1;` under
  `@return positive-int`, `f(0)` against `@param positive-int` and
  `$this->label = ''` against `@var non-empty-string` are reported, as is
  `f('up')` against `@param 'asc'|'desc'` (literal string values), and the
  message names the value (`not 0.`). Inference gives an integer literal its
  value and a string literal its byte length and value, which a variable
  keeps only when no write its assignments do not show may have replaced
  it: through a reference, a `global` or `static` local, or a call that may
  take it by reference, such as one whose function, method or class is
  named at run time (`$fn($n)`, `$obj->$m($n)`, `new $cls($n)`), or a
  write into a string offset (`$s[0] = 'x'`), which keeps the values of
  an integer the variable may hold instead and turns a null it may hold
  into an array, as PHP does.
- The NestedPositiveIfStatements quick-fix writes `elseif` instead of
  `else if` in a file that uses `elseif` more often than `else if`.
- `analyse` and `fix` are faster on projects with large classes in
  dependency cycles: the cross-file summaries no longer rebuild their
  collection each round, and a file summarized again keeps the summaries
  of the methods that no changed contract reaches.
- The language server updates cross-file summaries much faster after an
  edit within a dependency cycle: files whose source did not change keep
  the summaries their contracts still support. Five alternating runs on the
  same pinned laravel checkout, with four Go processors and 20 edits per
  run, measured median time including flow updates of 3.063 s to 0.350 s
  for `Str.php` and 3.071 s to 0.533 s for Eloquent `Model.php`. These
  measurements apply to those workloads.
- The language server reports findings faster in a class with many
  descendants that inherits many trait methods: ReturnTypeCanBeDeclared no
  longer looks up, for each descendant, the trait methods it only inherits.
  In the same paired runs, median time to diagnostics for Eloquent
  `Model.php` fell from 170 ms to 69 ms; `Str.php` stayed around 27 ms.

### Fixed

- Release notes join source-wrapped prose while preserving Markdown lists,
  code blocks and explicit line breaks.

- Drop null from nullable values after a definite offset write.
- Report redundant `is_null()` checks of DOM attributes when the specialized
  comparison rule does not handle the predicate.
- Use the captured baseline while preparing MCP quick-fixes.

- The editor offers to suppress a finding when the baseline hides another
  finding of the same rule in the file; it used to refuse the suppression
  comment because the hidden finding still counted after it.
- LongInheritanceChain stops at a class of the project's vendor directory
  as Composer's `vendor-dir` configures it, instead of at any class under
  a directory named `vendor`: a project directory of that name now counts
  as the project's own, and a configured `vendor-dir` as a library.
- NullPointerException no longer reports the result of
  `getInnerIterator()` of PHP's iterator wrappers (`FilterIterator`,
  `LimitIterator` and the like), which PHP declares nullable but never
  returns null once the wrapper is constructed. It still reports it on an
  `IteratorIterator`, which may be an `AppendIterator`, or when a class
  of the project overrides the method.
- Type inference no longer reads a local as null after
  `if ($x !== null) { $x = trim($x); }` (the new value was dropped), nor
  loses an assignment made earlier in the same `elseif` body as the read.
- Type inference keeps more null checks: a local passed to a by-value
  parameter of a method inside a branch, or reassigned on one branch
  after an early exit, a variable assigned in the left operand of `&&`
  (read in its right operand or the body it guards), an `if`/`else`
  whose other branches `continue` or `break`, a `return` inside `try`,
  a value stored in a `do`/`while` body and tested by its condition, a
  test of `$a['k'] ?? null`, and a property set to `x ?? []`.
- The language server no longer replaces the declarations of an open
  document's unsaved edits with the file on disk: file changes replayed
  after a re-index skip open documents, and their buffers are indexed
  again once the rebuild ends.
- A condition on a property (`if ($this->buffer === null)`) no longer holds
  past a call that may run project code, which may write the property: rules
  using PHPDoc types no longer read a property refilled by `$this->send()`
  as still null (a DocumentedReturnType false positive).
- UntrustedForwardedClientAddress takes a proxy check that leaves on
  failure (`knownProxy($ip) or exit;`) or whose stored result is tested
  (`$trusted = knownProxy($ip); if (!$trusted) { return; }`) as a guard.
- ForgottenDebugOutput no longer reports a debug function called after
  `function_exists()` confirmed it through an early exit
  (`if (!function_exists('f')) { return; }`), an `else` arm, a
  short-circuit operand or a stored result.
- DateLastErrorsFalseUnchecked no longer reports `getLastErrors()` read
  after a failed parse when the failure is known from an `else` or `elseif`
  arm, a short-circuit operand (`DateTime::createFromFormat(…) ?: throw …`),
  a stored result, or statements between them that parse nothing.
- JsonEncodingApiUsage takes a result tested as an operand of `&&`, `||`,
  `and` or `or` (`$data || throw …;`, `if ($ready && $data)`) as a
  handled failure.
- TransactionEarlyReturn accepts a `finally` cleanup written as
  `$pdo->inTransaction() && $pdo->rollBack();` (or `!… || …`) or as the
  `else` arm of `if (!$pdo->inTransaction())`.
- UntrustedForwardedClientAddress reports a forwarded-address comparison
  written as the condition of an `elseif` arm; it only looked at `if`
  conditions. The earlier conditions of the chain count as proxy guards.
- MkdirRaceCondition no longer reports a silenced `@mkdir()` that only runs
  once `is_dir()` returned false when the guard is an early exit
  (`if (is_dir($d)) { return; }`), an `else` or `elseif` arm, or a
  short-circuit operand (`is_dir($d) || @mkdir($d);`).
- VariableFunctionsUsage no longer rewrites `call_user_func([$cb, 'm'])`
  into `$cb->m()` when `$cb` is typed `callable`: a callable may be a class
  name, which the direct call cannot take.
- UnlinkFailureReportedAsSuccess no longer reports the deletion of a
  `tempnam()` file when the namespace declares its own `tempnam()` (a test
  double).
- FileReadFailureUnchecked no longer reports `unserialize()` or
  `json_decode()` of a read compared by `assertSame` with an expected value
  typed as neither false nor null (`array $expected`, an object, `[]`), or by
  `assertEquals` with a non-empty array or an object: the failure value
  fails the assertion.
- Arithmetic operators on a `\GMP` or `\BcMath\Number` operand, and shift
  and bitwise operators on a `\GMP` operand, are typed as that object
  instead of an int or a number, so type-based rules no longer treat the
  result as a scalar.
- Generic arguments given to a trait by an `@use` tag on the `use`
  statement inside the class (`/** @use EnumeratesValues<TKey, TValue> */`),
  as Laravel writes them, are now read; only the class's own doc was. The
  trait's methods then return, and pass to callbacks, the class's element
  type, which can add ReturnTypeCanBeDeclared suggestions.
- PhpUnitTests no longer rewrites to `assertRegExp()`, `assertNotRegExp()`,
  `assertFileNotExists()` or `assertDirectoryNotExists()` when the PHPUnit
  version is only assumed, not configured or detected: those methods no
  longer exist from PHPUnit 10. The call is still reported, and the message
  names both the PHPUnit 9.1 method and the one it replaced.
- PhpUnitTests treats a `PHP_UNIT_VERSION` that names no version as unset:
  the version is taken from the installed PHPUnit when it is indexed, and
  is otherwise unknown, not PHPUnit 8.

## [0.1.11] - 2026-11-09

### Added

- `custos self-update` updates custos the way it was installed: it runs
  `brew upgrade` for Homebrew, `composer update janalis/custos` for the
  Composer package, and replaces a downloaded release binary after checking
  it against `SHA256SUMS`. `--check` only reports whether a release is out.
- `analyse` and `fix` print a one-line notice when a newer release exists.
  They check at most once a day, while the command runs (waiting at most a
  second for it), and only when stderr is a terminal. The check is skipped
  in CI and when `CUSTOS_NO_UPDATE_CHECK` is set.

### Changed

- The README shows the time and peak memory of custos and the other tools
  on the largest benchmarked project, and a compact feature table; notes and
  sources stay on the benchmark page.

## [0.1.10] - 2026-11-08

### Added

- A [benchmark page](https://janalis.github.io/custos/guide/benchmark)
  compares the time, peak memory and findings of custos with PHPStan, Psalm,
  Phan, Mago, PHP_CodeSniffer, PHP-CS-Fixer and Rector on real projects. A
  weekly workflow moves every tool and project to its latest release and
  refreshes the numbers.
- The benchmark page and the README compare what custos and those tools
  offer: type checking, taint analysis, automatic fixes, formatting, language
  server, MCP server, baseline, custom rules and SARIF output, each cell
  linked to the tool's documentation.

### Changed

- Faster analysis and fixes, with less memory and the same findings and
  edits. On laravel/framework (Linux, 4 cores), `custos analyse` runs about
  2.1 times as fast as in 0.1.9 and `custos fix` about 2.4 times as fast;
  both need about 20% less memory. Lookups through large class hierarchies
  are cached once per run, files no longer wait on each other for method
  lookups, flow analysis does less serial work and no longer keeps every
  syntax tree, machines with up to 8 cores use all of them for flow
  analysis, and `custos fix` runs only the rules that offer a quick-fix.

## [0.1.9] - 2026-11-07

### Added

- When your code calls a function or method of a dependency, custos
  summarizes the one file under `vendor/` that declares it, on demand and
  once per run or editor session, so request data passed through library
  wrappers is followed to their sinks. Files over 512 KB and callables
  declared more than once are left out. Far fewer calls are reported as
  `unresolved-dispatch` (from 2,074 to 331 scopes on one Symfony
  application) for about 5% more time on a cold run.

### Changed

- Flow analysis evaluates the small pure helpers that reshape data on its
  way to a sink, keeping track of which input each result came from:
  string transforms (case changes, trims, padding, splitting, joining,
  replacement, reversal), array builders and queries (`array_map` and
  `array_filter` with closures or named callbacks, `array_column`,
  `array_combine`, `array_merge`, slices, `array_pad`, `range`,
  `array_unique`, strict `in_array` and `array_search`, `min`, `max`, sums
  and products), `match` and `switch` returns, and `foreach` loops that
  build, filter or reduce arrays. Integer overflow, version-dependent errors
  and uncertain coercions stop the evaluation instead of guessing.
- Callables are followed further: local and returned closures, arrow
  functions, first-class callables, invokable objects, callable names and
  callbacks given to project functions carry their return values and sinks
  back to the caller.
- Streams and other resources are tracked through wrapper functions,
  closures and returned arrays, so StreamUseAfterClose and the failure-check
  rules see the opens and closes made in helpers.
- Cross-file flow follows dependencies on a first run too: long call chains
  no longer take one round per file. `--flow-order` is now only a scheduling
  hint and no longer changes results.
- Type inference keeps element types through array unions, spreads,
  computed keys and documented generics, and no longer drops known types
  when an impossible narrowing meets a loop or branch join. Loop variables
  narrowed back to the same type on each iteration are inferred, so fewer
  files report `inference-recursion`.
- `$this->method()` in a trait resolves to the trait's own or used method.
  Long fluent call chains no longer exhaust the analysis depth limit and
  take linear time.
- SuspiciousAssignments checks parameter overwrites against flow: a read
  through `goto`, an arrow function or closure created before the
  overwrite, `compact()`, `get_defined_vars()` or `func_get_arg()` prevents
  the report, while introspection after the overwrite does not.
- Builtin calls bind positional, named and unpacked arguments alike;
  CurlSslServerSpoofing reads the resolved option and value.
- NotOptimalRegularExpressions checks constant heredoc and nowdoc patterns.
  The PHPUnit rules read metadata attributes and `@depends clone` or
  `shallowClone`. PdoPlaceholderBindingMismatch keeps a known parameter set
  through conditional rebinding of the same parameters.
- Flow analysis allocates much less per edit; the background flow update
  after an edit in the language server takes about 20% longer because of
  the dependency summaries, while diagnostics are published as quickly.

### Fixed

- Calls through an interface, an abstract method or an overridable method
  no longer yield a complete value from the declared body: the result keeps
  what that body may return but no longer proves facts an override could
  contradict.
- DisconnectedForeachInstruction treats a nullsafe call (`?->`) like `->`
  when deciding whether its receiver depends on the iteration.
- DynamicCallsToScopeIntrospection and the other value checks consider both
  results of a short ternary (`$a ?: $b`). UnqualifiedReference skips the
  global namespace block of a file that mixes namespaces.
- CascadeStringReplacement's quick-fix no longer drops the merged elements
  when the target list is an empty array literal, and calls with an empty
  search or replacement list are merged when the fix provably keeps the
  result and the order of conversions.

## [0.1.8] - 2026-11-04

### Added

- Without a `comparisonStyle` in `custos.json`, the comparison style comes
  from the project's PHP-CS-Fixer configuration (its `yoda_style` rule, or
  the `@Symfony` and `@PhpCsFixer` rule sets) or from Mago's
  `yoda-conditions` rule. Projects formatted to `null === $x` no longer get
  every comparison reported, and quick-fixes write the order they keep.
- `custos analyse` and `custos fix` cache the declarations of the files they
  only index (`vendor/` and the rest of `paths`) between runs, in the user
  cache directory or `$CUSTOS_CACHE_DIR`; `--no-cache` turns it off. Checking
  one file of a project with 20,000 vendor files went from about 6 s to
  0.4 s of CPU time. The language server builds its startup index from the
  same cache.
- `--flow-order` (or `"flow": {"order": true}` in `custos.json`) keeps the
  order in which cross-file flow was summarized, so the next run summarizes
  each file after the ones it calls: about 12% faster on symfony/src, and
  long call chains are followed to the end instead of being reported as
  unresolved.

### Changed

- Type inference knows more values: subclasses documented on declared
  types, elements created by nested writes, the matches of
  `preg_match_all()` and `preg_replace_callback()`, `static` locals, closure
  parameters from documented callback signatures, returns inherited through
  `{@inheritDoc}`, array casts, `$this` in traits declaring
  `@phpstan-require-extends`, and types imported with `@phpstan-import-type`.
- The command line, the language server and the MCP server discover files
  alike. `custos analyse` and `custos fix` index every file under `paths`
  even when the command line names only some, so cross-file results no
  longer depend on the files a run checks. `exclude` applies under `vendor/`
  too, and entries such as `var/cache` match at any depth. php-src's
  `*.stub.php` and Drupal's `*.api.php` files are indexed but not analyzed,
  and a file named twice is analyzed and fixed once.
- The language server publishes an edited file's diagnostics before it
  updates the cross-file flow summaries: under 100 ms instead of 15 s or
  more on symfony/console's Application.php. It summarizes again only the
  files an edit can change when that provably gives the same result (40%
  less CPU time there), and no longer rebuilds every summary when a file is
  opened.
- A crash on one file no longer ends a run or a server: the file gets an
  `internal` finding and the `internal-failure` status. Quick-fixes apply
  whole or not at all, and a fixing pass that would add syntax errors is
  undone. `custos fix` reads each file once instead of three times.
- A `-rule` run loads the project index like a full run, so it reports and
  fixes what a full run does.
- Taint and value tracking reach further: chains of more than eight wrapper
  functions across files (past 32 files, calls are reported as
  `unresolved-dispatch`), recursive functions passing their argument to a
  sink, and methods called on a nullable receiver or reaching `__call()`.
- A `.php-version` file at the project root sets the PHP version when
  neither `custos.json` nor `composer.json` does.

### Fixed

- Fewer false positives and safer quick-fixes across 89 rules. The
  failure-check rules (FileReadFailureUnchecked, JsonEncodingApiUsage,
  StreamOpenFailureUnchecked, PregReplaceFailureUnchecked and others) take
  PHPUnit and `webmozart/assert` assertions, typed PHP parameters and test
  exits such as `$this->fail()` as checks. UnnecessaryAssertion,
  OnlyWritesOnParameter, ReturnTypeCanBeDeclared, TypeUnsafeArraySearch,
  TypeUnsafeComparison, NullPointerException and the PHPUnit rules report
  far less on real projects.
- Quick-fixes of NestedPositiveIfStatements, MissingOrEmptyGroupStatement,
  the `str_contains()` family and others keep comments, indentation,
  needed parentheses and the code's `elseif` spelling.
- Flow analysis keeps what it proved before a later `include` or `eval`,
  narrows through a test stored in a condition
  (`if ($negated = str_starts_with($line, '!'))`), and no longer lets a value
  flow back through a loop from a block that returns.
- `$this`, `self` and `static` in the constructor arguments of an anonymous
  class refer to the class that creates it.
- The MCP server applies `flow.assertions` and reads `exclude` relative to
  each scanned path. The `excludedPaths` of HardcodedCredentialAtKnownSink
  fall back to the project or workspace root instead of the working
  directory.
- The taint rules no longer carry request data through `mysqli_num_rows()`
  and the other functions returning a number.

## [0.1.7] - 2026-10-21

### Added

- `custos mcp` serves project analysis, rule knowledge, semantic navigation,
  resumable checkpoints and prepared fixes to AI agents over stdio or
  authenticated Streamable HTTP, confined to workspace roots and identity
  permissions. It handles large vendor trees, filters and summarizes
  findings, and Composer's launcher points it at the consuming project.
- The language server applies the project baseline, like `custos analyse`,
  and reloads it when the file changes.
- Rule pages show a *native* badge, and large sidebar groups are split by
  initial letter.

### Changed

- Discovery skips hidden directories (`.phpunit.cache`, `.php-cs-fixer`…)
  below each scanned path.
- `--all` no longer enables rules that `custos.json` turns off; `--rule`
  still runs exactly the rules it names.
- A rule entry in the language server's `initializationOptions` overrides the
  project's entry field by field instead of replacing it.
- The language server recomputes only the flow summaries an edit can affect
  and skips analyses superseded while waiting; whole-project runs no longer
  contend on symbol lookups.
- Type inference knows many more types: callback parameters of array
  functions, inherited `@param` types, constant and literal array shapes,
  more array builtins, appended rows, conditional return types (Symfony's
  `$container->get()`, Prophecy's `reveal()`), generic constructors, traits,
  iterators, `class-string<T>`, `self`/`parent` and by-reference outputs.
- Type narrowing understands more ways of writing a check (exits, loose
  comparisons, substring and length tests, saved results, guards on values
  of unknown type), and rules that look for a guard now read it from type
  narrowing, which removes false positives across the failure-check rules,
  NullPointerException and the stream, socket and process checks.
- In checks that need a proof, a guard stops counting where the value may
  change unseen (a project call, a reference write, `eval()`, a jump label).
- Rule pages and `custos explain` read better: no unreferenced spec labels or
  boilerplate, and option descriptions say what they do.

### Fixed

- Fewer false positives in NullPointerException,
  CallableParameterUseCaseInTypeContext, MagicMethodsValidity,
  DateLastErrorsFalseUnchecked, UnlinkFailureReportedAsSuccess,
  OffsetOperations, CsvEscapeDefaultDependency,
  HeapIterationConsumesCollection and XslTransformationFailureConsumed.
- Type narrowing no longer keeps facts that stopped being true (reassigned
  properties, `static` locals, loop-carried values), no longer treats a
  namespaced `is_*()` function as PHP's, and respects the PHP version for
  `or throw`.
- Checks that need a proof reject tests that prove nothing: a comparison the
  declared type rules out, a hooked or magic property, or a property written
  through another variable.

### Security

- Require Go 1.27.2 to include current HTTP, TLS and root-confinement fixes.

## [0.1.6] - 2026-10-19

### Added

- Analysis gaps, places where a rule stopped at a work bound instead of
  answering, are reported apart from findings in JSON, SARIF, the CLI summary
  and editor logs.
- The `flow.assertions` setting (off by default) lets `assert()` calls count
  as guards, assuming assertions run and a failed one stops execution.

### Changed

- Re-analysis after an edit is faster: a file's functions are analyzed once
  for summaries and findings, and results that read no changed summary are
  kept. Repeated builtin and method lookups are cached.
- Documentation matches the binary more closely, and the rule index shows
  each rule's origin (native or EA-modeled).

### Fixed

- UnescapedHtmlOutput understands far more HTML contexts (script and style
  text, URL, event-handler, `style` and `srcdoc` attributes, unquoted and data
  attributes) and more escaping functions, follows request superglobals
  rewritten or refilled before output, reports every unsafe part of an output
  statement and highlights the exact value.
- Failure-check rules accept webmozart/assert and PHPUnit assertions and
  guards on properties, report assertions that would pass with the failure
  value, and count PHP's own methods and duplicated library functions as
  string consumers.
- The flow analysis follows `goto` through `finally`, generators across
  `yield`, constant conditions, integer ranges, loops, references, globals
  written in other functions and try blocks that cannot throw, so findings are
  both more complete and less noisy.
- Unpacked and named arguments are no longer read as omitted or misplaced by
  argument checks.
- Type inference handles more PHPDoc forms, enum cases, typed constants,
  by-reference outputs of PHP functions, property hooks and version-specific
  builtin signatures; documentation availability tags no longer restrict PHP
  versions.
- Fewer false positives in ExitStatusReadWithoutNormalExitCheck,
  NonVoidFunctionFallsThrough, ReadLoopProcessesEofFailure and the cURL and
  socket zero-result checks.
- An unterminated backtick no longer crashes fix preparation, and signature
  fixes are withheld when a class hierarchy is only partly known.

## [0.1.5] - 2026-10-14

### Added

- `IsIterableCanBeUsed` offers a quick-fix for an adjacent
  `is_array($v) || $v instanceof Traversable` pair on a plain variable.
- Security rules cover more sinks: interpolated, `print` and SVG/XHTML
  output, the backtick operator and string-form `proc_open`, remote stream
  reads, `curl_setopt_array` destinations, LDAP filters escaped for the wrong
  context, bit-or permission modes and cURL basic authentication set through
  `CURLOPT_URL`.
- The flow analysis follows functions containing `switch`, `match (true)` and
  `goto`, by-reference outputs, silenced calls, `global` variables written by
  other functions and `static` locals, so value, failure-check and
  request-data rules report in more places.

### Changed

- Project analysis is faster on large projects: summaries are computed in
  parallel, built once instead of per file, and a file is not analyzed again
  when nothing it calls changed. Very long functions and files with many
  `goto` labels no longer exhaust the analysis budget or take seconds.

### Fixed

- Quick-fixes no longer produce invalid PHP or change behavior: they add
  needed parentheses, keep comments, respect keywords, closing tags, heredocs
  and PHP-version differences, and are withheld (the finding is still
  reported) when the rewrite could duplicate, drop or reorder side effects.
- Code-style, control-flow, performance, language-migration and PHPUnit
  rewrites are withheld where the result could differ; PHPUnit rewrites
  ignore same-named methods of other classes.
- Calls using named arguments, argument unpacking or first-class callable
  syntax are no longer misread by argument-position checks.
- Variables that can change through references, `global`, `extract()`,
  variable variables, destructuring, `foreach` targets or code PHP runs
  implicitly (conversions to text, magic methods, destructors, autoloading,
  callbacks) are no longer treated as stable.
- Failure-check rules accept many more guard forms (early exits,
  `or exit`, stored tests, never-returning calls, `switch` and `match`
  allow-lists, type predicates, `isset`/`empty` on an element), and no longer
  let a check vouch for a later, unchecked assignment or for a value that a
  `goto` carries past it.
- Request-data rules track array elements, references, by-reference
  parameters, statement bindings, `extract()` and `parse_str()` more
  precisely, report request data combined with unknown values, and no longer
  report numbers, booleans or `switch`/`match`-selected values.
  `UnescapedHtmlOutput` examines every part of an output statement.
- Architecture and unused-code rules respect property hooks, abstract
  and promoted properties, trait methods, `__sleep()` lists and PHP-version
  differences of built-in classes.
- Inspections that skip unreachable code no longer skip code a `goto` label
  makes reachable, nor property hooks after a top-level `return`.
- HTTP, cookie, PDO, mysqli and SQLite rules compare names
  case-insensitively and tolerate SQL comments and state restored elsewhere.
- Malformed input no longer makes some rules skip the file.

## [0.1.4] - 2026-10-10

### Fixed

- Boolean ternary simplification now requires opposite arms, and array membership
  rewrites preserve strictness and key evaluation.
- Array deduplication and list checks require compatible values and stable
  evaluation; indexed append checks avoid sparse-array false positives.
- Substring-to-array-access fixes require safe offsets, preserve source
  evaluation, and respect PHP-version differences.
- String checks and PHP 8 string-function rewrites preserve byte semantics by
  excluding multibyte operations and mixed string units.
- Ignored immutable date results now offer an assignment fix when receiver
  ownership and the modification can be proven safe.
- Replacement backreference fixes handle all supported references in one pass
  while preserving string quoting and escaping.

## [0.1.3] - 2026-10-10

### Added

- Native PHP rules covering references, generators and fibers, arrays,
  JSON, cryptography, HTTP, cURL, databases, processes, streams, text, images
  and extension contracts. Each has an independent specification and own
  fixtures; intent-sensitive policies remain opt-in.
- Safe fixes for NaN comparisons, ZIP opening, OpenSSL verification, literal
  regex replacements, normalized query keys and sodium nonce lengths.
- Separate native rule metadata that survives upstream fact extraction; native
  rules use custos IDs and have no upstream conformance requirement.
- Bounded flow analysis with project function and method summaries, resource
  state tracking and context-specific validation; editor summaries include
  unsaved document changes.

### Changed

- Documentation diagrams now render with Mermaid.

### Fixed

- Native rules handle branch reachability, mutation, callbacks,
  namespace resolution and PHP-version constraints more accurately, reducing
  false positives and withholding fixes when their safety cannot be proven.

## [0.1.2] - 2026-10-10

### Fixed

- More accurate PHP parsing and recovery from invalid syntax.
- Better type inference for generics, arrays, callbacks, generators and
  nullsafe expressions.
- More accurate declaration and property resolution, reducing false positives.
- GitHub releases now include the release notes from this changelog.

## [0.1.1] - 2026-10-08

### Changed

- A suppression comment right before a call argument or an array item now
  applies to that argument or item, so one line of a multi-line call or
  array can be suppressed without silencing the whole statement.

### Fixed

- Parser: in permissive mode, a property or promoted-parameter default
  followed by hooks is no longer read as a legacy `$a{0}` offset.
- JsonEncodingApiUsage fixes keep named arguments (appending `flags:` or
  `associative:` by name), extend a named `flags:` value instead of giving
  up, parenthesise low-precedence flags (`$p ? A : B` no longer becomes
  `(JSON_THROW_ON_ERROR | $p) ? A : B`), and write `\JSON_THROW_ON_ERROR`
  when the file qualifies its global constants.
- MultiAssignmentUsage: consecutive offset reads from a string
  (`$a = $s[0]; $b = $s[1];`) are no longer told to destructure, which
  would assign `null` from a string.
- NotOptimalIfConditions: filesystem calls (`is_file()`, `is_dir()`,
  `file_exists()`, …) are no longer considered cheaper than in-memory checks;
  an operand is no longer moved ahead of a neighbor that narrows one of
  its variables (null/false comparison, `instanceof`, `is_*()`); property
  reads that run code (a PHP 8.4 `get` hook, a virtual, abstract or
  interface property, `__get()`) cost like a method call and are never
  reordered; reads on an unknown receiver are left out of the comparison.
- NotOptimalRegularExpressions: an escaped backslash before `.` or `$`
  (`\\\\.` in a single-quoted pattern) no longer hides the metacharacter,
  so `/s` and `/D` are not called pointless when they matter.
- NullPointerException: a named argument is checked against the parameter
  of that name; a nullsafe check followed by an early exit, a `match (true)`
  arm guarded by a nullsafe check, and a loop condition re-checked after a
  `continue` now narrow the variable; a property write no longer undoes a
  null check.
- PhpUnitTests: `assertTrue(is_resource($h))` / `assertFalse(is_resource($h))`
  are no longer rewritten to `assertIsResource()` / `assertIsNotResource()`,
  which treat a closed resource as a resource; `empty()` checks become
  `assertEmpty()`/`assertNotEmpty()` only when the operand is known to be a
  scalar, an array or null (PHPUnit counts `Countable` objects), and
  `assertTrue(!empty($x))` names the assertion its fix writes.
- PropertyInitializationFlaws: a property default equal to the default of
  the constructor parameter assigned to it is kept (objects built without
  the constructor, such as old serialized messages, still see it).
- ProperNullCoalescingOperatorUsage: a scalar fallback of another scalar
  type (`$id ?? 'new'`) and an array fallback for an iterable object
  (`$node->attributes ?? []`, a Doctrine `Collection`) are no longer
  reported.
- SlowArrayOperationsInLoop: a `for` condition measuring a value the loop
  body visibly writes (element assignment, `[] =`, `array_push()`, `unset()`,
  reassignment) is no longer reported: its length changes on purpose.
- StaticInvocationViaThis: with `EXCEPT_PHPUNIT_ASSERTIONS`, an abstract
  restatement of a PHPUnit assertion (a trait's
  `abstract public static function assertIsResource(…)`) called through
  `$this` is exempt like PHPUnit's own assertions.
- TraitsPropertiesConflicts: a trait property that re-declares a parent
  property only to attach attributes is no longer reported; a hooked
  property composed with a same-named trait property is an error, while
  the parent's hooks are ignored when a trait re-declares its property.
- UnnecessaryAssertion: a value reached through a nullsafe chain
  (`$r->find()?->sidebar()`) is no longer said to be guaranteed by the last
  call's declared return type: the chain can yield `null`.
- UnnecessaryCasting: a `(string)` cast in a concatenation is reported
  only when its operand is known to be a string, int or float, not on
  nullable, `bool`, `mixed` or `__toString()` operands.
- VariableFunctionsUsage: `call_user_func('name', …)` is kept when a
  same-named namespace function or a `use function` shadows the global
  function at the call (a wrapper reaching the builtin).

## [0.1.0] - 2026-10-08

First public release.

### Added

- 178 EA-modeled PHP rules in 12 groups (probable bugs, performance, security,
  control flow, code style, unused code, PHPUnit, language-level migration
  5.3 → 8.5, …), 108 of them with quick-fixes. Rules follow the target PHP
  version. Rule IDs are compatible with Php Inspections (EA Extended), so
  existing `@noinspection` comments keep working; `@custos-ignore` works
  too. See the [rule reference](https://janalis.github.io/custos/rules/).
- CLI: `analyse` (text, json, checkstyle, github and sarif output;
  `--fail-on`; baselines for legacy code), `fix` (`--dry-run`, `--diff`,
  parallel), `rules`, `explain`, `lsp`, `version`.
- Language server: diagnostics, quick-fixes, fix-all, "suppress for this
  statement" code action, and a background project index kept current
  through file watching. Setup guides for Neovim, Helix, VS Code, PhpStorm,
  Sublime Text and Emacs.
- Configuration through an optional `custos.json` (paths, rules and their
  options, baseline); the PHP target falls back to `composer.json`.
- Own PHP 5.3–8.5 parser (lossless, error tolerant) and semantic layer: a
  symbol index with embedded JetBrains phpstorm-stubs, type inference with
  narrowing, and PHPDoc support (generics and `@template`, type aliases,
  array shapes, conditional return types, `@param-out`, phpstan/psalm
  assertions).
- Distribution: release archives for Linux, macOS and Windows (amd64,
  arm64), a Homebrew cask (`brew install janalis/tap/custos`) and a Composer
  package (`composer require --dev janalis/custos`) whose launcher downloads
  the checksum-verified binary.
- Documentation site: <https://janalis.github.io/custos/> (user guide, one
  page per rule with examples and quick-fix results, contributor guide).
- custos is a clean-room implementation and intentionally differs from
  upstream where upstream behavior is wrong (false positives, fixes that
  change semantics or produce invalid PHP).

### Security

- Hostile input cannot crash, hang or exhaust the analyzer: nesting depth,
  file size (10 MB), syntax errors and findings per file are capped, PHPDoc
  types are parsed in linear time, and known quadratic paths were removed.
- Only regular files are read, with size caps; `paths` and `baseline` must
  stay inside the project; `custos fix` never writes through symlinks; the
  language server rejects malformed or oversized messages.

[Unreleased]: https://github.com/janalis/custos/compare/v0.3.8...HEAD
[0.3.8]: https://github.com/janalis/custos/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/janalis/custos/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/janalis/custos/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/janalis/custos/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/janalis/custos/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/janalis/custos/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/janalis/custos/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/janalis/custos/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/janalis/custos/compare/v0.2.7...v0.3.0
[0.2.7]: https://github.com/janalis/custos/compare/v0.2.6...v0.2.7
[0.2.6]: https://github.com/janalis/custos/compare/v0.2.5...v0.2.6
[0.2.5]: https://github.com/janalis/custos/compare/v0.2.4...v0.2.5
[0.2.4]: https://github.com/janalis/custos/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/janalis/custos/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/janalis/custos/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/janalis/custos/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/janalis/custos/compare/v0.1.16...v0.2.0
[0.1.16]: https://github.com/janalis/custos/compare/v0.1.15...v0.1.16
[0.1.15]: https://github.com/janalis/custos/compare/v0.1.14...v0.1.15
[0.1.14]: https://github.com/janalis/custos/compare/v0.1.13...v0.1.14
[0.1.13]: https://github.com/janalis/custos/compare/v0.1.12...v0.1.13
[0.1.12]: https://github.com/janalis/custos/compare/v0.1.11...v0.1.12
[0.1.11]: https://github.com/janalis/custos/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/janalis/custos/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/janalis/custos/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/janalis/custos/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/janalis/custos/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/janalis/custos/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/janalis/custos/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/janalis/custos/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/janalis/custos/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/janalis/custos/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/janalis/custos/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/janalis/custos/releases/tag/v0.1.0
