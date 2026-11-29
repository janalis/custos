package project

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

// Complexity returns informational callable estimates using the exact sources
// just analyzed. Adapters append these after baseline and exit-code selection.
func (p *Project) Complexity(results []diagnostic.FileResult) ([]diagnostic.Item, []diagnostic.AnalysisLocation) {
	var files []*syntax.File
	sources := map[string][]byte{}
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		files = append(files, syntax.ParseBest(r.Path, r.Src, p.Options.Parse))
		sources[r.Path] = r.Src
	}
	scope := p.Options.Scope
	if len(scope) == 0 {
		scope = p.Options.Paths
	}
	dependencies, incomplete := complexityScope(scope, p.Options.Exclude, sources, p.Options.Parse, 4096, 64<<20)
	files = append(files, dependencies...)
	var issues []diagnostic.AnalysisLocation
	if incomplete {
		for _, result := range results {
			issues = append(issues, diagnostic.AnalysisLocation{Path: result.Path, Reason: "complexity-scope", Line: 1, Column: 1, EndLine: 1, EndColumn: 1})
		}
	}
	out := []diagnostic.Item{}
	for _, r := range complexity.Analyze(files) {
		if _, requested := sources[r.Path]; !requested {
			continue
		}
		if incomplete {
			r.Time = "unknown (incomplete project scope)"
			r.Space = "unknown"
			r.Unknown = append(r.Unknown, "project scope unavailable or exceeds complexity budget")
		}
		li := syntax.NewLineIndex(sources[r.Path])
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
		out = append(out, diagnostic.Item{Path: r.Path, Line: l + 1, Column: c + 1, EndLine: el + 1, EndColumn: ec + 1, Rule: "ComplexityEstimate", Severity: "info", Message: msg})
	}
	return out, issues
}

// complexityScope bounds extra scope sources independently of requested files.
func complexityScope(scope, exclude []string, requested map[string][]byte, parse syntax.Options, maxFiles, maxBytes int) ([]*syntax.File, bool) {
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
	var files []*syntax.File
	total := 0
	incomplete := false
	for _, path := range paths {
		absolute, _ := filepath.Abs(path)
		if seen[absolute] {
			continue
		}
		if len(files) >= maxFiles {
			return files, true
		}
		src, err := complexityReadSource(path)
		if err != nil {
			incomplete = true
			continue
		}
		total += len(src)
		if total > maxBytes || len(src) > syntax.MaxFileSize {
			return files, true
		}
		tree := syntax.ParseBest(path, src, parse)
		if len(tree.Errors) > 0 {
			incomplete = true
			continue
		}
		files = append(files, tree)
	}
	return files, incomplete
}

// complexityReadSource uses the standard bounded reader; tests simulate read races.
var complexityReadSource = ReadSource
