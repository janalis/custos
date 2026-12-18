package project

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

// Complexity returns informational callable estimates using the exact sources
// just analyzed. Adapters append these after baseline and exit-code selection.
// The scope and snapshot the rules used are reused when they cover those
// sources; otherwise they are loaded once here.
func (p *Project) Complexity(results []diagnostic.FileResult) ([]diagnostic.Item, []diagnostic.AnalysisLocation) {
	sources := map[string][]byte{}
	var patterns []string
	if p.Engine != nil {
		patterns = p.Engine.FilePatterns()
	}
	for _, r := range results {
		if r.Err == nil && phpSource(r.Path, patterns) {
			sources[r.Path] = r.Src
		}
	}
	loaded := p.complexityScope
	if loaded == nil || !loaded.covers(sources) {
		scope := p.Options.Scope
		if len(scope) == 0 {
			scope = p.Options.Paths
		}
		var unreadable []string
		for _, r := range results {
			if r.Err != nil {
				unreadable = append(unreadable, r.Path)
			}
		}
		loaded = LoadComplexityScope(scope, p.Options.Exclude, sources, unreadable, p.Options.Parse, nil, p.Options.Analysis.PHP)
	}
	estimates, issues := complexityEstimates(loaded, results, sources)
	out := make([]diagnostic.Item, len(estimates))
	for i, e := range estimates {
		out[i] = e.Item
	}
	return out, issues
}

// EstimateRule is the rule ID callable estimates are reported under; no
// rule of the catalogue has it.
const EstimateRule = "ComplexityEstimate"

// Estimate is one callable's cost report and the span it covers.
type Estimate struct {
	diagnostic.Item
	Span syntax.Span
}

// complexityEstimates reports the callables of the requested sources, each
// result marked as incomplete when the scope loaded was.
func complexityEstimates(loaded *ComplexityScope, results []diagnostic.FileResult, sources map[string][]byte) ([]Estimate, []diagnostic.AnalysisLocation) {
	var issues []diagnostic.AnalysisLocation
	if loaded.incomplete {
		for _, result := range results {
			issues = append(issues, diagnostic.AnalysisLocation{Path: result.Path, Reason: "complexity-scope", Line: 1, Column: 1, EndLine: 1, EndColumn: 1})
		}
	}
	out := []Estimate{}
	lines := map[string]*syntax.LineIndex{}
	for _, r := range complexity.AnalyzeSnapshot(loaded.files, loaded.snapshot) {
		if _, requested := sources[r.Path]; !requested {
			continue
		}
		if loaded.incomplete {
			r.Time = "unknown (incomplete project scope)"
			r.Space = "unknown"
			r.Unknown = append(r.Unknown, "project scope unavailable or exceeds complexity budget")
		}
		li := lines[r.Path] // one index per file, not per callable
		if li == nil {
			li = syntax.NewLineIndex(sources[r.Path])
			lines[r.Path] = li
		}
		l, c := li.RuneColumn(r.Span.Start)
		el, ec := li.RuneColumn(r.Span.End)
		msg := fmt.Sprintf("%s: time %s; auxiliary space %s", r.Name, r.Time, r.Space)
		for _, d := range r.Dimensions {
			msg += "; " + d.Name + "=" + d.Meaning
		}
		if len(r.Assumptions) > 0 {
			msg += "; assumptions: " + strings.Join(r.Assumptions, ", ")
		}
		if len(r.Unknown) > 0 {
			msg += "; unknown: " + strings.Join(r.Unknown, ", ")
		}
		out = append(out, Estimate{Item: diagnostic.Item{Path: r.Path, Line: l + 1, Column: c + 1, EndLine: el + 1, EndColumn: ec + 1, Rule: EstimateRule, Severity: "info", Message: msg}, Span: r.Span})
	}
	return out, issues
}

// complexityScope bounds extra scope sources independently of requested
// files, reading and parsing them in parallel. Files are kept in discovery
// order; a file over the size limit is skipped, and the scope is incomplete.
func complexityScope(scope, exclude []string, requested map[string]bool, parse syntax.Options, maxFiles, maxBytes int) ([]*syntax.File, bool) {
	if len(scope) == 0 {
		return nil, false
	}
	paths, err := Discover(scope, exclude)
	if err != nil {
		return nil, true
	}
	seen := map[string]bool{}
	for path := range requested {
		absolute, _ := filepath.Abs(path)
		seen[absolute] = true
	}
	var pending []string
	for _, path := range paths {
		absolute, _ := filepath.Abs(path)
		if !seen[absolute] {
			pending = append(pending, path)
		}
	}
	accepted, incomplete := complexityBudget(pending, complexityStatSize, maxFiles, maxBytes)
	// A file that grew past the size limit since it was sized parses with an
	// error, and is left out as malformed.
	files, malformed := complexityDependencies(accepted, complexityReadSource, parse)
	return files, incomplete || malformed
}

// complexityBudget keeps dependencies in order within the scope budgets.
// Selecting by size before reading keeps the same files on every run; a file
// over the size limit is skipped rather than ending the scope. Leaving any
// file out makes the scope incomplete.
func complexityBudget(paths []string, size func(string) int, maxFiles, maxBytes int) ([]string, bool) {
	incomplete := false
	if len(paths) > maxFiles {
		paths, incomplete = paths[:maxFiles], true
	}
	accepted := paths[:0:0]
	total := 0
	for _, path := range paths {
		n := size(path)
		if n > syntax.MaxFileSize {
			incomplete = true
			continue
		}
		if total += n; total > maxBytes {
			incomplete = true
			break
		}
		accepted = append(accepted, path)
	}
	return accepted, incomplete
}

// complexityDependencies reads and parses dependencies in parallel, in
// order. An unreadable or malformed file is left out: its facts would be
// partial, so the scope is incomplete.
func complexityDependencies(paths []string, read func(string) ([]byte, error), parse syntax.Options) ([]*syntax.File, bool) {
	trees := make([]*syntax.File, len(paths))
	_ = Each(context.Background(), len(paths), func(i int) {
		src, err := read(paths[i])
		if err != nil {
			return
		}
		if tree := syntax.ParseBest(paths[i], src, parse); len(tree.Errors) == 0 {
			trees[i] = tree
		}
	})
	incomplete := false
	files := make([]*syntax.File, 0, len(trees))
	for _, tree := range trees {
		if tree == nil {
			incomplete = true
			continue
		}
		files = append(files, tree)
	}
	return files, incomplete
}

// complexityStatSize is a file's size for budgeting; unreadable files count
// as empty and fail when read.
var complexityStatSize = func(path string) int {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return int(info.Size())
}

// complexityReadSource uses the standard bounded reader; tests simulate read races.
var complexityReadSource = ReadSource

// SelectComplexity sets up a complexity analysis: it returns the
// Complexity group of rules acfg does not disable (see ComplexityRules) and
// enables them all in acfg, off by default as most are.
func SelectComplexity(rules []analysis.Rule, acfg *analysis.Config) []analysis.Rule {
	acfg.EnableAll = true
	return ComplexityRules(rules, acfg.Rules)
}

// ComplexityRules selects the Complexity group of rules, leaving out those
// config disables explicitly.
func ComplexityRules(rules []analysis.Rule, config map[string]analysis.RuleConfig) []analysis.Rule {
	var out []analysis.Rule
	for _, r := range rules {
		rc := config[r.ID()]
		fact, known := meta.Lookup(r.ID())
		if known && fact.Group == "Complexity" && (rc.Enabled == nil || *rc.Enabled) {
			out = append(out, r)
		}
	}
	return out
}
