# custos — developer entry points. `make verify` is the definition of done.

EA_PATH ?= $(HOME)/Sites/phpinspectionsea
RULE    ?=
GO      ?= go
BIN     := bin/custos

STUBS_REPO ?= https://github.com/JetBrains/phpstorm-stubs

FIXCHECK ?= 1
FIXCHECK_TIMEOUT ?= 30m

.PHONY: doc-examples architecture deprecations examples coverage fixcheck mutations formatcheck corpus-baseline corpus-diff typecov stubs build test vet fmt fmt-check lint bench compare compare-doc fuzz extract rules-doc fixtures conformance cleanroom skipped-tests verify clean clean-cache docs docs-dev

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

build:
	$(GO) build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/custos

test:
	$(GO) test ./...

# Linters are pinned and run through `go run` (built once with the local Go,
# then cached); markdownlint comes from docs/package.json (`npm ci --prefix
# docs`). Set any of them empty to skip it, e.g. `make lint MDLINT=` offline.
GOLANGCI   ?= $(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0
ACTIONLINT ?= $(GO) run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
ECCHECK    ?= $(GO) run github.com/editorconfig-checker/editorconfig-checker/v3/cmd/editorconfig-checker@v3.11.3
MDLINT     ?= docs/node_modules/.bin/markdownlint-cli2
# golangci-lint runs misspell on Go; this one checks the Markdown prose
# (specs, docs) in the same US locale. `catalogue` is the package's name,
# `contians` a deliberate typo in UndefinedFunction's example, `alse` the
# tail of `\false`.
MISSPELL   ?= $(GO) run github.com/golangci/misspell/cmd/misspell@v0.8.0
MISSPELL_IGNORE := analyse,alse,catalogue,catalogues,contians

# Rules: .golangci.yml, .editorconfig (+ .editorconfig-checker.json),
# .markdownlint-cli2.jsonc. See docs/contributing/index.md.
lint:
	@$(if $(GOLANGCI),$(GOLANGCI) run ./...,echo "golangci-lint skipped")
	@$(if $(ACTIONLINT),$(ACTIONLINT),echo "actionlint skipped")
	@$(if $(ECCHECK),$(ECCHECK),echo "editorconfig-checker skipped")
	@$(if $(MISSPELL),git ls-files -z '*.md' | xargs -0 $(MISSPELL) -error -locale US -i $(MISSPELL_IGNORE),echo "misspell skipped")
	@$(if $(MDLINT),if [ ! -x "$(MDLINT)" ]; then echo "markdownlint missing: run npm ci --prefix docs (or MDLINT= to skip)"; exit 1; fi; $(MDLINT),echo "markdownlint skipped")

# Apply the formatters (gofumpt, goimports) and markdownlint's fixes.
fmt:
	$(GOLANGCI) fmt
	@if [ -n "$(MDLINT)" ]; then $(MDLINT) --fix; fi

# Kept as shortcuts: both are part of `make lint`.
vet:
	$(GOLANGCI) run --enable-only govet ./...

fmt-check:
	$(GOLANGCI) fmt --diff

# Benchmarks on a real file need CUSTOS_BENCH_FILE (a large PHP source).
bench:
	$(GO) test -run '^$$' -bench . -benchmem ./...
	CUSTOS_PERF=1 $(GO) test -count=1 -run TestEditLatency -v ./internal/editor/lsp

# Compare custos with other PHP tools on real projects (bench/competitors.json):
# install the pinned tools and corpora under .cache/bench (needs PHP with the
# ast and pcntl extensions, Composer and git), measure, and regenerate
# docs/guide/benchmark.md. TOOL= and CORPUS= take comma-separated filters; a
# filtered run writes .cache/bench/results.json instead of bench/results.json.
TOOL   ?=
CORPUS ?=
BENCH_RESULTS = $(if $(TOOL)$(CORPUS),.cache/bench/results.json,bench/results.json)
compare: build
	$(GO) run ./tools/benchcmp install -tool "$(TOOL)" -corpus "$(CORPUS)"
	$(GO) run ./tools/benchcmp run -tool "$(TOOL)" -corpus "$(CORPUS)" -results $(BENCH_RESULTS)
	$(GO) run ./tools/benchcmp render -results $(BENCH_RESULTS) $(if $(TOOL)$(CORPUS),-page .cache/bench/benchmark.md -readme "")

# Regenerate docs/guide/benchmark.md and the README comparison from
# bench/results.json and bench/features.json.
compare-doc:
	$(GO) run ./tools/benchcmp render

# Short fuzz smoke over every Fuzz* target.
fuzz:
	@for pkg in $$($(GO) list ./...); do \
		for f in $$($(GO) test -list '^Fuzz' $$pkg | grep '^Fuzz'); do \
			$(GO) test -run '^$$' -fuzz "^$$f$$" -fuzztime 30s $$pkg || exit 1; \
		done; \
	done

# Regenerate DeprecatedFeature's table of PHP's deprecated functions,
# methods and constants by running one PHP binary per release from 8.0 on:
# DEPRECATION_PHP="8.0=/path/to/php8.0 8.1=/path/to/php8.1 ...".
DEPRECATION_PHP ?=
deprecations:
	$(GO) run ./tools/gendeprecations $(foreach p,$(DEPRECATION_PHP),-php $(p))

# Rebuild the embedded builtin symbol index from phpstorm-stubs (Apache-2.0).
stubs:
	@ls -d .cache/stubs-src/*phpstorm-stubs* >/dev/null 2>&1 || \
		(mkdir -p .cache/stubs-src && git clone --depth 1 $(STUBS_REPO) .cache/stubs-src/phpstorm-stubs)
	$(GO) run ./tools/genstubs

# Regenerate rule facts (committed) and the local-only EA case index (.cache/).
extract:
	$(GO) run ./tools/extract -ea "$(EA_PATH)"
	$(MAKE) rules-doc

rules-doc:
	$(GO) generate ./internal/inspection/catalogue
	$(GO) run ./tools/genexplain
	$(GO) run ./tools/rulesdoc
	$(GO) run ./tools/rulesref
	$(GO) run ./tools/formatdoc

# Documentation site (VitePress, Node 20+): build to docs/.vitepress/dist, or
# serve with live reload.
docs: rules-doc
	npm --prefix docs ci
	npm --prefix docs run build

docs-dev: rules-doc
	npm --prefix docs install
	npm --prefix docs run dev

# custos' own fixtures (CI gate).
fixtures:
	$(GO) test ./internal/testing/conformance -run 'TestOwnFixtures' -rule "$(RULE)"

# EA fixtures read from a local checkout; never copied into this repo.
conformance:
	EA_PATH="$(EA_PATH)" $(GO) test ./internal/testing/conformance -run 'TestEA' -v -rule "$(RULE)"

# Verbatim-text scan against the local EA checkout (skipped when absent).
cleanroom:
	$(GO) run ./tools/cleanroom -ea "$(EA_PATH)"

# Apply every quick-fix offered on the real-world corpus (CUSTOS_CORPUS, a list
# of directories) and require the result to still parse, to need no newer PHP
# than the target, and each fix to remove its finding (FIXCHECK=php
# additionally runs php -l on samples). FIXCHECK_PHP=5.6 sets the target
# (default: the newest supported version); PHP_BIN is the php binary of that version FIXCHECK=php uses.
# FIXCHECK_TIMEOUT bounds the run (laravel alone takes about an hour).
fixcheck:
	CUSTOS_FIXCHECK=$(FIXCHECK) CUSTOS_FIXCHECK_PHP=$(FIXCHECK_PHP) CUSTOS_PHP=$(PHP_BIN) $(GO) test ./internal/inspection/catalogue -run TestFixesKeepCodeParsable -v -timeout $(FIXCHECK_TIMEOUT)

# Report the findings of each rule's own fixtures that survive when the calls
# assigned to the variables they read only build closures (`f(...)`,
# `f($a, ...)`): suspects for a rule reading a closure as the call's result.
# A report to triage, not a gate: .cache/mutations.json (RULE=<ID> to filter).
mutations:
	@mkdir -p .cache
	@CUSTOS_MUTATIONS=1 $(GO) test ./internal/testing/conformance -run TestClosureMutations -v -timeout 60m -rule "$(RULE)" >.cache/mutations.log 2>&1; \
		rc=$$?; grep -E 'surviving|^(--- FAIL|FAIL|panic)' .cache/mutations.log; exit $$rc

# Record the findings of every rule on the pinned corpora of
# bench/competitors.json, then compare a later build with that record:
# corpus-diff fails on any added or removed finding and writes them to
# .cache/corpus-diff/<corpus>.diff. Both install the corpora with their
# development packages under .cache/bench/corpora-dev, apart from the
# measured ones, so that the rules needing every requirement installed
# run. CORPORA= takes a comma-separated list; by default corpus-diff takes
# every corpus, including those checked at an old PHP version (`"php"`,
# e.g. swiftmailer at 5.6), which compare neither measures nor
# formatchecks.
CORPORA ?=
corpus-baseline: build
	$(GO) run ./tools/benchcmp install -dev -tool custos -corpus "$(CORPORA)"
	$(GO) run ./tools/corpusdiff -record -corpora "$(CORPORA)"

corpus-diff: build
	$(GO) run ./tools/benchcmp install -dev -tool custos -corpus "$(CORPORA)"
	$(GO) run ./tools/corpusdiff -corpora "$(CORPORA)"

# Format a copy of each corpus with each preset (PRESETS=, default all) and
# run the preset's reference checker on it: PHP_CodeSniffer, PHP-CS-Fixer,
# Pint, and drupal/coder (installed under .cache/formatcheck). Fails when a
# finding remains that internal/format/testdata/divergences.json does not
# explain. Needs PHP and Composer, so it is not part of verify.
PRESETS ?=
formatcheck: build
	$(GO) run ./tools/benchcmp install -tool phpcs,php-cs-fixer,pint -corpus "$(CORPORA)"
	$(GO) run ./tools/formatcheck -corpora "$(CORPORA)" -presets "$(PRESETS)"

# Share of expressions whose inferred type is unknown on the corpora, by
# kind and cause (TYPECOV: root=srcdir pairs separated by ';'). Writes
# .cache/typecov/run.summary and run.unknown.tsv.
CORPORA_DIR = $(CURDIR)/.cache/bench/corpora
TYPECOV ?= $(CORPORA_DIR)/guzzle=src;$(CORPORA_DIR)/composer=src;$(CORPORA_DIR)/laravel=src
typecov:
	mkdir -p .cache/typecov
	CUSTOS_TYPECOV="$(TYPECOV)" CUSTOS_TYPECOV_OUT="$(CURDIR)/.cache/typecov/run" $(GO) test ./internal/project -run '^TestTypeCoverage$$' -count=1 -timeout 30m

architecture:
	$(GO) run ./tools/architecture

# Example programs using the public Go API (their own modules).
examples:
	cd examples/custom-binary && $(GO) vet . && $(GO) build -o /dev/null .

# PHP examples in handwritten documentation; rule extracts are generated by rulesref.
doc-examples:
	$(GO) run ./tools/docphp

# coverage runs the whole suite (test and fixtures included) but for
# COVER_SKIP; skipped-tests runs those, which need the EA checkout or a
# corpus and skip without one.
verify: architecture lint examples coverage skipped-tests cleanroom doc-examples

skipped-tests:
	$(GO) test ./internal/testing/conformance ./internal/inspection/catalogue -run '$(COVER_SKIP)'

# Coverage gates (the EA run and local corpora do not count):
# - every statement of internal/inspection/rules is covered by own fixtures and the rule
#   packages' tests;
# - every statement of cmd/, internal/ and tools/ is covered by the whole test
#   suite. tools/covercheck exempts only the body of a one-statement
#   `func main()` in package main (each command's os.Exit(run(...)) wrapper),
#   found from the source, so nothing has to be listed or kept in sync.
# Each test runs once: the rule packages' profile gives the first gate, and
# with the other packages' profile the second.
# Bound coverage test processes: each binary instruments the complete module.
COVER_SKIP := TestEA|TestNoCrashOnCorpus|TestFixesKeepCodeParsable
COVER_PKG := ./cmd/...,./internal/...,./tools/...
COVER_RULES := ./internal/testing/conformance ./internal/inspection/catalogue ./internal/inspection/rules/...
coverage:
	@mkdir -p .cache
	$(GO) test -p 4 $(COVER_RULES) -skip '$(COVER_SKIP)' -coverpkg=$(COVER_PKG) -coverprofile=.cache/rules-cover.out >.cache/rules-cover.log 2>&1 \
		|| { grep -E -B2 -A20 '^(--- FAIL|FAIL|panic:)' .cache/rules-cover.log; exit 1; }
	@$(GO) run ./tools/covercheck -what internal/inspection/rules -only internal/inspection/rules .cache/rules-cover.out
	$(GO) test -p 4 $$($(GO) list ./... | grep -vE '/internal/(testing/conformance|inspection/catalogue|inspection/rules)(/|$$)') -skip '$(COVER_SKIP)' \
		-coverpkg=$(COVER_PKG) -coverprofile=.cache/all-cover.out >.cache/all-cover.log 2>&1 \
		|| { grep -E -B2 -A20 '^(--- FAIL|FAIL|panic:)' .cache/all-cover.log; exit 1; }
	@$(GO) run ./tools/covercheck -what "cmd/, internal/ and tools/" .cache/rules-cover.out .cache/all-cover.out

clean:
	rm -rf bin dist docs/.vitepress/dist docs/.vitepress/cache

# Prune the ignored .cache/ folder: delete its top-level entries unchanged
# for CACHE_DAYS days, apart from the inputs the tools reuse (benchmark
# corpora, the EA index, stub sources, style checkers, PHP builds and the
# corpus baseline). Coverage profiles, logs and scratch output are rebuilt
# on demand. CACHE_DRY=1 only lists what would go.
CACHE_DAYS ?= 30
CACHE_KEEP := bench ea stubs-src formatcheck php corpus-diff
clean-cache:
	@if [ -d .cache ]; then find .cache -mindepth 1 -maxdepth 1 -mtime +$(CACHE_DAYS) $(foreach k,$(CACHE_KEEP),! -name $(k)) -print $(if $(CACHE_DRY),,-exec rm -rf {} +); fi
